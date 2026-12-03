package behavior

import (
	"context"
	"encoding/json"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/google/uuid"
	mojingauth "hotgo/internal/logic/mojing/auth"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"
)

const (
	maxBatchSize                 = 100
	maxIdentifierBytes           = 128
	maxValueTextBytes            = 256
	maxAppVersionBytes           = 64
	maxEventPayloadBytes         = 4 * 1024
	maxRejectedIDExtractionBytes = 8 * 1024
)

var (
	clientIDPattern  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)
	pageIDPattern    = regexp.MustCompile(`^(app|page\.[a-z0-9_]+(?:\.[a-z0-9_]+)*)$`)
	triggerIDPattern = regexp.MustCompile(
		`^[a-z][a-z0-9_]*(?:\.[a-z0-9_]+)+$`,
	)
)

type authenticateFunc func(ctx context.Context, authorization string) (*mojingin.AppUserContext, error)

type eventStore interface {
	InsertBatch(ctx context.Context, userID string, traceID string, events []mojingin.AppBehaviorEvent) (accepted int, err error)
}

type postgresEventStore struct{}

type sMojingBehavior struct {
	authenticate authenticateFunc
	store        eventStore
	now          func() time.Time
}

func init() {
	service.RegisterMojingBehavior(New())
}

func New() service.IMojingBehavior {
	return newWithDependencies(mojingauth.AuthenticateBearer, &postgresEventStore{}, time.Now)
}

func newWithDependencies(authenticate authenticateFunc, store eventStore, now func() time.Time) *sMojingBehavior {
	return &sMojingBehavior{authenticate: authenticate, store: store, now: now}
}

func (s *sMojingBehavior) Batch(ctx context.Context, in *mojingin.AppBehaviorBatchInp) (*mojingin.AppBehaviorBatchModel, error) {
	if in == nil || len(in.Events) == 0 {
		return nil, gerror.New("BEHAVIOR_EVENT_BATCH_EMPTY")
	}
	if len(in.Events) > maxBatchSize {
		return nil, gerror.New("BEHAVIOR_EVENT_BATCH_TOO_LARGE")
	}
	auth, err := s.authenticate(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	traceID := strings.TrimSpace(in.TraceID)
	if !validOptionalPostgresText(traceID, maxIdentifierBytes) {
		return nil, gerror.New("BEHAVIOR_TRACE_ID_INVALID")
	}

	valid := make([]mojingin.AppBehaviorEvent, 0, len(in.Events))
	rejected := make([]*mojingin.AppBehaviorRejectedModel, 0)
	for _, rawEvent := range in.Events {
		if len(rawEvent) > maxEventPayloadBytes {
			rejected = append(rejected, &mojingin.AppBehaviorRejectedModel{
				EventID: safeEventIDFromRaw(rawEvent),
				Reason:  "event_payload_too_large",
			})
			continue
		}
		event, decodeErr := decodeEvent(rawEvent)
		if decodeErr != nil {
			rejected = append(rejected, &mojingin.AppBehaviorRejectedModel{
				EventID: eventIDFromRaw(rawEvent),
				Reason:  "event_payload_invalid",
			})
			continue
		}
		event = normalizeEvent(event)
		if reason := validateEvent(event, s.now()); reason != "" {
			rejected = append(rejected, &mojingin.AppBehaviorRejectedModel{
				EventID: event.EventID,
				Reason:  reason,
			})
			continue
		}
		valid = append(valid, event)
	}

	accepted := 0
	if len(valid) > 0 {
		accepted, err = s.store.InsertBatch(ctx, auth.UserID, traceID, valid)
		if err != nil {
			return nil, gerror.Wrap(err, "BEHAVIOR_EVENT_STORE_FAILED")
		}
		if accepted < 0 || accepted > len(valid) {
			return nil, gerror.New("BEHAVIOR_EVENT_STORE_RESULT_INVALID")
		}
	}
	return &mojingin.AppBehaviorBatchModel{
		AcceptedCount:  accepted,
		DuplicateCount: len(valid) - accepted,
		Rejected:       rejected,
	}, nil
}

func (s *postgresEventStore) InsertBatch(ctx context.Context, userID string, traceID string, events []mojingin.AppBehaviorEvent) (int, error) {
	accepted := 0
	err := mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, event := range events {
			valueJSON, err := marshalValue(event.Value)
			if err != nil {
				return err
			}
			// Keep PostgreSQL's native $n placeholders intact. GoFrame's Exec
			// normalizes placeholders for pgsql and corrupts the $14 following
			// $13::jsonb in this statement.
			result, err := tx.GetSqlTX().ExecContext(ctx, `
				insert into dashboard.app_behavior_events (
				  id, schema_version, event_id, user_id, mini_session_id, page_view_id,
				  page_id, event_type, trigger_id, source_page_id, occurred_at,
				  device_id, value, app_version, trace_id
				) values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13::jsonb,$14,$15)
				on conflict (event_id) do nothing
			`, uuid.NewString(), event.SchemaVersion, event.EventID, userID, event.MiniSessionID,
				shared.NullText(event.PageViewID), event.PageID, event.EventType, event.TriggerID,
				shared.NullText(event.SourcePageID), event.OccurredAt, shared.NullText(event.DeviceID),
				valueJSON, event.AppVersion, shared.NullText(traceID))
			if err != nil {
				return err
			}
			rows, err := result.RowsAffected()
			if err != nil {
				return err
			}
			accepted += int(rows)
		}
		return nil
	})
	return accepted, err
}

