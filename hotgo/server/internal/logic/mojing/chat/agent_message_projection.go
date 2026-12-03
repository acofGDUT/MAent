package chat

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"os"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingcard "hotgo/internal/logic/mojing/card"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	mojingrealtime "hotgo/internal/logic/mojinginfra/realtime"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

// AgentMessagePublisher is the external realtime boundary used after HotGo has
// durably stored an Agent-authored message.
type AgentMessagePublisher interface {
	PublishAgentMessageChanged(ctx context.Context, userID, sessionID, messageID, traceID string)
}

type defaultAgentMessagePublisher struct{}

func (defaultAgentMessagePublisher) PublishAgentMessageChanged(
	ctx context.Context,
	userID, sessionID, messageID, traceID string,
) {
	mojingrealtime.Publish(ctx, userID, "messages", "messages.changed", "chat_session", sessionID, traceID, g.Map{
		"action":               "agent_message_projected",
		"session_id":           sessionID,
		"assistant_message_id": messageID,
		"sync_path":            "/api/mojing/messages/sync",
	})
}

// ProjectAgentMessage is the authoritative HotGo ingress for proactive Agent
// messages. Agent generates text; HotGo owns persistence, ordering and push.
func (s *sMojingChat) ProjectAgentMessage(
	ctx context.Context,
	req g.Map,
	meta service.MojingRequestContext,
) (g.Map, error) {
	if err := authenticateAgentMessageProjection(ctx, meta.Authorization); err != nil {
		return nil, err
	}

	userID := shared.StringField(req, "user_id")
	sessionID := shared.StringField(req, "session_id")
	content := strings.TrimSpace(shared.StringField(req, "content"))
	var messageCard map[string]interface{}
	var err error
	if rawEvent, ok := req["event"]; ok && rawEvent != nil {
		var eventID string
		messageCard, eventID, err = mojingcard.FromBusinessEvent(rawEvent)
		if err != nil {
			return nil, shared.Fail(gcode.CodeInvalidParameter, "AGENT_BUSINESS_EVENT_INVALID")
		}
		req["idempotency_key"] = eventID
		req["source_type"] = "business_event"
	}
	if rawCard, ok := req["card"]; ok && rawCard != nil {
		if messageCard != nil {
			return nil, shared.Fail(gcode.CodeInvalidParameter, "AGENT_MESSAGE_AMBIGUOUS")
		}
		messageCard, err = mojingcard.Normalize(rawCard)
		if err != nil {
			return nil, shared.Fail(gcode.CodeInvalidParameter, "AGENT_MESSAGE_CARD_INVALID")
		}
	}
	idempotencyKey := shared.StringField(req, "idempotency_key")
	if _, err := uuid.Parse(userID); err != nil {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AGENT_MESSAGE_USER_INVALID")
	}
	if sessionID == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AGENT_MESSAGE_SESSION_REQUIRED")
	}
	if content == "" && messageCard == nil {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AGENT_MESSAGE_CONTENT_REQUIRED")
	}
	if idempotencyKey == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AGENT_MESSAGE_IDEMPOTENCY_KEY_REQUIRED")
	}

	traceID := shared.FirstText(shared.StringField(req, "trace_id"), meta.TraceID)
	message, created, err := s.appendAgentMessageWithCard(
		ctx,
		userID,
		sessionID,
		content,
		idempotencyKey,
		shared.FirstText(shared.StringField(req, "source_type"), "system_activation"),
		shared.StringField(req, "source_id"),
		traceID,
		messageCard,
	)
	if err != nil {
		return nil, err
	}
	message["created"] = created
	if created {
		s.agentMessagePublisher.PublishAgentMessageChanged(
			ctx,
			userID,
			sessionID,
			g.NewVar(message["message_id"]).String(),
			traceID,
		)
	}
	return message, nil
}

