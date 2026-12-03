package mojingmq

import (
	"context"
	"testing"

	"github.com/IBM/sarama"

	"hotgo/internal/logic/mojingpush"
)

type fakeKafkaConsumerGroup struct {
	closed bool
	errors chan error
}

func (f *fakeKafkaConsumerGroup) Consume(context.Context, []string, sarama.ConsumerGroupHandler) error {
	return nil
}

func (f *fakeKafkaConsumerGroup) Errors() <-chan error {
	if f.errors == nil {
		f.errors = make(chan error)
	}
	return f.errors
}

func (f *fakeKafkaConsumerGroup) Close() error {
	f.closed = true
	if f.errors != nil {
		close(f.errors)
	}
	return nil
}

func TestKafkaStatusWorkerHandlesAllowedStatusEnvelope(t *testing.T) {
	recorder := NewMemoryStateRecorder()
	publisher := mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 1})
	worker := NewKafkaStatusWorker(
		nil,
		recorder,
		"skin_analysis",
		[]string{"skin_analysis.accepted", "skin_analysis.progress", "skin_analysis.completed", "skin_analysis.failed", "skin_analysis.cancelled"},
		publisher,
	)

	if err := worker.handleKafkaMessage(context.Background(), &sarama.ConsumerMessage{
		Topic:     "skin_analysis",
		Partition: 1,
		Offset:    88,
		Headers: []*sarama.RecordHeader{
			{Key: []byte("event_type"), Value: []byte("skin_analysis.completed")},
			{Key: []byte("task_id"), Value: []byte("task-1")},
		},
		Value: []byte(`{
			"schema_version": "1.0",
			"msg_id": "status-msg-1",
			"task_id": "task-1",
			"idempotency_key": "skin_analysis:task-1:completed",
			"trace_id": "trace-1",
			"timestamp": "2026-06-29T00:03:00Z",
			"producer": "skinprocessor",
			"event_type": "skin_analysis.completed",
			"user_id": "339",
			"session_id": "main:session-1",
			"payload": {
				"task_id": "task-1",
				"status": "completed",
				"completed_at": "2026-06-29T00:03:00Z",
				"extra": {"source": "sdk-worker"}
			}
		}`),
	}); err != nil {
		t.Fatalf("handleKafkaMessage() error = %v", err)
	}
	records := recorder.Records()
	if len(records) != 1 {
		t.Fatalf("records length = %d, want 1", len(records))
	}
	if records[0].Status != "completed" || records[0].TaskID != "task-1" {
		t.Fatalf("record = %+v", records[0])
	}
	published := publisher.Published()
	if len(published) < 1 {
		t.Fatalf("published length = %d, want at least task reminder", len(published))
	}
	if published[0].Channel != "user:339:tasks" {
		t.Fatalf("published channel = %q", published[0].Channel)
	}
	if published[0].Data["source_type"] != "task" || published[0].Data["source_id"] != "task-1" {
		t.Fatalf("published data = %#v, want unified task source", published[0].Data)
	}
	data, _ := published[0].Data["data"].(map[string]interface{})
	if data["task_id"] != "task-1" || data["status"] != "completed" {
		t.Fatalf("published data[data] = %#v, want task_id/status reminder", data)
	}
}

