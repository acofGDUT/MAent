package devicemqtt

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"hotgo/internal/model/mojingconfig"
)

type fakeSubscriberConnector struct {
	connectedConfig mojingconfig.DeviceMQTTConfig
	topic           string
	qos             byte
	message         InboundMessage
	handler         InboundHandler
	published       []Message
}

func (c *fakeSubscriberConnector) Connect(ctx context.Context, config mojingconfig.DeviceMQTTConfig, handler InboundHandler) error {
	c.connectedConfig = config
	c.topic = config.SubscribeTopicPattern
	c.qos = byte(config.SubscribeQOS)
	c.handler = handler
	if c.message.Topic != "" {
		return handler.HandleInboundMQTT(ctx, c.message)
	}
	return nil
}

func (c *fakeSubscriberConnector) Disconnect() {}

func (c *fakeSubscriberConnector) Publish(ctx context.Context, message Message) error {
	c.published = append(c.published, message)
	return nil
}

func TestBackendSubscriberUsesStaticIdentityAndSubscribesHardwareTopic(t *testing.T) {
	ctx := context.Background()
	fake := &fakeSubscriberConnector{
		message: InboundMessage{
			Topic:   "$iot/hardware-key-1/user/status",
			Payload: []byte(`{"status":"online"}`),
			QOS:     1,
		},
	}
	restore := SetSubscriberConnectorForTest(func(mojingconfig.DeviceMQTTConfig) subscriberConnector {
		return fake
	})
	defer restore()

	var received InboundMessage
	subscriber := NewBackendSubscriber(mojingconfig.DeviceMQTTConfig{
		Enabled:               true,
		BackendIdentityMode:   "static",
		IoTCoreID:             "iotcore-dev",
		Region:                "gz",
		Broker:                "mqtt.example",
		Port:                  1884,
		UseTLS:                true,
		DeviceKey:             "backend_service_1",
		DeviceSecret:          "backend-secret",
		SubscribeTopicPattern: "$iot/+/user/+",
		SubscribeQOS:          1,
	})

	if err := subscriber.Start(ctx, InboundHandlerFunc(func(_ context.Context, message InboundMessage) error {
		received = message
		return nil
	})); err != nil {
		t.Fatalf("Start: %v", err)
	}

	if fake.connectedConfig.DeviceKey != "backend_service_1" {
		t.Fatalf("connected DeviceKey = %q", fake.connectedConfig.DeviceKey)
	}
	if fake.connectedConfig.DeviceSecret != "backend-secret" {
		t.Fatalf("connected DeviceSecret = %q", fake.connectedConfig.DeviceSecret)
	}
	if fake.topic != "$iot/+/user/+" || fake.qos != 1 {
		t.Fatalf("subscription = %s qos=%d", fake.topic, fake.qos)
	}
	if received.Topic != "$iot/hardware-key-1/user/status" {
		t.Fatalf("received topic = %q", received.Topic)
	}
	status := subscriber.Status()
	if status["subscriber"] != "connected" || status["backend_identity_mode"] != "static" {
		t.Fatalf("status = %#v", status)
	}
	if strings.Contains(gString(status["device_key"]), "backend-secret") || gString(status["device_secret"]) != "" {
		t.Fatalf("status leaked secret: %#v", status)
	}
}

func TestBackendSubscriberRejectsDuplicateHardwareDeviceKey(t *testing.T) {
	ctx := context.Background()
	subscriber := NewBackendSubscriber(mojingconfig.DeviceMQTTConfig{
		Enabled:               true,
		BackendIdentityMode:   "static",
		IoTCoreID:             "iotcore-dev",
		Broker:                "mqtt.example",
		Port:                  1884,
		DeviceKey:             "hardware-key-1",
		DeviceSecret:          "backend-secret",
		SubscribeTopicPattern: "$iot/+/user/+",
	}, WithIdentityConflictChecker(func(context.Context, string) (bool, error) {
		return true, nil
	}))

	err := subscriber.Start(ctx, InboundHandlerFunc(func(context.Context, InboundMessage) error { return nil }))
	if err == nil || !strings.Contains(err.Error(), "MQTT_BACKEND_IDENTITY_CONFLICT") {
		t.Fatalf("Start error = %v, want MQTT_BACKEND_IDENTITY_CONFLICT", err)
	}
}

