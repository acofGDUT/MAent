package mojingmq

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"hotgo/internal/logic/mojingpush"
	mqmodel "hotgo/internal/model/mojingmq"
)

const (
	skinAnalysisEventPrefix   = "skin_analysis."
	skinAnalysisChannelPrefix = "skin_analysis"
)

type skinAnalysisEnvelope struct {
	SchemaVersion  string          `json:"schema_version"`
	MsgID          string          `json:"msg_id"`
	IdempotencyKey string          `json:"idempotency_key"`
	TraceID        string          `json:"trace_id"`
	Timestamp      string          `json:"timestamp"`
	Producer       string          `json:"producer"`
	EventType      string          `json:"event_type"`
	UserID         string          `json:"user_id"`
	TaskID         string          `json:"task_id,omitempty"`
	MessageID      string          `json:"message_id,omitempty"`
	SessionID      string          `json:"session_id,omitempty"`
	Payload        json.RawMessage `json:"payload"`
}

type SkinAnalysisStateRecord struct {
	SchemaVersion    string
	MsgID            string
	BrokerMessageID  string
	IdempotencyKey   string
	TraceID          string
	Timestamp        string
	Producer         string
	EventType        string
	UserID           string
	SessionID        string
	MessageID        string
	TaskID           string
	ExternalTaskID   string
	Status           string
	Stage            string
	ProgressPercent  int
	Message          string
	Sequence         int
	UpdatedAt        string
	AcceptedAt       string
	CompletedAt      string
	FailedAt         string
	CancelledAt      string
	ErrorCode        string
	Retryable        bool
	FailureStage     string
	CancelReason     string
	ContentID        string
	BusinessRefID    string
	RenderViewID     string
	DetailURL        string
	ResultSummary    string
	Card             map[string]interface{}
	Extra            map[string]interface{}
	EnvelopeSnapshot []byte
}

type SkinAnalysisIngressMeta struct {
	BrokerMessageID string
}

type ServiceStatusIngressSettings struct {
	EventPrefix   string
	ChannelPrefix string
}

type StateRecorder interface {
	Record(ctx context.Context, record SkinAnalysisStateRecord) error
}

type MemoryStateRecorder struct {
	mu      sync.Mutex
	records []SkinAnalysisStateRecord
}

func NewMemoryStateRecorder() *MemoryStateRecorder {
	return &MemoryStateRecorder{}
}

func (r *MemoryStateRecorder) Record(_ context.Context, record SkinAnalysisStateRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records = append(r.records, record)
	return nil
}

func (r *MemoryStateRecorder) Records() []SkinAnalysisStateRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	records := make([]SkinAnalysisStateRecord, len(r.records))
	copy(records, r.records)
	return records
}

type SkinAnalysisStateIngress struct {
	recorder      StateRecorder
	publisher     mojingpush.Publisher
	eventPrefix   string
	channelPrefix string
}

func NewSkinAnalysisStateIngress(recorder StateRecorder, publisher ...mojingpush.Publisher) *SkinAnalysisStateIngress {
	return NewServiceStatusIngress(
		recorder,
		ServiceStatusIngressSettings{
			EventPrefix:   skinAnalysisEventPrefix,
			ChannelPrefix: skinAnalysisChannelPrefix,
		},
		publisher...,
	)
}

func NewServiceStatusIngress(
	recorder StateRecorder,
	settings ServiceStatusIngressSettings,
	publisher ...mojingpush.Publisher,
) *SkinAnalysisStateIngress {
	eventPrefix := normalizeEventPrefix(settings.EventPrefix, skinAnalysisEventPrefix)
	ingress := &SkinAnalysisStateIngress{
		recorder:      recorder,
		eventPrefix:   eventPrefix,
		channelPrefix: normalizeChannelPrefix(settings.ChannelPrefix, eventPrefix),
	}
	if len(publisher) > 0 {
		ingress.publisher = publisher[0]
	}
	return ingress
}

func (s *SkinAnalysisStateIngress) Handle(ctx context.Context, body []byte) error {
	return s.HandleWithMeta(ctx, body, SkinAnalysisIngressMeta{})
}

