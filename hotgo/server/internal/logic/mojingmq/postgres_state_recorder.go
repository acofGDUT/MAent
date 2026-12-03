package mojingmq

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingcard "hotgo/internal/logic/mojing/card"
)

const (
	defaultPostgresConsumerName = "hotgo-skin-analysis-status-consumer"
	defaultSkinAnalysisDomain   = "skin_analysis"
	defaultSkinAnalysisTaskType = "analyze_skin"
	defaultSkinAnalysisName     = "Skin analysis"
)

type PostgresStateRecorderSettings struct {
	DB            gdb.DB
	ConsumerName  string
	ConsumerGroup string
	ServiceDomain string
	TaskType      string
	DisplayName   string
}

type PostgresStateRecorder struct {
	db            gdb.DB
	consumerName  string
	consumerGroup string
	serviceDomain string
	taskType      string
	displayName   string
}

func NewPostgresStateRecorder(settings PostgresStateRecorderSettings) *PostgresStateRecorder {
	db := settings.DB
	consumerName := strings.TrimSpace(settings.ConsumerName)
	if consumerName == "" {
		consumerName = defaultPostgresConsumerName
	}
	serviceDomain := strings.TrimSpace(settings.ServiceDomain)
	if serviceDomain == "" {
		serviceDomain = defaultSkinAnalysisDomain
	}
	taskType := strings.TrimSpace(settings.TaskType)
	if taskType == "" {
		taskType = defaultSkinAnalysisTaskType
	}
	displayName := strings.TrimSpace(settings.DisplayName)
	if displayName == "" {
		displayName = defaultSkinAnalysisName
	}
	return &PostgresStateRecorder{
		db:            db,
		consumerName:  consumerName,
		consumerGroup: strings.TrimSpace(settings.ConsumerGroup),
		serviceDomain: serviceDomain,
		taskType:      taskType,
		displayName:   displayName,
	}
}

func (r *PostgresStateRecorder) Record(ctx context.Context, record SkinAnalysisStateRecord) error {
	if r.db == nil {
		r.db = g.DB()
	}
	if r.db == nil {
		return fmt.Errorf("postgres state recorder db is required")
	}
	normalized, err := r.normalizeStateRecord(record)
	if err != nil {
		return err
	}
	return r.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		claim, err := r.claimConsumedMessage(tx, normalized)
		if err != nil {
			return err
		}
		if claim.Status == "succeeded" || claim.Status == "ignored" {
			return nil
		}

		existing, err := r.getExistingTask(tx, normalized.TaskID)
		if err != nil {
			return err
		}
		decision := decideSkinAnalysisProjection(record, existing)
		if !decision.Project {
			return r.finishConsumedMessage(tx, claim.ID, "ignored", decision.IgnoreReason)
		}

		taskRowID := ""
		if existing == nil {
			taskRowID, err = r.insertTask(tx, normalized)
		} else {
			taskRowID = existing.ID
			err = r.updateTask(tx, normalized, existing.ID)
		}
		if err != nil {
			return err
		}
		if decision.Notify {
			if err := r.insertNotification(tx, normalized, taskRowID); err != nil {
				return err
			}
		}
		return r.finishConsumedMessage(tx, claim.ID, "succeeded", "")
	})
}

type postgresSkinAnalysisRecord struct {
	SkinAnalysisStateRecord
	MsgID           string
	UserID          string
	SessionID       any
	MessageID       any
	TaskID          string
	ContentID       any
	ProgressPercent any
	CardJSON        string
	RenderViewID    any
	DetailURL       any
	EventTime       time.Time
	Sequence        any
	PayloadSnapshot string
	ActionParams    string
}

type consumedMessageClaim struct {
	ID     string
	Status string
}

type existingSkinAnalysisTask struct {
	ID                   string
	Status               string
	LastEventSequence    int
	HasLastEventSequence bool
}

type skinAnalysisProjectionDecision struct {
	Project      bool
	Notify       bool
	IgnoreReason string
}

