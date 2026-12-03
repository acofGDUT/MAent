package behavior

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"hotgo/internal/model/input/mojingin"
)

type memoryEventStore struct {
	seen      map[string]bool
	userID    string
	traceID   string
	stored    []mojingin.AppBehaviorEvent
	insertErr error
}

func (s *memoryEventStore) InsertBatch(_ context.Context, userID string, traceID string, events []mojingin.AppBehaviorEvent) (int, error) {
	if s.insertErr != nil {
		return 0, s.insertErr
	}
	if s.seen == nil {
		s.seen = map[string]bool{}
	}
	s.userID = userID
	s.traceID = traceID
	accepted := 0
	for _, event := range events {
		if s.seen[event.EventID] {
			continue
		}
		s.seen[event.EventID] = true
		s.stored = append(s.stored, event)
		accepted++
	}
	return accepted, nil
}

func TestBatchAttributesEventsToBearerUserAndCountsDuplicates(t *testing.T) {
	store := &memoryEventStore{}
	module := testModule(store)
	first := validEvent("evt_1")
	second := validEvent("evt_1")

	result, err := module.Batch(context.Background(), &mojingin.AppBehaviorBatchInp{
		Authorization: "Bearer test",
		TraceID:       " trace-1 ",
		Events:        rawEvents(first, second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.AcceptedCount != 1 || result.DuplicateCount != 1 || len(result.Rejected) != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if store.userID != "user-1" || store.traceID != "trace-1" {
		t.Fatalf("unexpected ownership: user=%q trace=%q", store.userID, store.traceID)
	}
}

func TestBatchRejectsInvalidEventsWithoutDiscardingValidEvents(t *testing.T) {
	store := &memoryEventStore{}
	module := testModule(store)
	invalidPageView := validEvent("evt_bad_page_view")
	invalidPageView.PageViewID = ""
	invalidValue := validEvent("evt_bad_value")
	invalidValue.Value = map[string]string{"message": "must not be collected"}

	result, err := module.Batch(context.Background(), &mojingin.AppBehaviorBatchInp{
		Authorization: "Bearer test",
		Events: rawEvents(
			validEvent("evt_ok"),
			invalidPageView,
			invalidValue,
		),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.AcceptedCount != 1 || result.DuplicateCount != 0 || len(result.Rejected) != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(store.stored) != 1 || store.stored[0].EventID != "evt_ok" {
		t.Fatalf("unexpected stored events: %+v", store.stored)
	}
}

func TestBatchValidatesKnownDeviceAndNotificationActions(t *testing.T) {
	store := &memoryEventStore{}
	module := testModule(store)
	brightness := validEvent("evt_brightness")
	brightness.TriggerID = "device_detail.light_brightness_change"
	brightness.Value = 101
	notification := validEvent("evt_notification")
	notification.TriggerID = "profile.notification_change"
	notification.Value = "true"

	result, err := module.Batch(context.Background(), &mojingin.AppBehaviorBatchInp{
		Authorization: "Bearer test",
		Events:        rawEvents(brightness, notification),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.AcceptedCount != 0 || len(result.Rejected) != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Rejected[0].Reason != "device_id_required" || result.Rejected[1].Reason != "value_type_invalid" {
		t.Fatalf("unexpected rejected reasons: %+v", result.Rejected)
	}
}

func TestBatchRejectsMissingAuthenticationAndOversizedBatches(t *testing.T) {
	store := &memoryEventStore{}
	authErr := errors.New("AUTH_TOKEN_INVALID")
	module := newWithDependencies(
		func(context.Context, string) (*mojingin.AppUserContext, error) { return nil, authErr },
		store,
		func() time.Time { return time.UnixMilli(1_800_000_000_000) },
	)
	_, err := module.Batch(context.Background(), &mojingin.AppBehaviorBatchInp{
		Events: rawEvents(validEvent("evt_1")),
	})
	if !errors.Is(err, authErr) {
		t.Fatalf("expected auth error, got %v", err)
	}

	tooMany := make([]json.RawMessage, maxBatchSize+1)
	_, err = module.Batch(context.Background(), &mojingin.AppBehaviorBatchInp{Events: tooMany})
	if err == nil || err.Error() != "BEHAVIOR_EVENT_BATCH_TOO_LARGE" {
		t.Fatalf("expected batch size error, got %v", err)
	}
}

func TestBatchRejectsMalformedEventWithoutDiscardingValidEvents(t *testing.T) {
	store := &memoryEventStore{}
	module := testModule(store)
	malformed := json.RawMessage(`{"schema_version":1,"event_id":"evt_bad_type","mini_session_id":"ms_1","page_view_id":"pv_1","page_id":"page.chat_home","event_type":"enter","trigger_id":"navigation.page_show","occurred_at":"bad","app_version":"develop"}`)

	result, err := module.Batch(context.Background(), &mojingin.AppBehaviorBatchInp{
		Authorization: "Bearer test",
		Events:        append(rawEvents(validEvent("evt_ok")), malformed),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.AcceptedCount != 1 || len(result.Rejected) != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Rejected[0].EventID != "evt_bad_type" || result.Rejected[0].Reason != "event_payload_invalid" {
		t.Fatalf("unexpected rejection: %+v", result.Rejected[0])
	}
}

func TestBatchRejectsOversizedRawEventWithoutDiscardingValidEvents(t *testing.T) {
	store := &memoryEventStore{}
	module := testModule(store)
	oversized := json.RawMessage(`{"event_id":"evt_too_large","padding":"` + strings.Repeat("x", 4096) + `"}`)

	result, err := module.Batch(context.Background(), &mojingin.AppBehaviorBatchInp{
		Authorization: "Bearer test",
		Events:        append(rawEvents(validEvent("evt_ok")), oversized),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.AcceptedCount != 1 || len(result.Rejected) != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Rejected[0].EventID != "evt_too_large" || result.Rejected[0].Reason != "event_payload_too_large" {
		t.Fatalf("unexpected rejection: %+v", result.Rejected[0])
	}
}

func TestBatchRejectsOversizedAndPostgresUnsafeText(t *testing.T) {
	store := &memoryEventStore{}
	module := testModule(store)
	oversizedPage := validEvent("evt_page")
	oversizedPage.PageID = "page." + strings.Repeat("a", maxIdentifierBytes)
	nulValue := validEvent("evt_value")
	nulValue.Value = "bad\x00value"
	nulDevice := validEvent("evt_device")
	nulDevice.DeviceID = "device\x00id"
	nulVersion := validEvent("evt_version")
	nulVersion.AppVersion = "develop\x00"
	invalidAppPageView := validEvent("evt_app_page_view")
	invalidAppPageView.PageID = "app"
	invalidAppPageView.PageViewID = "bad\x00page-view"

	result, err := module.Batch(context.Background(), &mojingin.AppBehaviorBatchInp{
		Authorization: "Bearer test",
		Events: rawEvents(
			validEvent("evt_ok"),
			oversizedPage,
			nulValue,
			nulDevice,
			nulVersion,
			invalidAppPageView,
		),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.AcceptedCount != 1 || len(result.Rejected) != 5 {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, rejected := range result.Rejected {
		if rejected.Reason == "" {
			t.Fatalf("missing rejection reason: %+v", rejected)
		}
	}
}

func TestBatchRejectsInvalidTraceID(t *testing.T) {
	module := testModule(&memoryEventStore{})
	_, err := module.Batch(context.Background(), &mojingin.AppBehaviorBatchInp{
		Authorization: "Bearer test",
		TraceID:       strings.Repeat("t", maxIdentifierBytes+1),
		Events:        rawEvents(validEvent("evt_1")),
	})
	if err == nil || err.Error() != "BEHAVIOR_TRACE_ID_INVALID" {
		t.Fatalf("expected trace id error, got %v", err)
	}
}

func testModule(store eventStore) *sMojingBehavior {
	return newWithDependencies(
		func(context.Context, string) (*mojingin.AppUserContext, error) {
			return &mojingin.AppUserContext{UserID: "user-1"}, nil
		},
		store,
		func() time.Time { return time.UnixMilli(1_800_000_000_000) },
	)
}

func validEvent(eventID string) mojingin.AppBehaviorEvent {
	return mojingin.AppBehaviorEvent{
		SchemaVersion: 1,
		EventID:       eventID,
		MiniSessionID: "ms_1",
		PageViewID:    "pv_1",
		PageID:        "page.chat_home",
		EventType:     "enter",
		TriggerID:     "navigation.page_show",
		OccurredAt:    1_780_000_000_000,
		AppVersion:    "develop",
	}
}

func rawEvents(events ...mojingin.AppBehaviorEvent) []json.RawMessage {
	raw := make([]json.RawMessage, 0, len(events))
	for _, event := range events {
		encoded, err := json.Marshal(event)
		if err != nil {
			panic(err)
		}
		raw = append(raw, encoded)
	}
	return raw
}
