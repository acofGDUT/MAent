package mojingmq

import (
	"context"
	"testing"

	"github.com/IBM/sarama"

	"hotgo/internal/logic/mojingpush"
)

type fakeHardwareDialogueOwnerResolver struct {
	deviceID    string
	ownerUserID string
	bindingID   string
	owned       bool
	err         error
}

func (f fakeHardwareDialogueOwnerResolver) ResolveCurrentOwner(
	context.Context,
	string,
	string,
) (string, string, string, bool, error) {
	return f.deviceID, f.ownerUserID, f.bindingID, f.owned, f.err
}

func TestKafkaHardwareDialogueWorkerPublishesMessagesChanged(t *testing.T) {
	publisher := mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 1})
	worker := NewKafkaHardwareDialogueWorker(
		nil,
		fakeHardwareDialogueOwnerResolver{deviceID: "device-1", ownerUserID: "user-2", bindingID: "binding-2", owned: true},
		"hardware_dialogue",
		publisher,
	)

	err := worker.handleKafkaMessage(context.Background(), &sarama.ConsumerMessage{
		Topic: "hardware_dialogue",
		Value: []byte(`{
			"msg_id":"event-1",
			"trace_id":"trace-1",
			"timestamp":"2026-08-04T00:00:00Z",
			"event_type":"hardware_dialogue.changed",
			"user_id":"user-2",
			"session_id":"main:device-1",
			"message_id":"message-1",
			"payload":{"device_id":"device-1"}
		}`),
	})
	if err != nil {
		t.Fatalf("handleKafkaMessage() error = %v", err)
	}

	published := publisher.Published()
	if len(published) != 1 {
		t.Fatalf("Published() length = %d, want 1", len(published))
	}
	message := published[0]
	if message.Channel != "user:user-2:messages" || message.EventType != "messages.changed" {
		t.Fatalf("published message = %#v", message)
	}
	payload, ok := message.Data["data"].(map[string]interface{})
	if !ok || payload["session_id"] != "main:device-1" || payload["sync_path"] != "/api/mojing/messages/sync" {
		t.Fatalf("published payload = %#v", message.Data["data"])
	}
}

func TestKafkaHardwareDialogueWorkerIgnoresUnownedSession(t *testing.T) {
	publisher := mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 1})
	worker := NewKafkaHardwareDialogueWorker(
		nil,
		fakeHardwareDialogueOwnerResolver{owned: false},
		"hardware_dialogue",
		publisher,
	)

	err := worker.handleKafkaMessage(context.Background(), &sarama.ConsumerMessage{
		Value: []byte(`{
			"msg_id":"event-1",
			"event_type":"hardware_dialogue.changed",
			"user_id":"user-1",
			"session_id":"main:device-1"
		}`),
	})
	if err != nil {
		t.Fatalf("handleKafkaMessage() error = %v", err)
	}
	if len(publisher.Published()) != 0 {
		t.Fatalf("Published() = %#v, want none", publisher.Published())
	}
}

func TestKafkaHardwareDialogueWorkerPublishesChunksToCurrentDeviceOwner(t *testing.T) {
	publisher := mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 1})
	worker := NewKafkaHardwareDialogueWorker(
		nil,
		fakeHardwareDialogueOwnerResolver{deviceID: "device-1", ownerUserID: "user-2", bindingID: "binding-2", owned: true},
		"hardware_dialogue",
		publisher,
	)

	err := worker.handleKafkaMessage(context.Background(), &sarama.ConsumerMessage{
		Value: []byte(`{
			"msg_id":"chunk-1",
			"event_type":"hardware_dialogue.chunk",
			"user_id":"user-2",
			"session_id":"main:device-1",
			"payload":{"device_id":"device-1","ingress_id":"ingress-1","text":"hello","final":true,"persisted":true,"seq":1}
		}`),
	})
	if err != nil {
		t.Fatalf("handleKafkaMessage() error = %v", err)
	}

	published := publisher.Published()
	if len(published) != 1 || published[0].Channel != "user:user-2:messages" || published[0].EventType != "messages.chunk" {
		t.Fatalf("published messages = %#v", published)
	}
	data, ok := published[0].Data["data"].(map[string]interface{})
	if !ok || data["persisted"] != true || data["ingress_id"] != "ingress-1" {
		t.Fatalf("persistence metadata was not forwarded: %#v", published[0].Data)
	}
}

func TestPostgresHardwareDialogueOwnerResolverRejectsMismatchedDeviceSession(t *testing.T) {
	resolver := postgresHardwareDialogueOwnerResolver{}
	deviceID, ownerUserID, bindingID, owned, err := resolver.ResolveCurrentOwner(
		context.Background(),
		"device-1",
		"main:device-2",
	)
	if err != nil || owned || deviceID != "" || ownerUserID != "" || bindingID != "" {
		t.Fatalf("ResolveCurrentOwner() = device=%q owner=%q binding=%q owned=%v err=%v", deviceID, ownerUserID, bindingID, owned, err)
	}
}

func TestKafkaHardwareDialogueWorkerRejectsStaleBinding(t *testing.T) {
	publisher := mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 1})
	worker := NewKafkaHardwareDialogueWorker(
		nil,
		fakeHardwareDialogueOwnerResolver{deviceID: "device-1", ownerUserID: "user-2", bindingID: "binding-2", owned: true},
		"hardware_dialogue",
		publisher,
	)
	err := worker.handleKafkaMessage(context.Background(), &sarama.ConsumerMessage{Value: []byte(`{
		"msg_id":"event-stale","event_type":"hardware_dialogue.changed",
		"user_id":"user-1","owner_user_id":"user-1","binding_id":"binding-1",
		"session_id":"main:device-1","payload":{"device_id":"device-1"}
	}`)})
	if err != nil {
		t.Fatalf("handleKafkaMessage() error = %v", err)
	}
	if len(publisher.Published()) != 0 {
		t.Fatalf("stale binding was published: %#v", publisher.Published())
	}
}
