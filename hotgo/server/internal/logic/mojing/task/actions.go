package task

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingauth "hotgo/internal/logic/mojing/auth"
	mojingcard "hotgo/internal/logic/mojing/card"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	mojingrealtime "hotgo/internal/logic/mojinginfra/realtime"
	"hotgo/internal/model/mojingconfig"
)

func (s *sMojingTask) Action(ctx context.Context, authorization, taskID, action, key string) (string, string, error) {
	fail := func(message string) (string, string, error) {
		return "", "", gerror.NewCode(gcode.CodeBusinessValidationFailed, message)
	}
	auth, err := mojingauth.AuthenticateBearer(ctx, authorization)
	if err != nil {
		return "", "", err
	}
	if (action != "retry" && action != "cancel" && action != "dismiss") || strings.TrimSpace(key) == "" || len(key) > 200 {
		return fail("TASK_ACTION_INVALID")
	}
	record, err := findTask(ctx, auth.UserID, taskID)
	if err != nil {
		return "", "", err
	}
	if action == "dismiss" {
		return dismissFailedTaskCard(ctx, auth.UserID, taskID, record)
	}
	status := record["status"].String()
	if action == "retry" && ((status != "failed" && status != "cancelled") || !record["retryable"].Bool()) {
		return fail("TASK_NOT_RETRYABLE")
	}
	if action == "cancel" && status == "completed" {
		return fail("TASK_ALREADY_COMPLETED")
	}
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return "", "", err
	}
	ref := strings.TrimSpace(config.Runtime.Auth.AgentProjectionTokenRef)
	if ref == "" {
		ref = "env://MOJING_AGENT_PROJECTION_TOKEN"
	}
	token := ref
	if strings.HasPrefix(ref, "env://") {
		token = os.Getenv(strings.TrimPrefix(ref, "env://"))
	}
	if token == "" {
		return fail("TASK_ACTION_AUTH_UNCONFIGURED")
	}
	body, _ := json.Marshal(g.Map{"user_id": auth.UserID, "idempotency_key": key})
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(config.Agent.BaseURL, "/")+"/internal/tasks/"+url.PathEscape(taskID)+"/"+action, bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return fail("TASK_ACTION_UNAVAILABLE")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fail("TASK_ACTION_REJECTED")
	}
	var result struct {
		TaskID string `json:"task_id"`
		Status string `json:"status"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&result) != nil || result.TaskID == "" {
		return fail("TASK_ACTION_INVALID_RESPONSE")
	}
	if action == "cancel" {
		_, err = mojingdb.DB().Exec(ctx, `UPDATE backend.backend_tasks SET status='cancelled', retryable=true, status_changed_at=now(), updated_at=now() WHERE task_id=$1 AND user_id=$2 AND status NOT IN ('completed','failed','cancelled') AND deleted=false`, taskID, auth.UserID)
		if err != nil {
			return "", "", err
		}
		// Cancel closes the task and the card: later history and progress
		// refresh must not restore a cancelled failure card.
		if err = persistDismissedTaskCard(ctx, auth.UserID, taskID); err != nil {
			return "", "", err
		}
	} else {
		_, err = mojingdb.DB().Exec(ctx, `INSERT INTO backend.backend_tasks (id,task_id,user_id,session_id,service_domain,task_type,status,title,retryable,created_at,updated_at,deleted)
		SELECT $1::uuid,$2,user_id,session_id,service_domain,task_type,'requested',title,true,now(),now(),false FROM backend.backend_tasks WHERE task_id=$3 AND user_id=$4 AND deleted=false
		ON CONFLICT (task_id) DO NOTHING`, uuid.NewString(), result.TaskID, taskID, auth.UserID)
		if err != nil {
			return "", "", err
		}
	}
	mojingrealtime.Publish(ctx, auth.UserID, "tasks", "task.changed", "task", result.TaskID, "", g.Map{"task_id": result.TaskID})
	return result.TaskID, result.Status, nil
}

// dismissFailedTaskCard records that the user closed a failed or cancelled task
// card. History and later status projections must not show that card again.
func dismissFailedTaskCard(ctx context.Context, userID, taskID string, record gdb.Record) (string, string, error) {
	status := record["status"].String()
	if !canDismissTaskCard(status, record["card_json"].String()) {
		return "", "", gerror.NewCode(gcode.CodeBusinessValidationFailed, "TASK_NOT_DISMISSABLE")
	}
	if err := persistDismissedTaskCard(ctx, userID, taskID); err != nil {
		return "", "", err
	}
	mojingrealtime.Publish(ctx, userID, "tasks", "task.changed", "task", taskID, "", g.Map{"task_id": taskID})
	return taskID, status, nil
}

func persistDismissedTaskCard(ctx context.Context, userID, taskID string) error {
	return mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec(`UPDATE backend.backend_tasks
			SET card_json = '{"dismissed":true}'::jsonb, updated_at = now()
			WHERE task_id = $1 AND user_id = $2 AND deleted = false`, taskID, userID); err != nil {
			return err
		}
		_, err := tx.Exec(`UPDATE backend.chat_messages
			SET card_json = NULL, updated_at = now()
			WHERE user_id = $2::uuid AND deleted = false
			  AND card_json->>'card_kind' = 'task'
			  AND (
			    coalesce(card_json->'task'->>'task_id', '') = $1
			    OR coalesce(task_id, '') = $1
			  )`, taskID, userID)
		return err
	})
}

func canDismissTaskCard(status, cardJSON string) bool {
	if mojingcard.Dismissed(cardJSON) {
		return true
	}
	if status == "failed" || status == "cancelled" {
		return true
	}
	if status != "completed" {
		return false
	}
	var card map[string]interface{}
	if json.Unmarshal([]byte(strings.TrimSpace(cardJSON)), &card) != nil || card == nil {
		return false
	}
	if g.NewVar(card["card_kind"]).String() != "task" {
		return false
	}
	task, _ := card["task"].(map[string]interface{})
	if task == nil {
		return false
	}
	taskStatus := g.NewVar(task["status"]).String()
	return taskStatus == "failed" || taskStatus == "cancelled"
}