func TestBackendSubscriberHeartbeatsAndReleasesRegistryLease(t *testing.T) {
	ctx := context.Background()
	var heartbeatCount atomic.Int32
	var releaseCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/mqtt-keys/acquire":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":           true,
				"keyId":        "lease-for-subscriber",
				"deviceKey":    "backend_lease_key",
				"deviceSecret": "backend-lease-secret",
				"leaseTtlSec":  60,
			})
		case "/v1/mqtt-keys/heartbeat":
			heartbeatCount.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
		case "/v1/mqtt-keys/release":
			releaseCount.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	fake := &fakeSubscriberConnector{}
	restore := SetSubscriberConnectorForTest(func(mojingconfig.DeviceMQTTConfig) subscriberConnector {
		return fake
	})
	defer restore()

	subscriber := NewBackendSubscriber(mojingconfig.DeviceMQTTConfig{
		Enabled:               true,
		BackendIdentityMode:   "registry",
		IoTCoreID:             "iotcore-dev",
		Region:                "gz",
		Broker:                "mqtt.example",
		Port:                  1884,
		SubscribeTopicPattern: "$iot/+/user/+",
		RegistryLease: mojingconfig.RegistryLeaseConfig{
			BaseURL:                  server.URL,
			InstanceID:               "hotgo-node-subscriber-test",
			Env:                      "test",
			HeartbeatIntervalSeconds: 1,
			HeartbeatFailThreshold:   2,
		},
	})
	if err := subscriber.Start(ctx, InboundHandlerFunc(func(context.Context, InboundMessage) error { return nil })); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if fake.connectedConfig.DeviceKey != "backend_lease_key" {
		t.Fatalf("connected DeviceKey = %q", fake.connectedConfig.DeviceKey)
	}
	deadline := time.Now().Add(1500 * time.Millisecond)
	for heartbeatCount.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if heartbeatCount.Load() == 0 {
		t.Fatalf("heartbeatCount = 0, want > 0")
	}
	subscriber.Stop()
	if releaseCount.Load() != 1 {
		t.Fatalf("releaseCount = %d, want 1", releaseCount.Load())
	}
}

func TestBackendSubscriberBecomesRuntimePublisherAfterStart(t *testing.T) {
	ctx := context.Background()
	fake := &fakeSubscriberConnector{}
	restoreConnector := SetSubscriberConnectorForTest(func(mojingconfig.DeviceMQTTConfig) subscriberConnector {
		return fake
	})
	defer restoreConnector()
	restorePublisher := SetPublisherForTest(nil)
	defer restorePublisher()
	ClearRuntimePublisherForTest()

	subscriber := NewBackendSubscriber(mojingconfig.DeviceMQTTConfig{
		Enabled:               true,
		BackendIdentityMode:   "static",
		IoTCoreID:             "iotcore-dev",
		Region:                "gz",
		Broker:                "mqtt.example",
		Port:                  1884,
		DeviceKey:             "backend_service_1",
		DeviceSecret:          "backend-secret",
		SubscribeTopicPattern: "$iot/+/user/+",
	})
	if err := subscriber.Start(ctx, InboundHandlerFunc(func(context.Context, InboundMessage) error { return nil })); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := DefaultPublisher(ctx).Publish(ctx, Message{
		Topic:   "$iot/hardware/user/command",
		QOS:     1,
		Payload: map[string]interface{}{"command_id": "cmd-1"},
	}); err != nil {
		t.Fatalf("DefaultPublisher.Publish: %v", err)
	}
	if len(fake.published) != 1 {
		t.Fatalf("published len = %d, want 1", len(fake.published))
	}
	subscriber.Stop()
	if publisher, ok := DefaultPublisher(ctx).(*BackendSubscriber); ok && publisher == subscriber {
		t.Fatalf("subscriber remained runtime publisher after Stop")
	}
}

func gString(value interface{}) string {
	if value == nil {
		return ""
	}
	return value.(string)
}