// RefreshAgentImageDownload turns a stored stable or expired photo URL into a
// download URL signed for the current request. The vision model receives that
// direct link; the stored record is left unchanged.
func (s *sMojingChat) RefreshAgentImageDownload(
	ctx context.Context,
	req g.Map,
	meta service.MojingRequestContext,
) (g.Map, error) {
	if err := authenticateAgentMessageProjection(ctx, meta.Authorization); err != nil {
		return nil, err
	}
	downloadURL, err := service.MojingMedia().RefreshDownloadURL(ctx, shared.StringField(req, "url"))
	if err != nil {
		return nil, err
	}
	return g.Map{"download_url": downloadURL}, nil
}

// ProjectAgentHardwareDialogue accepts the completed device turn from Mojing
// Agent. It shares the projection token with proactive Agent messages; device
// credentials are not available to the Agent container.
func (s *sMojingChat) ProjectAgentHardwareDialogue(
	ctx context.Context,
	req g.Map,
	meta service.MojingRequestContext,
) (g.Map, error) {
	if err := authenticateAgentMessageProjection(ctx, meta.Authorization); err != nil {
		return nil, err
	}
	return s.projectHardwareDialogue(ctx, req, meta)
}

func authenticateAgentMessageProjection(ctx context.Context, authorization string) error {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return err
	}
	ref := strings.TrimSpace(config.Runtime.Auth.AgentProjectionTokenRef)
	if ref == "" {
		ref = "env://MOJING_AGENT_PROJECTION_TOKEN"
	}
	expected := resolveAgentProjectionToken(ref)
	if expected == "" {
		return shared.Fail(gcode.CodeInternalError, "AGENT_MESSAGE_AUTH_UNCONFIGURED")
	}
	actual := strings.TrimSpace(authorization)
	if strings.HasPrefix(strings.ToLower(actual), "bearer ") {
		actual = strings.TrimSpace(actual[len("Bearer "):])
	} else {
		actual = ""
	}
	if len(actual) != len(expected) || subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) != 1 {
		return shared.Fail(gcode.CodeNotAuthorized, "AGENT_MESSAGE_AUTH_INVALID")
	}
	return nil
}

func resolveAgentProjectionToken(ref string) string {
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(ref, "env://") {
		return strings.TrimSpace(os.Getenv(strings.TrimPrefix(ref, "env://")))
	}
	return ref
}

func (s *sMojingChat) appendAgentMessage(
	ctx context.Context,
	userID, sessionID, content, idempotencyKey, sourceType, sourceID, traceID string,
) (g.Map, bool, error) {
	return s.appendAgentMessageWithCard(ctx, userID, sessionID, content, idempotencyKey, sourceType, sourceID, traceID, nil)
}

