package mojingpush

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewUserEventBuildsUnifiedRealtimePayload(t *testing.T) {
	message := NewUserEvent("user-1", "devices", RealtimeEvent{
		EventID:    "event-1",
		EventType:  "device.snapshot_changed",
		SourceType: "device",
		SourceID:   "device-1",
		TraceID:    "trace-1",
		OccurredAt: "2026-07-06T00:00:00Z",
		Data: map[string]interface{}{
			"sync_path": "/api/mojing/devices/device-1/snapshot",
		},
	})

	if message.Channel != "user:user-1:devices" {
		t.Fatalf("Channel = %q, want user:user-1:devices", message.Channel)
	}
	if message.EventType != "device.snapshot_changed" || message.TraceID != "trace-1" {
		t.Fatalf("message metadata = %#v", message)
	}
	if message.Data["event_id"] != "event-1" ||
		message.Data["event_type"] != "device.snapshot_changed" ||
		message.Data["user_id"] != "user-1" ||
		message.Data["source_type"] != "device" ||
		message.Data["source_id"] != "device-1" ||
		message.Data["trace_id"] != "trace-1" ||
		message.Data["occurred_at"] != "2026-07-06T00:00:00Z" {
		t.Fatalf("Data = %#v, want unified realtime envelope", message.Data)
	}
	data, ok := message.Data["data"].(map[string]interface{})
	if !ok || data["sync_path"] != "/api/mojing/devices/device-1/snapshot" {
		t.Fatalf("Data[data] = %#v, want summary data", message.Data["data"])
	}
}

func TestHTTPCentrifugePublisherPostsPublishCommand(t *testing.T) {
	var gotAuth string
	var gotBody map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if r.URL.Path != "/api" {
			t.Fatalf("path = %q, want /api", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		_, _ = w.Write([]byte(`{"result":{}}`))
	}))
	defer server.Close()

	publisher := NewHTTPCentrifugePublisher(HTTPCentrifugeConfig{
		APIURL:      server.URL + "/api",
		APIKey:      "secret-key",
		MaxAttempts: 1,
	})
	err := publisher.Publish(context.Background(), NewUserEvent("user-1", "messages", RealtimeEvent{
		EventID:    "event-1",
		EventType:  "messages.changed",
		SourceType: "chat_session",
		SourceID:   "session-1",
		TraceID:    "trace-1",
		Data: map[string]interface{}{
			"sync_path": "/api/mojing/messages/sync",
		},
	}))
	if err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	if gotAuth != "apikey secret-key" {
		t.Fatalf("Authorization = %q, want apikey secret-key", gotAuth)
	}
	if gotBody["method"] != "publish" {
		t.Fatalf("request body = %#v, want publish method", gotBody)
	}
	params, _ := gotBody["params"].(map[string]interface{})
	if params["channel"] != "user:user-1:messages" {
		t.Fatalf("params = %#v, want user channel", params)
	}
}

func TestFakeCentrifugePublisherRetriesThenRecordsSuccessMetrics(t *testing.T) {
	publisher := NewFakeCentrifugePublisher(FakeCentrifugeConfig{MaxAttempts: 3})
	publisher.FailNext(1)

	err := publisher.Publish(context.Background(), PublishMessage{
		Channel:   "skin_analysis:task-1",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		EventType: "skin_analysis.progress",
		Status:    "progress",
		Data: map[string]interface{}{
			"stage": "image_analysis",
		},
	})
	if err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	metrics := publisher.Metrics()
	if metrics.Attempts != 2 {
		t.Fatalf("Attempts = %d, want 2", metrics.Attempts)
	}
	if metrics.Retries != 1 {
		t.Fatalf("Retries = %d, want 1", metrics.Retries)
	}
	if metrics.Successes != 1 {
		t.Fatalf("Successes = %d, want 1", metrics.Successes)
	}

	published := publisher.Published()
	if len(published) != 1 {
		t.Fatalf("published length = %d, want 1", len(published))
	}
	if published[0].TraceID != "trace-1" {
		t.Fatalf("published TraceID = %q, want trace-1", published[0].TraceID)
	}
}

func TestFakeCentrifugePublisherReportsFailureAfterMaxAttempts(t *testing.T) {
	publisher := NewFakeCentrifugePublisher(FakeCentrifugeConfig{MaxAttempts: 2})
	publisher.FailNext(2)

	err := publisher.Publish(context.Background(), PublishMessage{
		Channel:   "skin_analysis:task-1",
		TraceID:   "trace-1",
		TaskID:    "task-1",
		EventType: "skin_analysis.failed",
		Status:    "failed",
	})
	if err == nil {
		t.Fatalf("Publish() error = nil, want failure")
	}

	metrics := publisher.Metrics()
	if metrics.Attempts != 2 {
		t.Fatalf("Attempts = %d, want 2", metrics.Attempts)
	}
	if metrics.Failures != 2 {
		t.Fatalf("Failures = %d, want 2", metrics.Failures)
	}
	if metrics.Successes != 0 {
		t.Fatalf("Successes = %d, want 0", metrics.Successes)
	}
}