func normalizeSkinAnalysisStateRecord(record SkinAnalysisStateRecord) (postgresSkinAnalysisRecord, error) {
	return defaultPostgresStateRecorderForPureFunctions().normalizeStateRecord(record)
}

func (r *PostgresStateRecorder) normalizeStateRecord(record SkinAnalysisStateRecord) (postgresSkinAnalysisRecord, error) {
	msgID, err := requiredText("msg_id", record.MsgID)
	if err != nil {
		return postgresSkinAnalysisRecord{}, err
	}
	userID, err := requiredText("user_id", record.UserID)
	if err != nil {
		return postgresSkinAnalysisRecord{}, err
	}
	taskID, err := requiredText("task_id", record.TaskID)
	if err != nil {
		return postgresSkinAnalysisRecord{}, err
	}
	sessionID := optionalText(record.SessionID)
	messageID := optionalText(record.MessageID)
	contentID := optionalText(firstNonEmpty(record.ContentID, extraString(record.Extra, "content_id"), record.BusinessRefID, extraString(record.Extra, "business_ref_id")))
	renderViewID := optionalText(firstNonEmpty(record.RenderViewID, extraString(record.Extra, "render_view_id")))
	eventTime, err := skinAnalysisEventTime(record)
	if err != nil {
		return postgresSkinAnalysisRecord{}, err
	}
	payloadSnapshot, err := jsonObjectString(record.EnvelopeSnapshot)
	if err != nil {
		return postgresSkinAnalysisRecord{}, err
	}
	actionParams, err := json.Marshal(map[string]interface{}{
		"task_id":        taskID,
		"service_domain": r.serviceDomain,
		"status":         record.Status,
	})
	if err != nil {
		return postgresSkinAnalysisRecord{}, err
	}
	recordForProjection := record
	// Known task domains use HotGo's builder regardless of upstream layout.
	if generated := r.fallbackCard(record, contentID); generated != nil {
		recordForProjection.Card = generated
		recordForProjection.Card["revision"] = 1
	}
	cardJSON, err := mojingcard.JSON(recordForProjection.Card)
	if err != nil {
		return postgresSkinAnalysisRecord{}, err
	}
	sequence := any(nil)
	if record.Sequence > 0 {
		sequence = record.Sequence
	}
	normalized := postgresSkinAnalysisRecord{
		SkinAnalysisStateRecord: recordForProjection,
		MsgID:                   msgID,
		UserID:                  userID,
		SessionID:               sessionID,
		MessageID:               messageID,
		TaskID:                  taskID,
		ContentID:               contentID,
		ProgressPercent:         taskProgress(record),
		CardJSON:                string(cardJSON),
		RenderViewID:            renderViewID,
		DetailURL:               optionalText(firstNonEmpty(record.DetailURL, extraString(record.Extra, "detail_url"))),
		EventTime:               eventTime,
		Sequence:                sequence,
		PayloadSnapshot:         payloadSnapshot,
		ActionParams:            string(actionParams),
	}
	if strings.TrimSpace(normalized.SchemaVersion) == "" {
		normalized.SchemaVersion = "1.0"
	}
	return normalized, nil
}

