package mojingmq

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/IBM/sarama"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/logic/mojingpush"
)

const (
	hardwareDialogueChangedEvent = "hardware_dialogue.changed"
	hardwareDialogueChunkEvent   = "hardware_dialogue.chunk"
)

type hardwareDialogueEnvelope struct {
	MsgID       string `json:"msg_id"`
	TraceID     string `json:"trace_id"`
	Timestamp   string `json:"timestamp"`
	EventType   string `json:"event_type"`
	UserID      string `json:"user_id"`
	SessionID   string `json:"session_id"`
	MessageID   string `json:"message_id"`
	OwnerUserID string `json:"owner_user_id"`
	BindingID   string `json:"binding_id"`
	Payload     struct {
		UserID      string `json:"user_id"`
		SessionID   string `json:"session_id"`
		DeviceID    string `json:"device_id"`
		MessageID   string `json:"message_id"`
		UpdatedAt   string `json:"updated_at"`
		Text        string `json:"text"`
		UserText    string `json:"user_text"`
		Final       bool   `json:"final"`
		Persisted   *bool  `json:"persisted"`
		IngressID   string `json:"ingress_id"`
		Seq         int64  `json:"seq"`
		OwnerUserID string `json:"owner_user_id"`
		BindingID   string `json:"binding_id"`
	} `json:"payload"`
}

type HardwareDialogueOwnerResolver interface {
	ResolveCurrentOwner(ctx context.Context, deviceID, sessionID string) (resolvedDeviceID, ownerUserID, bindingID string, owned bool, err error)
}

type postgresHardwareDialogueOwnerResolver struct {
	db gdb.DB
}

func (v postgresHardwareDialogueOwnerResolver) ResolveCurrentOwner(
	ctx context.Context,
	deviceID, sessionID string,
) (string, string, string, bool, error) {
	deviceID = strings.TrimSpace(deviceID)
	sessionID = strings.TrimSpace(sessionID)
	if deviceID == "" && strings.HasPrefix(sessionID, "main:") {
		deviceID = strings.TrimSpace(strings.TrimPrefix(sessionID, "main:"))
	}
	if deviceID == "" || sessionID != "main:"+deviceID {
		return "", "", "", false, nil
	}
	record, err := v.db.GetOne(ctx, `
		select b.device_id::text as device_id, b.user_id::text as user_id, b.id::text as binding_id
		from backend.user_device_bindings b
		where b.device_id::text = $1
		  and b.status = 'active'
		  and b.deleted = false
		  and exists (
		    select 1
		    from agent.agent_sessions s
		    where s.session_id = $2
		      and s.deleted = false
		  )
		order by b.bound_at desc
		limit 1
	`, deviceID, sessionID)
	if err != nil {
		return "", "", "", false, err
	}
	if record.IsEmpty() {
		return "", "", "", false, nil
	}
	return record["device_id"].String(), record["user_id"].String(), record["binding_id"].String(), true, nil
}

type KafkaHardwareDialogueWorker struct {
	mu        sync.Mutex
	consumer  KafkaConsumerGroup
	resolver  HardwareDialogueOwnerResolver
	publisher mojingpush.Publisher
	topic     string
	cancel    context.CancelFunc
}

func NewKafkaHardwareDialogueWorker(
	consumer KafkaConsumerGroup,
	resolver HardwareDialogueOwnerResolver,
	topic string,
	publisher mojingpush.Publisher,
) *KafkaHardwareDialogueWorker {
	return &KafkaHardwareDialogueWorker{
		consumer:  consumer,
		resolver:  resolver,
		publisher: publisher,
		topic:     strings.TrimSpace(topic),
	}
}

func NewKafkaHardwareDialogueWorkerFromSettings(
	settings KafkaStatusWorkerSettings,
	db gdb.DB,
	publisher mojingpush.Publisher,
) (*KafkaHardwareDialogueWorker, error) {
	if len(settings.Brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers are required")
	}
	if strings.TrimSpace(settings.ConsumerGroup) == "" {
		return nil, fmt.Errorf("hardware_dialogue consumer group is required")
	}
	if strings.TrimSpace(settings.Topic) == "" {
		return nil, fmt.Errorf("hardware_dialogue topic is required")
	}
	config, err := newKafkaSaramaConfig(settings)
	if err != nil {
		return nil, err
	}
	consumer, err := sarama.NewConsumerGroup(settings.Brokers, settings.ConsumerGroup, config)
	if err != nil {
		return nil, err
	}
	return NewKafkaHardwareDialogueWorker(
		consumer,
		postgresHardwareDialogueOwnerResolver{db: db},
		settings.Topic,
		publisher,
	), nil
}

