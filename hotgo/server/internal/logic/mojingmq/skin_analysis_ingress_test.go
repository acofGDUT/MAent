package mojingmq

import (
	"context"
	"testing"

	"hotgo/internal/logic/mojingpush"
)

func TestSkinAnalysisStateIngressRecordsEnvelopeFieldsAndPreservesExtra(t *testing.T) {
	recorder := NewMemoryStateRecorder()
	ingress := NewSkinAnalysisStateIngress(recorder)

	err := ingress.Handle(context.Background(), []byte(`{
		"schema_version": "1.0",
		"msg_id": "msg-1",
		"idempotency_key": "skin_analysis:task-1:progress:image_analysis",
		"trace_id": "trace-1",
		"timestamp": "2026-06-29T00:00:00Z",
		"producer": "skinprocessor",
		"event_type": "skin_analysis.progress",
		"user_id": "10086",
		"payload": {
			"task_id": "task-1",
				"external_task_id": "skinprocessor-task-1",
				"status": "progress",
				"stage": "image_analysis",
				"message": "image quality checked",
			"sequence": 3,
			"updated_at": "2026-06-29T00:01:00Z",
			"extra": {
				"current_step": "face_region_quality_check",
				"unknown_future_field": {
					"kept": true
				}
			}
		}
	}`))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	records := recorder.Records()
	if len(records) != 1 {
		t.Fatalf("records length = %d, want 1", len(records))
	}

	record := records[0]
	if record.TraceID != "trace-1" {
		t.Fatalf("TraceID = %q, want trace-1", record.TraceID)
	}
	if record.MsgID != "msg-1" {
		t.Fatalf("MsgID = %q, want msg-1", record.MsgID)
	}
	if record.TaskID != "task-1" {
		t.Fatalf("TaskID = %q, want task-1", record.TaskID)
	}
	if record.EventType != "skin_analysis.progress" {
		t.Fatalf("EventType = %q, want skin_analysis.progress", record.EventType)
	}
	if record.Status != "progress" {
		t.Fatalf("Status = %q, want progress", record.Status)
	}
	if record.Extra["unknown_future_field"] == nil {
		t.Fatalf("Extra did not preserve unknown_future_field")
	}
}

func TestSkinAnalysisStateIngressPublishesThroughCentrifugePort(t *testing.T) {
	recorder := NewMemoryStateRecorder()
	publisher := mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 1})
	ingress := NewSkinAnalysisStateIngress(recorder, publisher)

	err := ingress.Handle(context.Background(), []byte(`{
		"schema_version": "1.0",
		"msg_id": "msg-1",
		"idempotency_key": "skin_analysis:task-1:completed",
		"trace_id": "trace-1",
		"timestamp": "2026-06-29T00:03:00Z",
		"producer": "skinprocessor",
		"event_type": "skin_analysis.completed",
		"user_id": "10086",
		"payload": {
			"task_id": "task-1",
			"status": "completed",
			"completed_at": "2026-06-29T00:03:00Z",
			"extra": {
				"result_ref": "skin-report-1"
			}
		}
	}`))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	published := publisher.Published()
	if len(published) < 1 {
		t.Fatalf("published length = %d, want at least task reminder", len(published))
	}
	if published[0].Channel != "user:10086:tasks" {
		t.Fatalf("Channel = %q, want user:10086:tasks", published[0].Channel)
	}
	if published[0].TraceID != "trace-1" {
		t.Fatalf("TraceID = %q, want trace-1", published[0].TraceID)
	}
	if published[0].EventType != "task.changed" {
		t.Fatalf("EventType = %q, want task.changed", published[0].EventType)
	}
	if published[0].Data["event_type"] != "task.changed" ||
		published[0].Data["user_id"] != "10086" ||
		published[0].Data["source_type"] != "task" ||
		published[0].Data["source_id"] != "task-1" {
		t.Fatalf("Data = %#v, want unified task realtime payload", published[0].Data)
	}
	data, _ := published[0].Data["data"].(map[string]interface{})
	if data["task_id"] != "task-1" || data["status"] != "completed" {
		t.Fatalf("Data[data] = %#v, want task_id/status reminder", data)
	}
}