func (s *sMojingChat) appendAgentMessageWithCard(
	ctx context.Context,
	userID, sessionID, content, idempotencyKey, sourceType, sourceID, traceID string,
	messageCard map[string]interface{},
) (g.Map, bool, error) {
	var out g.Map
	if sourceType == "business_event" {
		idempotencyKey = sessionID + ":" + idempotencyKey
	}
	cardJSON, err := mojingcard.JSON(messageCard)
	if err != nil {
		return nil, false, shared.Fail(gcode.CodeInvalidParameter, "AGENT_MESSAGE_CARD_INVALID")
	}
	var cardValue interface{}
	if len(cardJSON) > 0 {
		cardValue = string(cardJSON)
	}
	created := false
	err = mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		session, err := tx.GetOne(`
			select device_id::text as device_id
			from backend.chat_sessions
			where user_id = $1::uuid and session_id = $2 and status = 'active' and deleted = false
			for update
		`, userID, sessionID)
		if err != nil {
			return err
		}
		if session.IsEmpty() {
			return shared.Fail(gcode.CodeNotFound, "CHAT_SESSION_NOT_FOUND")
		}
		// A task must be queryable before its card can become visible. A late
		// creation snapshot must never reset an existing Kafka projection.
		if messageCard != nil {
			if task, ok := messageCard["task"].(map[string]interface{}); ok {
				taskID := g.NewVar(task["task_id"]).String()
				if taskID != "" {
					initialStatus := g.NewVar(task["status"]).String()
					if initialStatus == "active" || initialStatus == "" {
						initialStatus = "requested"
					}
					domain := g.NewVar(messageCard["source_kind"]).String()
					taskType := map[string]string{"skincare_cabinet": "cabinet_product_research", "skin_diary": "skin_diary_generation", "deep_report": "deep_research"}[domain]
					if domain == "deep_report" {
						domain = "deep_research"
					}
					_, err := tx.Exec(`INSERT INTO backend.backend_tasks
					(id,task_id,user_id,session_id,service_domain,task_type,status,title,progress_percent,retryable,card_json,trace_id,created_at,updated_at,deleted)
					VALUES ($1::uuid,$2,$3,$4,$5,$6,$10,$7,0,$11,CAST($8 AS jsonb),$9,now(),now(),false)
					ON CONFLICT (task_id) DO NOTHING`, uuid.NewString(), taskID, userID, sessionID, domain, taskType, g.NewVar(messageCard["title"]).String(), cardValue, traceID, initialStatus, g.NewVar(task["retryable"]).Bool())
					if err != nil {
						return err
					}
					owner, err := tx.GetOne(`SELECT user_id,status,card_json FROM backend.backend_tasks WHERE task_id=$1 AND deleted=false FOR UPDATE`, taskID)
					if err != nil {
						return err
					}
					if owner.IsEmpty() || owner["user_id"].String() != userID {
						return shared.Fail(gcode.CodeNotAuthorized, "TASK_FORBIDDEN")
					}
					previousStatus := owner["status"].String()
					dismissed := mojingcard.Dismissed(owner["card_json"].String())
					if !dismissed && previousStatus != "completed" && previousStatus != "failed" && previousStatus != "cancelled" && (initialStatus == "completed" || initialStatus == "failed" || initialStatus == "cancelled") {
						updated, err := tx.GetOne(`UPDATE backend.backend_tasks SET status=$2,card_json=jsonb_set(CAST($3 AS jsonb),'{revision}',to_jsonb(coalesce((card_json->>'revision')::bigint,0)+1)),retryable=$4,updated_at=now(),status_changed_at=now() WHERE task_id=$1 RETURNING card_json`, taskID, initialStatus, cardValue, g.NewVar(task["retryable"]).Bool())
						if err != nil {
							return err
						}
						owner["card_json"] = updated["card_json"]
					}
					incomingKind := g.NewVar(messageCard["card_kind"]).String()
					if dismissed && incomingKind != "result" {
						// The user already closed this failed card. A later failure
						// activation must not attach it to a new history message.
						messageCard = nil
						cardValue = nil
					} else if !dismissed {
						// Prefer the current task snapshot over a delayed creation event.
						var current map[string]interface{}
						if json.Unmarshal([]byte(owner["card_json"].String()), &current) == nil && current != nil {
							for key := range messageCard {
								delete(messageCard, key)
							}
							for key, value := range current {
								messageCard[key] = value
							}
							cardValue = owner["card_json"].String()
						}
					}
				}
			}
		}

		existing, err := tx.GetOne(`
			select message_id, session_id, message_seq, user_id::text as user_id,
			       device_id::text as device_id, sender_type, message_type,
			       coalesce(content, '') as content, coalesce(task_id, '') as task_id,
			       coalesce(trace_id, '') as trace_id, card_json, created_at
			from backend.chat_messages
			where user_id = $1::uuid and idempotency_key = $2 and deleted = false
			limit 1
		`, userID, idempotencyKey)
		if err != nil {
			return err
		}
		if !existing.IsEmpty() {
			if completedDecisionNeedsReoffer(existing, messageCard) {
				cardID := g.NewVar(messageCard["card_id"]).String()
				pending, err := tx.GetOne(`
					select message_id, session_id, message_seq, user_id::text as user_id,
					       device_id::text as device_id, sender_type, message_type,
					       coalesce(content, '') as content, coalesce(task_id, '') as task_id,
					       coalesce(trace_id, '') as trace_id, card_json, created_at
					from backend.chat_messages
					where user_id = $1::uuid and session_id = $2 and deleted = false
					  and card_json->>'card_id' = $3
					  and coalesce(card_json->>'selected_option_id', '') = ''
					  and coalesce(card_json->>'decision_status', 'pending') <> 'done'
					order by message_seq desc
					limit 1
				`, userID, sessionID, cardID)
				if err != nil {
					return err
				}
				if !pending.IsEmpty() {
					out = agentMessageResult(pending)
					return nil
				}
				idempotencyKey = idempotencyKey + ":reoffer:" + uuid.NewString()
			} else {
				out = agentMessageResult(existing)
				return nil
			}
		}

		seqVar, err := tx.GetValue(`
			select coalesce(max(message_seq), 0) + 1
			from backend.chat_messages
			where session_id = $1 and deleted = false
		`, sessionID)
		if err != nil {
			return err
		}
		messageSeq := seqVar.Int64()
		messageID := "chat_message_" + shared.HashShort(sessionID+idempotencyKey)
		row, err := tx.GetOne(`
			insert into backend.chat_messages (
			  id, message_id, session_id, message_seq, user_id, device_id,
			  sender_type, message_type, content, task_id, trace_id,
			  source_type, source_id, idempotency_key, card_json,
			  created_at, updated_at, deleted
			) values (
			  $1::uuid, $2, $3, $4, $5::uuid, $6::uuid,
			  'assistant', 'text', $7, $8, $9,
			  $10, $11, $12, CAST($13 AS jsonb),
			  now(), now(), false
			)
			returning message_id, session_id, message_seq, user_id::text as user_id,
			          device_id::text as device_id, sender_type, message_type,
			          content, coalesce(task_id, '') as task_id,
			          coalesce(trace_id, '') as trace_id, card_json, created_at
		`, uuid.NewString(), messageID, sessionID, messageSeq, userID,
			shared.NullText(session["device_id"].String()), content, shared.NullText(sourceID),
			traceID, sourceType, shared.NullText(sourceID), idempotencyKey, cardValue)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`
			update backend.chat_sessions
			set last_message_id = $2, last_message_at = $3, updated_at = now()
			where session_id = $1 and deleted = false
		`, sessionID, messageID, row["created_at"].Time()); err != nil {
			return err
		}
		out = agentMessageResult(row)
		created = true
		return nil
	})
	return out, created, err
}