func (w *KafkaHardwareDialogueWorker) Start(ctx context.Context) error {
	if w.consumer == nil {
		return fmt.Errorf("kafka consumer is required")
	}
	if w.resolver == nil {
		return fmt.Errorf("hardware dialogue owner resolver is required")
	}
	if strings.TrimSpace(w.topic) == "" {
		return fmt.Errorf("hardware_dialogue topic is required")
	}
	workerCtx, cancel := context.WithCancel(ctx)
	w.mu.Lock()
	w.cancel = cancel
	w.mu.Unlock()
	handler := &kafkaHardwareDialogueHandler{worker: w}
	go func() {
		for {
			if err := w.consumer.Consume(workerCtx, []string{w.topic}, handler); err != nil {
				if workerCtx.Err() != nil {
					return
				}
				g.Log().Errorf(workerCtx, "Mojing hardware_dialogue Kafka consumer error: %+v", err)
			}
			if workerCtx.Err() != nil {
				return
			}
		}
	}()
	go func() {
		for err := range w.consumer.Errors() {
			g.Log().Warningf(workerCtx, "Mojing hardware_dialogue Kafka consumer async error: %+v", err)
		}
	}()
	return nil
}

func (w *KafkaHardwareDialogueWorker) Shutdown(_ context.Context) error {
	if w.consumer == nil {
		return nil
	}
	w.mu.Lock()
	if w.cancel != nil {
		w.cancel()
		w.cancel = nil
	}
	w.mu.Unlock()
	return w.consumer.Close()
}

func (w *KafkaHardwareDialogueWorker) handleKafkaMessage(ctx context.Context, message *sarama.ConsumerMessage) error {
	if message == nil {
		return nil
	}
	var envelope hardwareDialogueEnvelope
	if err := json.Unmarshal(message.Value, &envelope); err != nil {
		return err
	}
	switch strings.TrimSpace(envelope.EventType) {
	case hardwareDialogueChangedEvent:
		return w.handleChangedEvent(ctx, envelope)
	case hardwareDialogueChunkEvent:
		return w.handleChunkEvent(ctx, envelope)
	default:
		return fmt.Errorf("unsupported event_type: %s", envelope.EventType)
	}
}

