package task

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"hotgo/internal/dao"
	mojingauth "hotgo/internal/logic/mojing/auth"
	mojingcard "hotgo/internal/logic/mojing/card"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"
)

type sMojingTask struct{}

func init() {
	service.RegisterMojingTask(New())
}

func New() service.IMojingTask {
	return &sMojingTask{}
}

func (s *sMojingTask) List(ctx context.Context, in *mojingin.TaskListInp) (*mojingin.TaskListModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	limit := boundedLimit(in.Limit)
	offset := boundedOffset(in.Offset)
	cols := dao.BackendTasks.Columns()
	model := dao.BackendTasks.Ctx(ctx).
		Where(cols.UserId, auth.UserID).
		Where(cols.Deleted, false)
	if taskType := strings.TrimSpace(in.TaskType); taskType != "" {
		if taskType == "deep_report" || taskType == "deep_research" {
			model = model.WhereIn(cols.TaskType, []string{"deep_report", "deep_research"})
		} else {
			model = model.Where(cols.TaskType, taskType)
		}
	}
	if status := strings.TrimSpace(in.Status); status != "" {
		model = model.Where(cols.Status, status)
	}
	total, err := model.Clone().Count()
	if err != nil {
		return nil, err
	}
	records, err := model.
		Fields(taskProjectionFields()).
		OrderDesc(cols.UpdatedAt).
		OrderDesc(cols.Id).
		Limit(offset, limit).
		All()
	if err != nil {
		return nil, err
	}
	tasks := make([]*mojingin.TaskModel, 0, len(records))
	for _, record := range records {
		tasks = append(tasks, taskModel(record))
	}
	return &mojingin.TaskListModel{
		Tasks:  tasks,
		Limit:  limit,
		Offset: offset,
		Total:  total,
	}, nil
}

func (s *sMojingTask) Detail(ctx context.Context, in *mojingin.TaskDetailInp) (*mojingin.TaskModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	record, err := findTask(ctx, auth.UserID, in.TaskID)
	if err != nil {
		return nil, err
	}
	return taskModel(record), nil
}

func (s *sMojingTask) Result(ctx context.Context, in *mojingin.TaskResultInp) (*mojingin.TaskResultModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	record, err := findTask(ctx, auth.UserID, in.TaskID)
	if err != nil {
		return nil, err
	}
	status := record["status"].String()
	switch status {
	case "failed", "cancelled":
		return nil, gerror.NewCode(gcode.CodeBusinessValidationFailed, firstText(record["failure_message"].String(), "TASK_FAILED"))
	case "completed":
	default:
		return nil, gerror.NewCode(gcode.CodeBusinessValidationFailed, "TASK_NOT_COMPLETED")
	}
	contentID := strings.TrimSpace(record["content_id"].String())
	if contentID == "" {
		return nil, gerror.NewCode(gcode.CodeBusinessValidationFailed, "TASK_RESULT_NOT_READY")
	}

	cols := dao.BackendTasks.Columns()
	_, _ = dao.BackendTasks.Ctx(ctx).
		Where(cols.UserId, auth.UserID).
		Where(cols.TaskId, in.TaskID).
		Where(cols.Deleted, false).
		Data(g.Map{
			cols.ResultReadAt: gdb.Raw("coalesce(result_read_at, now())"),
			cols.UpdatedAt:    gtime.Now(),
		}).
		Update()

	return &mojingin.TaskResultModel{
		TaskID:       record["task_id"].String(),
		ContentID:    contentID,
		RenderViewID: record["render_view_id"].String(),
		DetailURL:    normalizeDetailURL(record["detail_url"].String()),
		Title:        record["title"].String(),
		Summary:      record["result_summary"].String(),
		TraceID:      record["trace_id"].String(),
		Card:         cardFromRecord(record),
	}, nil
}

func findTask(ctx context.Context, userID, taskID string) (gdb.Record, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, gerror.NewCode(gcode.CodeNotFound, "TASK_NOT_FOUND")
	}
	cols := dao.BackendTasks.Columns()
	record, err := dao.BackendTasks.Ctx(ctx).
		Fields(taskProjectionFields()).
		Where(cols.UserId, userID).
		Where(cols.TaskId, taskID).
		Where(cols.Deleted, false).
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "TASK_NOT_FOUND")
	}
	return record, nil
}

func taskProjectionFields() []string {
	cols := dao.BackendTasks.Columns()
	return []string{
		cols.TaskId,
		cols.TaskType,
		cols.ExternalTaskId,
		cols.Status,
		cols.Stage,
		cols.ProgressPercent,
		cols.StatusChangedAt,
		cols.Title,
		cols.ResultSummary,
		cols.CardJson,
		cols.ContentId,
		cols.RenderViewId,
		cols.DetailUrl,
		cols.FailureCode,
		cols.FailureMessage,
		cols.Retryable,
		cols.TraceId,
		cols.CreatedAt,
		cols.UpdatedAt,
	}
}

func taskModel(record gdb.Record) *mojingin.TaskModel {
	status := record["status"].String()
	stage := record["stage"].String()
	dismissed := mojingcard.Dismissed(record["card_json"].String())
	var card map[string]interface{}
	if !dismissed {
		card = cardFromRecord(record)
	}
	return &mojingin.TaskModel{
		TaskID:          record["task_id"].String(),
		TaskType:        record["task_type"].String(),
		ExternalTaskID:  record["external_task_id"].String(),
		Status:          status,
		Stage:           stage,
		ProgressPercent: record["progress_percent"].Int(),
		StageLabel:      labelText(stage),
		StatusLabel:     labelText(status),
		Title:           record["title"].String(),
		Message:         taskMessage(record),
		ContentID:       record["content_id"].String(),
		RenderViewID:    record["render_view_id"].String(),
		FailureCode:     record["failure_code"].String(),
		FailureMessage:  record["failure_message"].String(),
		Retryable:       record["retryable"].Bool(),
		TraceID:         record["trace_id"].String(),
		StatusChangedAt: record["status_changed_at"].String(),
		CreatedAt:       record["created_at"].String(),
		UpdatedAt:       record["updated_at"].String(),
		Card:            card,
		CardDismissed:   dismissed,
	}
}

func cardFromRecord(record gdb.Record) map[string]interface{} {
	raw := strings.TrimSpace(record["card_json"].String())
	if raw == "" || raw == "null" {
		return nil
	}
	var value map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return nil
	}
	cardValue, err := mojingcard.Normalize(value)
	if err != nil {
		return nil
	}
	return cardValue
}

func taskMessage(record gdb.Record) string {
	if failure := strings.TrimSpace(record["failure_message"].String()); failure != "" {
		return failure
	}
	return record["result_summary"].String()
}

func boundedLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func boundedOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}

func labelText(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return strings.ReplaceAll(value, "_", " ")
}

func normalizeDetailURL(value string) string {
	return strings.TrimSpace(value)
}

func firstText(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