func TestSkinAnalysisStateIngressPublishesNotificationReminderForTerminalTask(t *testing.T) {
	recorder := NewMemoryStateRecorder()
	publisher := mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 1})
	ingress := NewSkinAnalysisStateIngress(recorder, publisher)

	err := ingress.Handle(context.Background(), []byte(`{
		"schema_version": "1.0",
		"msg_id": "msg-notification-1",
		"idempotency_key": "skin_analysis:task-1:failed",
		"trace_id": "trace-notification-1",
		"timestamp": "2026-06-29T00:03:00Z",
		"producer": "skinprocessor",
		"event_type": "skin_analysis.failed",
		"user_id": "10086",
		"payload": {
			"task_id": "task-1",
			"status": "failed",
			"failed_at": "2026-06-29T00:03:00Z",
			"error_code": "IMAGE_INVALID",
			"message": "图片质量不足"
		}
	}`))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	published := publisher.Published()
	if len(published) != 2 {
		t.Fatalf("published length = %d, want task and notification reminders", len(published))
	}
	notification := published[1]
	if notification.Channel != "user:10086:notifications" {
		t.Fatalf("notification channel = %q", notification.Channel)
	}
	if notification.Data["event_type"] != "notification.created" ||
		notification.Data["source_type"] != "notification" ||
		notification.Data["user_id"] != "10086" {
		t.Fatalf("notification Data = %#v, want unified notification payload", notification.Data)
	}
	data, _ := notification.Data["data"].(map[string]interface{})
	if data["sync_path"] != "/api/mojing/notifications/sync" || data["task_id"] != "task-1" || data["status"] != "failed" {
		t.Fatalf("notification Data[data] = %#v", data)
	}
}

func TestSkinAnalysisStateIngressFallsBackToEnvelopeTaskAndMessageIDs(t *testing.T) {
	recorder := NewMemoryStateRecorder()
	ingress := NewSkinAnalysisStateIngress(recorder)

	err := ingress.Handle(context.Background(), []byte(`{
		"schema_version": "1.0",
		"msg_id": "msg-accepted-1",
		"task_id": "smoke-task-envelope-1",
		"message_id": "smoke-message-envelope-1",
		"idempotency_key": "skin_analysis:smoke-task-envelope-1:skin_analysis.accepted",
		"trace_id": "trace-smoke-task-envelope-1",
		"timestamp": "2026-07-03T00:00:00Z",
		"producer": "skinprocessor",
		"event_type": "skin_analysis.accepted",
		"user_id": "290",
		"session_id": "smoke-session-envelope-1",
		"payload": {
			"status": "accepted",
			"stage": "accepted",
			"accepted_at": "2026-07-03T00:00:00Z"
		}
	}`))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	records := recorder.Records()
	if len(records) != 1 {
		t.Fatalf("records length = %d, want 1", len(records))
	}
	if records[0].TaskID != "smoke-task-envelope-1" {
		t.Fatalf("TaskID = %q", records[0].TaskID)
	}
	if records[0].MessageID != "smoke-message-envelope-1" {
		t.Fatalf("MessageID = %q", records[0].MessageID)
	}
}

func TestServiceStatusIngressHandlesSkinVaultCompletedEnvelope(t *testing.T) {
	recorder := NewMemoryStateRecorder()
	publisher := mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 1})
	ingress := NewServiceStatusIngress(
		recorder,
		ServiceStatusIngressSettings{
			EventPrefix:   "skincare_cabinet.",
			ChannelPrefix: "skincare_cabinet",
		},
		publisher,
	)

	err := ingress.Handle(context.Background(), []byte(`{
		"schema_version": "1.0",
		"msg_id": "msg-skinvault-1",
		"task_id": "skinvault-task-1",
		"idempotency_key": "skincare_cabinet:skinvault-task-1:skincare_cabinet.completed",
		"trace_id": "trace-skinvault-1",
		"timestamp": "2026-07-03T00:03:00Z",
		"producer": "skinvault",
		"event_type": "skincare_cabinet.completed",
		"user_id": "290",
		"session_id": "skinvault-session-1",
		"message_id": "skinvault-message-1",
		"payload": {
			"external_task_id": "skinvault-task-1",
			"status": "completed",
			"completed_at": "2026-07-03T00:03:00Z",
			"business_ref_type": "service_content",
			"business_ref_id": "service_content:skinvault-task-1:product_identification_result",
			"content_id": "service_content:skinvault-task-1:product_identification_result",
			"backend_product_id": 464,
			"result_summary": "初辑屏障修护舒缓精华液",
			"extra": {
				"backend_table": "nb_skincare_cabinet_product",
				"product_id": 464
			}
		}
	}`))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	records := recorder.Records()
	if len(records) != 1 {
		t.Fatalf("records length = %d, want 1", len(records))
	}
	if records[0].EventType != "skincare_cabinet.completed" {
		t.Fatalf("EventType = %q", records[0].EventType)
	}
	if records[0].ContentID != "service_content:skinvault-task-1:product_identification_result" {
		t.Fatalf("ContentID = %q", records[0].ContentID)
	}
	published := publisher.Published()
	if len(published) < 1 {
		t.Fatalf("published length = %d, want at least task reminder", len(published))
	}
	if published[0].Channel != "user:290:tasks" {
		t.Fatalf("Channel = %q", published[0].Channel)
	}
	data, _ := published[0].Data["data"].(map[string]interface{})
	if data["service_domain"] != "skincare_cabinet" || data["task_id"] != "skinvault-task-1" || data["status"] != "completed" {
		t.Fatalf("Data[data] = %#v", data)
	}
}
