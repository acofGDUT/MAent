package queues

import (
	"context"
	"testing"

	"hotgo/internal/library/queue"
	mqlogic "hotgo/internal/logic/mojingmq"
)

func TestSkinAnalysisStateConsumerRecordsFailedEnvelope(t *testing.T) {
	recorder := mqlogic.NewMemoryStateRecorder()
	consumer := NewSkinAnalysisStateConsumer(recorder)

	err := consumer.Handle(context.Background(), queue.MqMsg{
		Topic: "skin_analysis",
		MsgId: "kafka-msg-1",
		Body: []byte(`{
			"schema_version": "1.0",
			"msg_id": "msg-1",
			"idempotency_key": "skin_analysis:task-1:failed",
			"trace_id": "trace-1",
			"timestamp": "2026-06-29T00:03:00Z",
			"producer": "skinprocessor",
			"event_type": "skin_analysis.failed",
			"user_id": "10086",
			"payload": {
				"task_id": "task-1",
				"status": "failed",
				"error_code": "IMAGE_FETCH_FAILED",
				"message": "image fetch failed",
				"retryable": true,
				"failure_stage": "resource_fetch",
				"failed_at": "2026-06-29T00:03:00Z",
				"extra": {
					"log_ref": "trace/trace-1"
				}
			}
		}`),
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	records := recorder.Records()
	if len(records) != 1 {
		t.Fatalf("records length = %d, want 1", len(records))
	}
	if records[0].ErrorCode != "IMAGE_FETCH_FAILED" {
		t.Fatalf("ErrorCode = %q, want IMAGE_FETCH_FAILED", records[0].ErrorCode)
	}
}
