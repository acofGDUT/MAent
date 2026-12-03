package device

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"

	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

func TestRealMQTTPublishSmoke(t *testing.T) {
	if os.Getenv("MOJING_REAL_MQTT_SMOKE") != "1" {
		t.Skip("set MOJING_REAL_MQTT_SMOKE=1 to publish to the real device MQTT broker")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	configureSmokeDB(t, ctx)

	config, err := mojingconfig.Load(ctx)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if !config.DeviceMQTT.Enabled || config.DeviceMQTT.DeviceKey == "" || config.DeviceMQTT.DeviceSecret == "" {
		t.Fatalf("mojing.deviceMqtt is not fully configured")
	}

	deviceID := uuid.NewString()
	traceID := fmt.Sprintf("real-mqtt-smoke-%d", time.Now().UnixMilli())
	deviceCode := "real-mqtt-smoke-" + deviceID
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, current_firmware_version, current_firmware_version_code, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', '1.0.0', 100, 'activated')
	`, deviceID, deviceCode)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, region, mqtt_device_key, mqtt_secret_ref, broker_host, broker_port, credential_status)
		values ($1, $2, 'baidu-iot', $3, $4, 'real-mqtt-smoke-secret-ref', $5, $6, 'active')
	`, uuid.NewString(), deviceID, config.DeviceMQTT.Region, config.DeviceMQTT.DeviceKey, config.DeviceMQTT.Broker, config.DeviceMQTT.Port)
	if err != nil {
		t.Fatalf("insert mqtt credential: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.device_commands where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.devices where id = $1`, deviceID)
	})

	result, err := New().CreateInternalCommand(ctx, service.MojingDeviceCommandInput{
		DeviceID: deviceID,
		Source:   "internal",
		Command:  "volume_set",
		Data:     g.Map{"percentage": 35},
		TraceID:  traceID,
		MarkSent: true,
	})
	if err != nil {
		t.Fatalf("CreateInternalCommand real MQTT publish: %v", err)
	}
	commandID := g.NewVar(result["command_id"]).String()
	record, err := mojingdb.DB().GetOne(ctx, `
		select status, mqtt_topic, published_at, error_code, error_message
		from backend.device_commands
		where command_id = $1 and deleted = false
	`, commandID)
	if err != nil {
		t.Fatalf("query command: %v", err)
	}
	if record.IsEmpty() {
		t.Fatalf("device command was not recorded")
	}
	if record["status"].String() != "sent" {
		t.Fatalf("status = %q, want sent; error=%s/%s", record["status"].String(), record["error_code"].String(), record["error_message"].String())
	}
	wantTopic := fmt.Sprintf("$iot/%s/user/command", config.DeviceMQTT.DeviceKey)
	if record["mqtt_topic"].String() != wantTopic {
		t.Fatalf("mqtt_topic = %q, want %q", record["mqtt_topic"].String(), wantTopic)
	}
	if record["published_at"].IsNil() {
		t.Fatalf("published_at is null")
	}
}

func configureSmokeDB(t *testing.T, ctx context.Context) {
	t.Helper()
	if os.Getenv("GF_GCFG_PATH") == "" {
		os.Setenv("GF_GCFG_PATH", findSmokeConfigPath(t))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		os.Setenv("GF_GCFG_FILE", "config.yaml")
	}
	if err := mojingdb.Configure(ctx); err != nil {
		t.Fatalf("configure Mojing DB: %v", err)
	}
}

func findSmokeConfigPath(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		candidate := filepath.Join(dir, "manifest", "config", "config.yaml")
		if _, err := os.Stat(candidate); err == nil {
			return filepath.Join(dir, "manifest", "config")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("manifest/config/config.yaml not found from %s", dir)
		}
		dir = parent
	}
}