func (r *PostgresStateRecorder) claimConsumedMessage(tx gdb.TX, record postgresSkinAnalysisRecord) (consumedMessageClaim, error) {
	row, err := tx.GetOne(`
insert into backend.mq_consumed_messages (
  id, consumer_name, consumer_group, msg_id, broker_message_id, schema_version,
  idempotency_key, trace_id, event_type, producer_name, user_id, session_id, task_id,
  status, consume_attempts, started_at, envelope_snapshot, created_at, updated_at, deleted
) values (
  ?::uuid, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
  'processing', 1, now(), ?::jsonb, now(), now(), false
)
on conflict (consumer_name, idempotency_key) where deleted = false do update set
  consume_attempts = backend.mq_consumed_messages.consume_attempts + 1,
  status = case
    when backend.mq_consumed_messages.status in ('succeeded','ignored') then backend.mq_consumed_messages.status
    else 'processing'
  end,
  started_at = case
    when backend.mq_consumed_messages.status in ('succeeded','ignored') then backend.mq_consumed_messages.started_at
    else now()
  end,
  updated_at = now(),
  last_error_code = null,
  last_error_message = null
returning id, status
`,
		uuid.NewString(),
		r.consumerName,
		r.consumerGroup,
		record.MsgID,
		optionalText(record.BrokerMessageID),
		record.SchemaVersion,
		record.IdempotencyKey,
		record.TraceID,
		record.EventType,
		optionalText(record.Producer),
		record.UserID,
		record.SessionID,
		record.TaskID,
		record.PayloadSnapshot,
	)
	if err != nil {
		return consumedMessageClaim{}, err
	}
	if row.IsEmpty() {
		return consumedMessageClaim{}, fmt.Errorf("mq_consumed_messages claim returned no row")
	}
	return consumedMessageClaim{
		ID:     row["id"].String(),
		Status: row["status"].String(),
	}, nil
}

func (r *PostgresStateRecorder) getExistingTask(tx gdb.TX, taskID string) (*existingSkinAnalysisTask, error) {
	row, err := tx.GetOne(`
select id, status, last_event_sequence
from backend.backend_tasks
where task_id = ? and deleted = false
for update
`, taskID)
	if err != nil {
		return nil, err
	}
	if row.IsEmpty() {
		return nil, nil
	}
	task := &existingSkinAnalysisTask{
		ID:     row["id"].String(),
		Status: row["status"].String(),
	}
	if value := row["last_event_sequence"]; value != nil && !value.IsNil() {
		task.LastEventSequence = value.Int()
		task.HasLastEventSequence = true
	}
	return task, nil
}

func (r *PostgresStateRecorder) insertTask(tx gdb.TX, record postgresSkinAnalysisRecord) (string, error) {
	taskRowID := uuid.NewString()
	status, failureCode, failureMessage, retryable := persistTaskStatus(record)
	_, err := tx.Exec(`
insert into backend.backend_tasks (
  id, task_id, external_task_id, user_id, session_id, message_id, service_domain, task_type,
  status, stage, progress_percent, status_changed_at, title, result_summary, card_json, content_id, render_view_id,
  detail_url, failure_code, failure_message, retryable, trace_id, last_event_type, last_event_msg_id,
  last_idempotency_key, last_event_at, last_event_sequence, created_at, updated_at, deleted
) values (
  ?::uuid, ?, ?, ?, ?, ?, ?, ?,
  ?, ?, ?, ?, ?, ?, ?, ?, ?,
  ?, ?, ?, ?, ?, ?,
  ?, ?, ?, ?, now(), now(), false
)
`,
		taskRowID,
		record.TaskID,
		optionalText(record.ExternalTaskID),
		record.UserID,
		record.SessionID,
		record.MessageID,
		r.serviceDomain,
		r.taskType,
		status,
		optionalText(record.Stage),
		record.ProgressPercent,
		record.EventTime,
		r.taskTitle(record.SkinAnalysisStateRecord),
		taskResultSummary(record.SkinAnalysisStateRecord),
		nullableJSON(record.CardJSON),
		record.ContentID,
		record.RenderViewID,
		record.DetailURL,
		failureCode,
		failureMessage,
		retryable,
		record.TraceID,
		record.EventType,
		record.MsgID,
		record.IdempotencyKey,
		record.EventTime,
		record.Sequence,
	)
	if err != nil {
		return "", err
	}
	return taskRowID, nil
}