func TestKafkaStatusWorkerHandlesRequestedEvent(t *testing.T) {
	recorder := NewMemoryStateRecorder()
	worker := NewKafkaStatusWorker(
		nil,
		recorder,
		"skin_analysis",
		[]string{"requested", "accepted", "progress", "completed", "failed", "cancelled"},
	)

	if err := worker.handleKafkaMessage(context.Background(), &sarama.ConsumerMessage{
		Topic: "skin_analysis",
		Headers: []*sarama.RecordHeader{
			{Key: []byte("event_type"), Value: []byte("skin_analysis.requested")},
			{Key: []byte("task_id"), Value: []byte("task-1")},
		},
		Value: []byte(`{
			"schema_version": "1.0",
			"msg_id": "requested-msg-1",
			"task_id": "task-1",
			"idempotency_key": "skin_analysis:task-1:requested",
			"trace_id": "trace-1",
			"timestamp": "2026-06-29T00:00:00Z",
			"producer": "mojing_agent",
			"event_type": "skin_analysis.requested",
			"user_id": "339",
			"payload": {
				"task_id": "task-1",
				"requested_by": "mojing_agent",
				"requested_at": "2026-06-29T00:00:00Z"
			}
		}`),
	}); err != nil {
		t.Fatalf("handleKafkaMessage() error = %v", err)
	}
	records := recorder.Records()
	if got := len(records); got != 1 {
		t.Fatalf("records length = %d, want 1", got)
	}
	if records[0].Status != "requested" || records[0].TaskID != "task-1" {
		t.Fatalf("record = %+v, want requested task-1", records[0])
	}
}

func TestKafkaStatusWorkerHandlesSkinVaultStatusEnvelope(t *testing.T) {
	recorder := NewMemoryStateRecorder()
	worker := NewKafkaStatusWorkerForService(
		nil,
		recorder,
		"skincare_cabinet",
		[]string{"accepted", "progress", "completed", "failed", "cancelled"},
		ServiceStatusIngressSettings{
			EventPrefix:   "skincare_cabinet.",
			ChannelPrefix: "skincare_cabinet",
		},
		"skincare_cabinet",
	)

	if err := worker.handleKafkaMessage(context.Background(), &sarama.ConsumerMessage{
		Topic:     "skincare_cabinet",
		Partition: 0,
		Offset:    42,
		Headers: []*sarama.RecordHeader{
			{Key: []byte("event_type"), Value: []byte("skincare_cabinet.completed")},
			{Key: []byte("task_id"), Value: []byte("skinvault-task-1")},
		},
		Value: []byte(`{
			"schema_version": "1.0",
			"msg_id": "msg-skinvault-1",
			"task_id": "skinvault-task-1",
			"idempotency_key": "skincare_cabinet:skinvault-task-1:skincare_cabinet.completed",
			"trace_id": "trace-skinvault-1",
			"timestamp": "2026-07-03T00:03:00Z",
			"producer": "skinvault",
			"event_type": "skincare_cabinet.completed",
			"user_id": "290",
			"payload": {
				"status": "completed",
				"completed_at": "2026-07-03T00:03:00Z",
				"content_id": "service_content:skinvault-task-1:product_identification_result",
				"result_summary": "护肤柜产品导入完成"
			}
		}`),
	}); err != nil {
		t.Fatalf("handleKafkaMessage() error = %v", err)
	}

	records := recorder.Records()
	if len(records) != 1 {
		t.Fatalf("records length = %d, want 1", len(records))
	}
	if records[0].EventType != "skincare_cabinet.completed" {
		t.Fatalf("EventType = %q", records[0].EventType)
	}
}