func (w *KafkaHardwareDialogueWorker) handleChangedEvent(ctx context.Context, envelope hardwareDialogueEnvelope) error {
	eventUserID := firstNonEmpty(envelope.UserID, envelope.Payload.UserID)
	sessionID := firstNonEmpty(envelope.SessionID, envelope.Payload.SessionID)
	if sessionID == "" || strings.TrimSpace(envelope.MsgID) == "" {
		return fmt.Errorf("msg_id and session_id are required")
	}
	deviceID, ownerUserID, bindingID, owned, err := w.resolver.ResolveCurrentOwner(ctx, envelope.Payload.DeviceID, sessionID)
	if err != nil {
		return err
	}
	if !owned {
		g.Log().Warningf(ctx, "Mojing hardware_dialogue Kafka event ignored: active device owner not found event_user=%s device=%s session=%s", eventUserID, envelope.Payload.DeviceID, sessionID)
		return nil
	}
	eventOwnerID := firstNonEmpty(envelope.OwnerUserID, envelope.Payload.OwnerUserID, eventUserID)
	eventBindingID := firstNonEmpty(envelope.BindingID, envelope.Payload.BindingID)
	if eventOwnerID != ownerUserID || (eventBindingID != "" && eventBindingID != bindingID) {
		g.Log().Warningf(ctx, "Mojing hardware_dialogue event ignored: stale ownership event_owner=%s event_binding=%s current_owner=%s current_binding=%s", eventOwnerID, eventBindingID, ownerUserID, bindingID)
		return nil
	}
	if w.publisher == nil {
		return nil
	}
	messageID := firstNonEmpty(envelope.MessageID, envelope.Payload.MessageID)
	occurredAt := firstNonEmpty(envelope.Payload.UpdatedAt, envelope.Timestamp)
	if occurredAt == "" {
		occurredAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	return w.publisher.Publish(ctx, mojingpush.NewUserEvent(ownerUserID, "messages", mojingpush.RealtimeEvent{
		EventID:    envelope.MsgID,
		EventType:  "messages.changed",
		SourceType: "chat_session",
		SourceID:   sessionID,
		TraceID:    envelope.TraceID,
		OccurredAt: occurredAt,
		Data: map[string]interface{}{
			"action":     "hardware_dialogue_changed",
			"session_id": sessionID,
			"device_id":  deviceID,
			"message_id": messageID,
			"sync_path":  "/api/mojing/messages/sync",
		},
	}))
}

func (w *KafkaHardwareDialogueWorker) handleChunkEvent(ctx context.Context, envelope hardwareDialogueEnvelope) error {
	eventUserID := firstNonEmpty(envelope.UserID, envelope.Payload.UserID)
	sessionID := firstNonEmpty(envelope.SessionID, envelope.Payload.SessionID)
	if sessionID == "" || strings.TrimSpace(envelope.MsgID) == "" {
		return fmt.Errorf("msg_id and session_id are required")
	}
	deviceID, ownerUserID, bindingID, owned, err := w.resolver.ResolveCurrentOwner(ctx, envelope.Payload.DeviceID, sessionID)
	if err != nil {
		return err
	}
	if !owned {
		g.Log().Warningf(ctx, "Mojing hardware_dialogue chunk ignored: active device owner not found event_user=%s device=%s session=%s", eventUserID, envelope.Payload.DeviceID, sessionID)
		return nil
	}
	eventOwnerID := firstNonEmpty(envelope.OwnerUserID, envelope.Payload.OwnerUserID, eventUserID)
	eventBindingID := firstNonEmpty(envelope.BindingID, envelope.Payload.BindingID)
	if eventOwnerID != ownerUserID || (eventBindingID != "" && eventBindingID != bindingID) {
		g.Log().Warningf(ctx, "Mojing hardware_dialogue chunk ignored: stale ownership event_owner=%s event_binding=%s current_owner=%s current_binding=%s", eventOwnerID, eventBindingID, ownerUserID, bindingID)
		return nil
	}
	if w.publisher == nil {
		return nil
	}
	messageID := firstNonEmpty(envelope.MessageID, envelope.Payload.MessageID)
	occurredAt := firstNonEmpty(envelope.Payload.UpdatedAt, envelope.Timestamp)
	if occurredAt == "" {
		occurredAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	data := map[string]interface{}{
		"action":     "hardware_dialogue_chunk",
		"session_id": sessionID,
		"device_id":  deviceID,
		"message_id": messageID,
		"text":       envelope.Payload.Text,
		"user_text":  envelope.Payload.UserText,
		"final":      envelope.Payload.Final,
		"ingress_id": envelope.Payload.IngressID,
		"seq":        envelope.Payload.Seq,
		"sync_path":  "/api/mojing/messages/sync",
	}
	if envelope.Payload.Persisted != nil {
		data["persisted"] = *envelope.Payload.Persisted
	}
	return w.publisher.Publish(ctx, mojingpush.NewUserEvent(ownerUserID, "messages", mojingpush.RealtimeEvent{
		EventID:    envelope.MsgID,
		EventType:  "messages.chunk",
		SourceType: "chat_session",
		SourceID:   sessionID,
		TraceID:    envelope.TraceID,
		OccurredAt: occurredAt,
		Data:       data,
	}))
}

type kafkaHardwareDialogueHandler struct {
	worker *KafkaHardwareDialogueWorker
}

func (h *kafkaHardwareDialogueHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *kafkaHardwareDialogueHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *kafkaHardwareDialogueHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for message := range claim.Messages() {
		if err := h.worker.handleKafkaMessage(context.Background(), message); err != nil {
			g.Log().Warningf(
				context.Background(),
				"Mojing hardware_dialogue Kafka message not committed: topic=%s partition=%d offset=%d err=%+v",
				message.Topic,
				message.Partition,
				message.Offset,
				err,
			)
			continue
		}
		session.MarkMessage(message, "")
	}
	return nil
}