func (r *PostgresStateRecorder) updateTask(tx gdb.TX, record postgresSkinAnalysisRecord, taskRowID string) error {
	status, failureCode, failureMessage, retryable := persistTaskStatus(record)
	_, err := tx.Exec(`
update backend.backend_tasks set
  status = ?,
  stage = ?,
	  external_task_id = coalesce(nullif(?::text, ''), external_task_id),
	  progress_percent = coalesce(?, progress_percent),
  status_changed_at = ?,
	  title = coalesce(nullif(?::text, ''), title),
	  result_summary = ?,
	  card_json = CASE
	    WHEN coalesce(card_json->>'dismissed', '') = 'true'
	      AND coalesce(?::jsonb->>'card_kind', '') <> 'result'
	      THEN card_json
	    WHEN ?::jsonb IS NULL THEN card_json
	    ELSE jsonb_set(?::jsonb, '{revision}', to_jsonb(coalesce((card_json->>'revision')::bigint,0)+1))
	  END,
	  content_id = coalesce(nullif(?::varchar, ''), content_id),
	  render_view_id = coalesce(nullif(?::varchar, ''), render_view_id),
  detail_url = coalesce(nullif(?::text, ''), detail_url),
  failure_code = ?,
  failure_message = ?,
  retryable = ?,
  trace_id = ?,
  last_event_type = ?,
  last_event_msg_id = ?,
  last_idempotency_key = ?,
  last_event_at = ?,
  last_event_sequence = coalesce(?, last_event_sequence),
  updated_at = now()
where id = ?::uuid and deleted = false
`,
		status,
		optionalText(record.Stage),
		optionalText(record.ExternalTaskID),
		record.ProgressPercent,
		record.EventTime,
		r.taskTitle(record.SkinAnalysisStateRecord),
		taskResultSummary(record.SkinAnalysisStateRecord),
		nullableJSON(record.CardJSON),
		nullableJSON(record.CardJSON),
		nullableJSON(record.CardJSON),
		record.ContentID,
		record.RenderViewID,
		record.DetailURL,
		failureCode,
		failureMessage,
		retryable,
		record.TraceID,
		record.EventType,
		record.MsgID,
		record.IdempotencyKey,
		record.EventTime,
		record.Sequence,
		taskRowID,
	)
	return err
}

func persistTaskStatus(record postgresSkinAnalysisRecord) (status string, failureCode any, failureMessage any, retryable bool) {
	status = record.Status
	failureCode = optionalText(record.ErrorCode)
	failureMessage = taskFailureMessage(record.SkinAnalysisStateRecord)
	retryable = taskFailureRetryable(record.SkinAnalysisStateRecord)
	if record.Status == "completed" && valueText(record.ContentID) == "" && strings.TrimSpace(record.BusinessRefID) == "" && extraString(record.Extra, "result_id") == "" {
		status = "failed"
		failureCode = "RESULT_REF_MISSING"
		if failureMessage == nil {
			failureMessage = "completed event missing result reference"
		}
		retryable = true
	}
	return
}

func (r *PostgresStateRecorder) insertNotification(tx gdb.TX, record postgresSkinAnalysisRecord, taskRowID string) error {
	notificationType, level, title, body := r.notificationFields(record.SkinAnalysisStateRecord)
	_, err := tx.Exec(`
insert into backend.notifications (
  id, user_id, notification_type, level, title, body, source_type, source_id,
  dedupe_key, action_type, action_params, created_at, updated_at, deleted
) values (
  ?::uuid, ?, ?, ?, ?, ?, 'backend_task', ?,
  ?, 'open_task', ?::jsonb, now(), now(), false
)
on conflict (user_id, dedupe_key) where deleted = false do nothing
`,
		uuid.NewString(),
		record.UserID,
		notificationType,
		level,
		title,
		body,
		taskRowID,
		fmt.Sprintf("%s:%s:%s", r.serviceDomain, record.TaskID, record.Status),
		record.ActionParams,
	)
	return err
}

func (r *PostgresStateRecorder) finishConsumedMessage(tx gdb.TX, consumedID string, status string, reason string) error {
	_, err := tx.Exec(`
update backend.mq_consumed_messages set
  status = ?,
  finished_at = now(),
  updated_at = now(),
  last_error_code = nullif(?, ''),
  last_error_message = nullif(?, '')
where id = ?::uuid and deleted = false
`, status, reason, reason, consumedID)
	return err
}