func normalizeEvent(event mojingin.AppBehaviorEvent) mojingin.AppBehaviorEvent {
	event.EventID = strings.TrimSpace(event.EventID)
	event.MiniSessionID = strings.TrimSpace(event.MiniSessionID)
	event.PageViewID = strings.TrimSpace(event.PageViewID)
	event.PageID = strings.TrimSpace(event.PageID)
	event.EventType = strings.TrimSpace(event.EventType)
	event.TriggerID = strings.TrimSpace(event.TriggerID)
	event.SourcePageID = strings.TrimSpace(event.SourcePageID)
	event.DeviceID = strings.TrimSpace(event.DeviceID)
	event.AppVersion = strings.TrimSpace(event.AppVersion)
	return event
}

func decodeEvent(raw json.RawMessage) (mojingin.AppBehaviorEvent, error) {
	var event mojingin.AppBehaviorEvent
	err := json.Unmarshal(raw, &event)
	return event, err
}

func eventIDFromRaw(raw json.RawMessage) string {
	var envelope struct {
		EventID interface{} `json:"event_id"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return ""
	}
	eventID, ok := envelope.EventID.(string)
	if !ok {
		return ""
	}
	eventID = strings.TrimSpace(eventID)
	if !validPostgresText(eventID, maxIdentifierBytes) {
		return ""
	}
	return eventID
}

func safeEventIDFromRaw(raw json.RawMessage) string {
	if len(raw) > maxRejectedIDExtractionBytes {
		return ""
	}
	return eventIDFromRaw(raw)
}

func validateEvent(event mojingin.AppBehaviorEvent, now time.Time) string {
	if event.SchemaVersion != 1 {
		return "schema_version_invalid"
	}
	if !validClientID(event.EventID) {
		return "event_id_invalid"
	}
	if !validClientID(event.MiniSessionID) {
		return "mini_session_id_invalid"
	}
	if !validPageID(event.PageID) {
		return "page_id_invalid"
	}
	if event.EventType != "enter" && event.EventType != "leave" && event.EventType != "action" {
		return "event_type_invalid"
	}
	if !triggerIDPattern.MatchString(event.TriggerID) || len(event.TriggerID) > maxIdentifierBytes {
		return "trigger_id_invalid"
	}
	if event.PageID == "app" {
		if event.PageViewID != "" && !validClientID(event.PageViewID) {
			return "page_view_id_invalid"
		}
	} else if !validClientID(event.PageViewID) {
		return "page_view_id_required"
	}
	if event.SourcePageID != "" && !validPageID(event.SourcePageID) {
		return "source_page_id_invalid"
	}
	if event.OccurredAt < time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli() || event.OccurredAt > now.Add(24*time.Hour).UnixMilli() {
		return "occurred_at_invalid"
	}
	if event.DeviceID != "" && !validPostgresText(event.DeviceID, maxIdentifierBytes) {
		return "device_id_invalid"
	}
	if !validPostgresText(event.AppVersion, maxAppVersionBytes) {
		return "app_version_invalid"
	}
	if !validBehaviorValue(event.Value) {
		return "value_invalid"
	}
	if reason := validateKnownAction(event); reason != "" {
		return reason
	}
	return ""
}

func validateKnownAction(event mojingin.AppBehaviorEvent) string {
	switch event.TriggerID {
	case "device_detail.light_brightness_change", "device_detail.volume_change":
		if event.DeviceID == "" {
			return "device_id_required"
		}
		value, ok := numberValue(event.Value)
		if !ok || value < 0 || value > 100 {
			return "value_out_of_range"
		}
	case "device_detail.light_temperature_change":
		if event.DeviceID == "" {
			return "device_id_required"
		}
		value, ok := numberValue(event.Value)
		if !ok || value < 2700 || value > 6500 {
			return "value_out_of_range"
		}
	case "profile.notification_change":
		if _, ok := event.Value.(bool); !ok {
			return "value_type_invalid"
		}
	}
	return ""
}

func validClientID(value string) bool {
	return len(value) <= maxIdentifierBytes && clientIDPattern.MatchString(value)
}

func validPageID(value string) bool {
	return len(value) <= maxIdentifierBytes && pageIDPattern.MatchString(value)
}

func validPostgresText(value string, maxBytes int) bool {
	return value != "" && len(value) <= maxBytes && !strings.ContainsRune(value, '\x00')
}

func validOptionalPostgresText(value string, maxBytes int) bool {
	return value == "" || validPostgresText(value, maxBytes)
}

func validBehaviorValue(value interface{}) bool {
	switch typed := value.(type) {
	case nil, bool:
		return true
	case string:
		return len(typed) <= maxValueTextBytes && !strings.ContainsRune(typed, '\x00')
	case json.Number:
		parsed, err := typed.Float64()
		return err == nil && !math.IsNaN(parsed) && !math.IsInf(parsed, 0)
	case float64:
		return !math.IsNaN(typed) && !math.IsInf(typed, 0)
	case float32:
		return !math.IsNaN(float64(typed)) && !math.IsInf(float64(typed), 0)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	default:
		return false
	}
}

func numberValue(value interface{}) (float64, bool) {
	switch typed := value.(type) {
	case json.Number:
		parsed, err := typed.Float64()
		return parsed, err == nil
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int8:
		return float64(typed), true
	case int16:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case uint:
		return float64(typed), true
	case uint8:
		return float64(typed), true
	case uint16:
		return float64(typed), true
	case uint32:
		return float64(typed), true
	case uint64:
		return float64(typed), true
	default:
		return 0, false
	}
}

func marshalValue(value interface{}) (interface{}, error) {
	if value == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return string(encoded), nil
}