func TestKafkaStatusWorkerHandlesDeepResearchStatusEnvelope(t *testing.T) {
	recorder := NewMemoryStateRecorder()
	publisher := mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 1})
	worker := NewKafkaStatusWorkerForService(
		nil,
		recorder,
		"deep_research",
		[]string{"accepted", "progress", "completed", "failed", "cancelled"},
		ServiceStatusIngressSettings{
			EventPrefix:   "deep_research.",
			ChannelPrefix: "deep_research",
		},
		"deep_research",
		publisher,
	)

	if err := worker.handleKafkaMessage(context.Background(), &sarama.ConsumerMessage{
		Topic:     "deep_research",
		Partition: 0,
		Offset:    43,
		Headers: []*sarama.RecordHeader{
			{Key: []byte("event_type"), Value: []byte("deep_research.completed")},
			{Key: []byte("task_id"), Value: []byte("deepresearch-task-1")},
		},
		Value: []byte(`{
			"schema_version": "1.0",
			"msg_id": "msg-deepresearch-1",
			"task_id": "deepresearch-task-1",
			"idempotency_key": "deep_research:deepresearch-task-1:deep_research.completed",
			"trace_id": "trace-deepresearch-1",
			"timestamp": "2026-07-03T00:04:00Z",
			"producer": "deepresearch",
			"event_type": "deep_research.completed",
			"user_id": "290",
			"payload": {
				"task_id": "deepresearch-task-1",
				"status": "completed",
				"completed_at": "2026-07-03T00:04:00Z",
				"content_id": "service_content:deepresearch-task-1:deep_report_result",
				"business_ref_id": "service_content:deepresearch-task-1:deep_report_result",
				"result_summary": "深度报告生成完成"
			}
		}`),
	}); err != nil {
		t.Fatalf("handleKafkaMessage() error = %v", err)
	}

	records := recorder.Records()
	if len(records) != 1 {
		t.Fatalf("records length = %d, want 1", len(records))
	}
	if records[0].EventType != "deep_research.completed" {
		t.Fatalf("EventType = %q", records[0].EventType)
	}
	if records[0].ContentID != "service_content:deepresearch-task-1:deep_report_result" {
		t.Fatalf("ContentID = %q", records[0].ContentID)
	}
	published := publisher.Published()
	if len(published) < 1 {
		t.Fatalf("published length = %d, want task.changed reminder", len(published))
	}
	if published[0].Channel != "user:290:tasks" || published[0].EventType != "task.changed" {
		t.Fatalf("published = %#v, want user task.changed reminder", published[0])
	}
	data, _ := published[0].Data["data"].(map[string]interface{})
	if data["task_id"] != "deepresearch-task-1" || data["status"] != "completed" {
		t.Fatalf("published data[data] = %#v, want task_id/status", data)
	}
}

func TestKafkaStatusWorkerShutdownClosesConsumer(t *testing.T) {
	client := &fakeKafkaConsumerGroup{}
	worker := NewKafkaStatusWorker(client, NewMemoryStateRecorder(), "skin_analysis", nil)
	if err := worker.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if !client.closed {
		t.Fatalf("consumer was not closed")
	}
}

func TestNewKafkaSaramaConfigSupportsSASLSSLSCRAMSHA256(t *testing.T) {
	sslVerify := false
	config, err := newKafkaSaramaConfig(KafkaStatusWorkerSettings{
		Version:          "2.0.0",
		UserName:         "tiancai",
		Password:         "secret",
		SecurityProtocol: "SASL_SSL",
		SASLMechanism:    "SCRAM-SHA-256",
		SSLVerify:        &sslVerify,
	})
	if err != nil {
		t.Fatalf("newKafkaSaramaConfig() error = %v", err)
	}
	if !config.Net.TLS.Enable {
		t.Fatalf("TLS was not enabled")
	}
	if config.Net.TLS.Config == nil || !config.Net.TLS.Config.InsecureSkipVerify {
		t.Fatalf("TLS config did not preserve sslVerify=false")
	}
	if !config.Net.SASL.Enable {
		t.Fatalf("SASL was not enabled")
	}
	if config.Net.SASL.Mechanism != sarama.SASLTypeSCRAMSHA256 {
		t.Fatalf("SASL mechanism = %q, want %q", config.Net.SASL.Mechanism, sarama.SASLTypeSCRAMSHA256)
	}
	if config.Net.SASL.SCRAMClientGeneratorFunc == nil {
		t.Fatalf("SCRAMClientGeneratorFunc is nil")
	}
}

func TestNewKafkaSaramaConfigRejectsUnsupportedSASLMechanism(t *testing.T) {
	_, err := newKafkaSaramaConfig(KafkaStatusWorkerSettings{
		Version:          "2.0.0",
		UserName:         "tiancai",
		SecurityProtocol: "SASL_SSL",
		SASLMechanism:    "SHA-1",
	})
	if err == nil {
		t.Fatalf("newKafkaSaramaConfig() error = nil, want unsupported mechanism error")
	}
}