func decideSkinAnalysisProjection(record SkinAnalysisStateRecord, existing *existingSkinAnalysisTask) skinAnalysisProjectionDecision {
	decision := skinAnalysisProjectionDecision{
		Project: true,
		Notify:  isTerminalSkinAnalysisStatus(record.Status),
	}
	if existing == nil {
		return decision
	}
	if isTerminalSkinAnalysisStatus(existing.Status) {
		decision.Project = false
		decision.Notify = false
		decision.IgnoreReason = "existing_task_terminal"
		return decision
	}
	if record.Status == "requested" && existing.Status != "" && existing.Status != "requested" {
		decision.Project = false
		decision.Notify = false
		decision.IgnoreReason = "requested_would_downgrade_task"
		return decision
	}
	if record.Status == "accepted" && existing.Status != "" && existing.Status != "requested" && existing.Status != "accepted" {
		decision.Project = false
		decision.Notify = false
		decision.IgnoreReason = "accepted_would_downgrade_task"
		return decision
	}
	if record.Status == "progress" && record.Sequence > 0 && existing.HasLastEventSequence && record.Sequence <= existing.LastEventSequence {
		decision.Project = false
		decision.Notify = false
		decision.IgnoreReason = "progress_sequence_not_newer"
		return decision
	}
	return decision
}

func isTerminalSkinAnalysisStatus(status string) bool {
	switch status {
	case "completed", "failed", "cancelled":
		return true
	default:
		return false
	}
}

func requiredText(field string, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("%s is required", field)
	}
	return value, nil
}