func (s *SkinAnalysisStateIngress) HandleWithMeta(ctx context.Context, body []byte, meta SkinAnalysisIngressMeta) error {
	if s.recorder == nil {
		return fmt.Errorf("state recorder is required")
	}

	var envelope skinAnalysisEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return err
	}
	if envelope.MsgID == "" {
		return fmt.Errorf("msg_id is required")
	}
	if envelope.TraceID == "" {
		return fmt.Errorf("trace_id is required")
	}
	if envelope.IdempotencyKey == "" {
		return fmt.Errorf("idempotency_key is required")
	}
	status, ok := strings.CutPrefix(envelope.EventType, s.eventPrefix)
	if !ok || status == "" {
		return fmt.Errorf("unsupported event_type: %s", envelope.EventType)
	}

	payloadBody, err := payloadWithStatusFallback(envelope.Payload, status)
	if err != nil {
		return err
	}
	payload, err := mqmodel.ParseServiceStatusPayload(payloadBody, strings.TrimSuffix(s.eventPrefix, "."))
	if err != nil {
		return err
	}
	if payload.Status != status {
		return fmt.Errorf("event_type %s does not match payload status %s", envelope.EventType, payload.Status)
	}

	record := SkinAnalysisStateRecord{
		SchemaVersion:    envelope.SchemaVersion,
		MsgID:            envelope.MsgID,
		BrokerMessageID:  meta.BrokerMessageID,
		IdempotencyKey:   envelope.IdempotencyKey,
		TraceID:          envelope.TraceID,
		Timestamp:        envelope.Timestamp,
		Producer:         envelope.Producer,
		EventType:        envelope.EventType,
		UserID:           envelope.UserID,
		SessionID:        envelope.SessionID,
		MessageID:        firstNonEmpty(payload.MessageID, envelope.MessageID),
		TaskID:           firstNonEmpty(payload.TaskID, envelope.TaskID),
		ExternalTaskID:   payload.ExternalTaskID,
		Status:           payload.Status,
		Stage:            payload.Stage,
		ProgressPercent:  payload.ProgressPercent,
		Message:          payload.Message,
		Sequence:         payload.Sequence,
		UpdatedAt:        payload.UpdatedAt,
		AcceptedAt:       payload.AcceptedAt,
		CompletedAt:      payload.CompletedAt,
		FailedAt:         payload.FailedAt,
		CancelledAt:      payload.CancelledAt,
		ErrorCode:        payload.ErrorCode,
		Retryable:        payload.Retryable,
		FailureStage:     payload.FailureStage,
		CancelReason:     payload.CancelReason,
		ContentID:        payload.ContentID,
		BusinessRefID:    payload.BusinessRefID,
		RenderViewID:     payload.RenderViewID,
		DetailURL:        payload.DetailURL,
		ResultSummary:    payload.ResultSummary,
		Card:             payload.Card,
		Extra:            payload.Extra,
		EnvelopeSnapshot: append([]byte(nil), body...),
	}
	if err := s.recorder.Record(ctx, record); err != nil {
		return err
	}
	if s.publisher == nil {
		return nil
	}
	serviceDomain := strings.TrimSuffix(s.eventPrefix, ".")
	taskEvent := mojingpush.NewUserEvent(record.UserID, "tasks", mojingpush.RealtimeEvent{
		EventID:    record.MsgID,
		EventType:  "task.changed",
		SourceType: "task",
		SourceID:   record.TaskID,
		TraceID:    record.TraceID,
		OccurredAt: recordOccurredAt(record),
		Data: map[string]interface{}{
			"event_id":         record.MsgID,
			"resource":         "task",
			"action":           record.Status,
			"task_id":          record.TaskID,
			"external_task_id": record.ExternalTaskID,
			"service_domain":   serviceDomain,
			"status":           record.Status,
			"stage":            record.Stage,
			"progress_percent": record.ProgressPercent,
			"card":             record.Card,
			"error_code":       record.ErrorCode,
			"sync_path":        "/api/mojing/tasks/" + record.TaskID,
			"trace_id":         record.TraceID,
		},
	})
	if err := s.publisher.Publish(ctx, taskEvent); err != nil {
		return err
	}
	if !isTerminalSkinAnalysisStatus(record.Status) {
		return nil
	}
	notificationID := fmt.Sprintf("%s:%s:%s", serviceDomain, record.TaskID, record.Status)
	return s.publisher.Publish(ctx, mojingpush.NewUserEvent(record.UserID, "notifications", mojingpush.RealtimeEvent{
		EventID:    record.MsgID + ":notification",
		EventType:  "notification.created",
		SourceType: "notification",
		SourceID:   notificationID,
		TraceID:    record.TraceID,
		OccurredAt: recordOccurredAt(record),
		Data: map[string]interface{}{
			"resource":         "notification",
			"action":           "created",
			"notification_key": notificationID,
			"source_type":      "backend_task",
			"source_id":        record.TaskID,
			"task_id":          record.TaskID,
			"service_domain":   serviceDomain,
			"status":           record.Status,
			"level":            notificationLevel(record.Status),
			"title":            notificationTitle(serviceDomain, record.Status),
			"sync_path":        "/api/mojing/notifications/sync",
			"trace_id":         record.TraceID,
		},
	}))
}

func recordOccurredAt(record SkinAnalysisStateRecord) string {
	return firstNonEmpty(record.UpdatedAt, record.CompletedAt, record.FailedAt, record.CancelledAt, record.AcceptedAt, record.Timestamp)
}

func notificationLevel(status string) string {
	if status == "failed" {
		return "error"
	}
	if status == "cancelled" {
		return "warning"
	}
	return "info"
}

func notificationTitle(serviceDomain string, status string) string {
	serviceDomain = strings.TrimSpace(serviceDomain)
	if serviceDomain == "" {
		serviceDomain = "task"
	}
	return serviceDomain + " " + status
}

func payloadWithStatusFallback(raw json.RawMessage, status string) ([]byte, error) {
	if len(raw) == 0 {
		raw = []byte(`{}`)
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return raw, nil
	}
	if value, ok := payload["status"]; ok && strings.TrimSpace(fmt.Sprint(value)) != "" {
		return raw, nil
	}
	payload["status"] = status
	return json.Marshal(payload)
}

func normalizeEventPrefix(value string, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		value = fallback
	}
	if !strings.HasSuffix(value, ".") {
		value += "."
	}
	return value
}

func normalizeChannelPrefix(value string, eventPrefix string) string {
	value = strings.TrimSpace(value)
	if value != "" {
		return value
	}
	return strings.TrimSuffix(eventPrefix, ".")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