func agentMessageResult(row gdb.Record) g.Map {
	result := g.Map{
		"message_id":   row["message_id"].String(),
		"session_id":   row["session_id"].String(),
		"message_seq":  row["message_seq"].Int64(),
		"user_id":      row["user_id"].String(),
		"device_id":    row["device_id"].String(),
		"sender_type":  row["sender_type"].String(),
		"message_type": row["message_type"].String(),
		"content":      row["content"].String(),
		"task_id":      row["task_id"].String(),
		"trace_id":     row["trace_id"].String(),
		"created_at":   shared.ISOTime(row["created_at"]),
	}
	if raw := strings.TrimSpace(row["card_json"].String()); raw != "" && raw != "null" {
		var messageCard map[string]interface{}
		if json.Unmarshal([]byte(raw), &messageCard) == nil && messageCard != nil {
			result["card"] = messageCard
		}
	}
	return result
}

func completedDecisionNeedsReoffer(existing gdb.Record, incoming map[string]interface{}) bool {
	if incoming == nil || g.NewVar(incoming["card_kind"]).String() != "decision" {
		return false
	}
	if strings.TrimSpace(g.NewVar(incoming["selected_option_id"]).String()) != "" {
		return false
	}
	if g.NewVar(incoming["decision_status"]).String() == "done" {
		return false
	}
	raw := strings.TrimSpace(existing["card_json"].String())
	if raw == "" || raw == "null" {
		return false
	}
	var stored map[string]interface{}
	if json.Unmarshal([]byte(raw), &stored) != nil || stored == nil {
		return false
	}
	if g.NewVar(stored["card_kind"]).String() != "decision" {
		return false
	}
	return strings.TrimSpace(g.NewVar(stored["selected_option_id"]).String()) != "" ||
		g.NewVar(stored["decision_status"]).String() == "done"
}