func optionalText(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func nullableJSON(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func taskProgress(record SkinAnalysisStateRecord) any {
	if record.Status == "completed" {
		return 100
	}
	if record.ProgressPercent < 0 || record.ProgressPercent > 100 {
		return nil
	}
	return record.ProgressPercent
}

func jsonObjectString(raw []byte) (string, error) {
	if len(raw) == 0 {
		return "{}", nil
	}
	var value interface{}
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	if _, ok := value.(map[string]interface{}); !ok {
		return "", fmt.Errorf("json snapshot must be an object")
	}
	return string(raw), nil
}

func skinAnalysisEventTime(record SkinAnalysisStateRecord) (time.Time, error) {
	candidates := []string{}
	switch record.Status {
	case "accepted":
		candidates = append(candidates, record.AcceptedAt)
	case "progress":
		candidates = append(candidates, record.UpdatedAt)
	case "completed":
		candidates = append(candidates, record.CompletedAt)
	case "failed":
		candidates = append(candidates, record.FailedAt)
	case "cancelled":
		candidates = append(candidates, record.CancelledAt)
	}
	candidates = append(candidates, record.UpdatedAt, record.Timestamp)
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		parsed, err := time.Parse(time.RFC3339Nano, candidate)
		if err != nil {
			return time.Time{}, err
		}
		return parsed.UTC(), nil
	}
	return time.Now().UTC(), nil
}

func extraString(extra map[string]interface{}, key string) string {
	if extra == nil {
		return ""
	}
	value, ok := extra[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case fmt.Stringer:
		return strings.TrimSpace(typed.String())
	default:
		return ""
	}
}

func taskTitle(record SkinAnalysisStateRecord) string {
	return taskTitleFor(record, defaultSkinAnalysisName)
}

func (r *PostgresStateRecorder) taskTitle(record SkinAnalysisStateRecord) string {
	return taskTitleFor(record, r.displayName)
}

func (r *PostgresStateRecorder) fallbackCard(record SkinAnalysisStateRecord, contentID any) map[string]interface{} {
	sourceKind := map[string]string{
		"deep_research":    "deep_report",
		"skin_diary":       "skin_diary",
		"skinvault":        "skincare_cabinet",
		"skincare_cabinet": "skincare_cabinet",
	}[strings.TrimSpace(r.serviceDomain)]
	if sourceKind == "" || strings.TrimSpace(record.TaskID) == "" {
		return nil
	}
	taskID := strings.TrimSpace(record.TaskID)
	resultID := firstNonEmpty(valueText(contentID), record.BusinessRefID, extraString(record.Extra, "result_id"))
	if record.Status == "completed" && resultID != "" {
		result, err := mojingcard.ResultCard(
			"task:"+taskID,
			sourceKind,
			r.taskTitle(record),
			firstNonEmpty(record.ResultSummary, "任务已完成，可查看结果。"),
			taskID,
			resultID,
			valueText(contentID),
			record.DetailURL,
		)
		if err == nil {
			return result
		}
	}
	status := record.Status
	if status == "requested" || status == "accepted" || status == "progress" {
		status = "active"
	}
	retryable := record.Retryable
	if status == "failed" {
		retryable = true
	}
	task, err := mojingcard.TaskCard(
		"task:"+taskID,
		sourceKind,
		r.taskTitle(record),
		firstNonEmpty(record.Message, "任务正在后台处理中。"),
		taskID,
		status,
		record.ProgressPercent,
		retryable,
	)
	if err != nil {
		return nil
	}
	if record.Status == "completed" && resultID == "" {
		task["primary_action"] = nil
		task["secondary_action"] = nil
		task["body"] = "任务已完成，结果暂不可查看。"
	}
	return task
}

func valueText(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func taskTitleFor(record SkinAnalysisStateRecord, displayName string) string {
	if title := extraString(record.Extra, "title"); title != "" {
		return title
	}
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		displayName = defaultSkinAnalysisName
	}
	return displayName + " task"
}

func taskResultSummary(record SkinAnalysisStateRecord) any {
	if strings.TrimSpace(record.ResultSummary) != "" {
		return strings.TrimSpace(record.ResultSummary)
	}
	for _, key := range []string{"result_summary", "summary"} {
		if value := extraString(record.Extra, key); value != "" {
			return value
		}
	}
	if strings.TrimSpace(record.Message) != "" {
		return strings.TrimSpace(record.Message)
	}
	return nil
}

func taskFailureMessage(record SkinAnalysisStateRecord) any {
	switch record.Status {
	case "failed":
		if strings.TrimSpace(record.Message) != "" {
			return strings.TrimSpace(record.Message)
		}
		if strings.TrimSpace(record.FailureStage) != "" {
			return strings.TrimSpace(record.FailureStage)
		}
	case "cancelled":
		if strings.TrimSpace(record.CancelReason) != "" {
			return strings.TrimSpace(record.CancelReason)
		}
		if strings.TrimSpace(record.Message) != "" {
			return strings.TrimSpace(record.Message)
		}
	}
	return nil
}

func taskFailureRetryable(record SkinAnalysisStateRecord) bool {
	return record.Status == "failed" && record.Retryable
}

func notificationFields(record SkinAnalysisStateRecord) (notificationType string, level string, title string, body any) {
	return defaultPostgresStateRecorderForPureFunctions().notificationFields(record)
}

func (r *PostgresStateRecorder) notificationFields(record SkinAnalysisStateRecord) (notificationType string, level string, title string, body any) {
	displayName := strings.TrimSpace(r.displayName)
	if displayName == "" {
		displayName = defaultSkinAnalysisName
	}
	switch record.Status {
	case "completed":
		return "task_completed", "success", displayName + " completed", taskResultSummary(record)
	case "failed":
		return "task_failed", "error", displayName + " failed", taskFailureMessage(record)
	case "cancelled":
		return "task_cancelled", "warning", displayName + " cancelled", taskFailureMessage(record)
	default:
		return "task_status", "info", displayName + " updated", taskResultSummary(record)
	}
}

func defaultPostgresStateRecorderForPureFunctions() *PostgresStateRecorder {
	return &PostgresStateRecorder{
		consumerName:  defaultPostgresConsumerName,
		serviceDomain: defaultSkinAnalysisDomain,
		taskType:      defaultSkinAnalysisTaskType,
		displayName:   defaultSkinAnalysisName,
	}
}
