package mqttinbound

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	_ "hotgo/internal/logic/mojing/chat"
	_ "hotgo/internal/logic/mojing/device"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
)

func TestInboundStatusUpdatesDeviceSnapshotFromLegacyPayload(t *testing.T) {
	ctx := context.Background()
	configureInboundTestDB(t, ctx)
	deviceID, mqttKey := insertInboundDevice(t, ctx, "tdd-mqtt-status")
	t.Cleanup(func() { cleanupInboundDevice(t, ctx, deviceID) })

	payload := mustJSON(t, g.Map{
		"status":                "online",
		"battery_level":         88,
		"signal_strength":       77,
		"current_volume":        66,
		"current_brightness":    55,
		"color_temp_percentage": 44,
		"firmware_version":      "1.2.3",
		"version_code":          123,
	})
	result, err := New().ProcessInboundMQTT(ctx, devicemqtt.InboundMessage{
		Topic:   "$iot/" + mqttKey + "/user/status",
		Payload: payload,
		QOS:     1,
	})
	if err != nil {
		t.Fatalf("ProcessInboundMQTT: %v", err)
	}
	if result["status"] != "handled" || result["message_type"] != "status" {
		t.Fatalf("unexpected result: %#v", result)
	}
	state, err := mojingdb.DB().GetOne(ctx, `
		select online_state, mqtt_state, battery_percent, signal_percent, volume_percent,
		       brightness_percent, color_temp_percent
		from backend.device_state_current
		where device_id = $1 and deleted = false
	`, deviceID)
	if err != nil {
		t.Fatalf("query state: %v", err)
	}
	if state["online_state"].String() != "online" || state["mqtt_state"].String() != "connected" {
		t.Fatalf("state online/mqtt = %#v", state)
	}
	for key, want := range map[string]int{"battery_percent": 88, "signal_percent": 77, "volume_percent": 66, "brightness_percent": 55, "color_temp_percent": 44} {
		if state[key].Int() != want {
			t.Fatalf("%s = %d, want %d", key, state[key].Int(), want)
		}
	}
	version, err := mojingdb.DB().GetValue(ctx, `select current_firmware_version from backend.devices where id = $1`, deviceID)
	if err != nil {
		t.Fatalf("query firmware version: %v", err)
	}
	if version.String() != "1.2.3" {
		t.Fatalf("firmware version = %q, want 1.2.3", version.String())
	}
}

func TestInboundResponseUpdatesCommandIdempotently(t *testing.T) {
	ctx := context.Background()
	configureInboundTestDB(t, ctx)
	deviceID, mqttKey := insertInboundDevice(t, ctx, "tdd-mqtt-response")
	commandID := "cmd_tdd_" + uuid.NewString()
	insertInboundCommand(t, ctx, deviceID, mqttKey, commandID, "volume_set")
	t.Cleanup(func() { cleanupInboundDevice(t, ctx, deviceID) })

	payload := mustJSON(t, g.Map{
		"command_id": commandID,
		"command":    "volume_set",
		"status":     "success",
		"message":    "ok",
		"timestamp":  int64(1710000000000),
		"result": g.Map{
			"current_volume": 42,
		},
	})
	router := New()
	result, err := router.ProcessInboundMQTT(ctx, devicemqtt.InboundMessage{
		Topic:   "$iot/" + mqttKey + "/user/response",
		Payload: payload,
		QOS:     1,
	})
	if err != nil {
		t.Fatalf("ProcessInboundMQTT: %v", err)
	}
	if result["status"] != "handled" || result["message_type"] != "response" {
		t.Fatalf("unexpected result: %#v", result)
	}
	command, err := mojingdb.DB().GetOne(ctx, `
		select status, response_payload::text as response_payload, error_code, error_message
		from backend.device_commands
		where command_id = $1 and deleted = false
	`, commandID)
	if err != nil {
		t.Fatalf("query command: %v", err)
	}
	if command["status"].String() != "ack_success" {
		t.Fatalf("command status = %q, want ack_success", command["status"].String())
	}
	if command["error_code"].String() != "" || command["error_message"].String() != "" {
		t.Fatalf("success command error fields = code %q message %q, want empty", command["error_code"].String(), command["error_message"].String())
	}
	var response map[string]any
	if err := json.Unmarshal([]byte(command["response_payload"].String()), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if response["command_id"] != commandID {
		t.Fatalf("response command_id = %#v", response["command_id"])
	}

	duplicate, err := router.ProcessInboundMQTT(ctx, devicemqtt.InboundMessage{Topic: "$iot/" + mqttKey + "/user/response", Payload: payload})
	if err != nil {
		t.Fatalf("duplicate ProcessInboundMQTT: %v", err)
	}
	if duplicate["duplicate"] != true {
		t.Fatalf("duplicate result = %#v, want duplicate=true", duplicate)
	}
}

func TestInboundResponseRejectsLegacyCmdField(t *testing.T) {
	ctx := context.Background()
	configureInboundTestDB(t, ctx)
	deviceID, mqttKey := insertInboundDevice(t, ctx, "tdd-mqtt-current-response")
	commandID := "cmd_tdd_" + uuid.NewString()
	insertInboundCommand(t, ctx, deviceID, mqttKey, commandID, "volume_set")
	t.Cleanup(func() { cleanupInboundDevice(t, ctx, deviceID) })

	result, err := New().ProcessInboundMQTT(ctx, devicemqtt.InboundMessage{
		Topic: "$iot/" + mqttKey + "/user/response",
		Payload: mustJSON(t, g.Map{
			"command_id": commandID,
			"cmd":        "volume_set",
			"status":     "success",
			"result":     g.Map{"current_volume": 42},
		}),
		QOS: 1,
	})
	if err != nil {
		t.Fatalf("ProcessInboundMQTT: %v", err)
	}
	if result["status"] != "ignored" || result["error_code"] != "MQTT_INBOUND_COMMAND_REQUIRED" {
		t.Fatalf("result=%#v", result)
	}
	commandStatus, err := mojingdb.DB().GetValue(ctx, `select status from backend.device_commands where command_id=$1`, commandID)
	if err != nil || commandStatus.String() != "sent" {
		t.Fatalf("command status=%q err=%v, want sent", commandStatus.String(), err)
	}
}

func TestInboundIgnoresMalformedPayloadAndUnknownType(t *testing.T) {
	ctx := context.Background()
	configureInboundTestDB(t, ctx)
	router := New()

	malformed, err := router.ProcessInboundMQTT(ctx, devicemqtt.InboundMessage{
		Topic:   "$iot/missing-device/user/status",
		Payload: []byte("{"),
	})
	if err != nil {
		t.Fatalf("malformed ProcessInboundMQTT error = %v, want nil", err)
	}
	if malformed["status"] != "ignored" || malformed["error_code"] != "MQTT_INBOUND_INVALID_JSON" {
		t.Fatalf("malformed result = %#v", malformed)
	}

	unknown, err := router.ProcessInboundMQTT(ctx, devicemqtt.InboundMessage{
		Topic:   "$iot/missing-device/user/unknown",
		Payload: mustJSON(t, g.Map{"hello": "world"}),
	})
	if err != nil {
		t.Fatalf("unknown ProcessInboundMQTT error = %v, want nil", err)
	}
	if unknown["status"] != "ignored" || unknown["message_type"] != "unknown" {
		t.Fatalf("unknown result = %#v", unknown)
	}
}

func TestPurgeExpiredInboundEventsDeletesOnlyPastRetention(t *testing.T) {
	ctx := context.Background()
	configureInboundTestDB(t, ctx)
	deviceID, mqttKey := insertInboundDevice(t, ctx, "tdd-mqtt-retention")
	t.Cleanup(func() { cleanupInboundDevice(t, ctx, deviceID) })
	oldID := uuid.NewString()
	newID := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_inbound_events
		  (id,mqtt_device_key,device_id,topic,message_type,processing_status,error_code,payload,result_summary,received_at)
		values
		  ($1,$2,$3,$4,'response','ignored','TEST_OLD','{}'::jsonb,'{}'::jsonb,now()-interval '36501 days'),
		  ($5,$2,$3,$4,'response','ignored','TEST_NEW','{}'::jsonb,'{}'::jsonb,now())
	`, oldID, mqttKey, deviceID, "$iot/"+mqttKey+"/user/response", newID)
	if err != nil {
		t.Fatalf("insert retention fixtures: %v", err)
	}
	count, err := New().PurgeExpiredInboundEvents(ctx, 36500, 100)
	if err != nil || count < 1 {
		t.Fatalf("purge count=%d err=%v", count, err)
	}
	remaining, err := mojingdb.DB().GetValue(ctx, `select count(*) from backend.device_mqtt_inbound_events where id in ($1,$2)`, oldID, newID)
	if err != nil || remaining.Int() != 1 {
		t.Fatalf("remaining=%d err=%v", remaining.Int(), err)
	}
}

func configureInboundTestDB(t *testing.T, ctx context.Context) {
	t.Helper()
	if os.Getenv("GF_GCFG_PATH") == "" {
		os.Setenv("GF_GCFG_PATH", findInboundServerConfigPath(t))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		os.Setenv("GF_GCFG_FILE", "config.yaml")
	}
	if err := mojingdb.Configure(ctx); err != nil {
		t.Fatalf("configure Mojing DB: %v", err)
	}
}

func insertInboundDevice(t *testing.T, ctx context.Context, prefix string) (string, string) {
	t.Helper()
	deviceID := uuid.NewString()
	mqttKey := prefix + "-" + deviceID[:8]
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status, current_firmware_version, current_firmware_version_code)
		values ($1, $2, 'mojing_mirror', 'mojing_mirror_v1', 'stable', 'activated', '1.0.0', 100)
	`, deviceID, prefix+"-"+deviceID[:8]); err != nil {
		t.Fatalf("insert device: %v", err)
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, region, mqtt_device_key, mqtt_secret_ref, broker_host, broker_port, auth_type, credential_status)
		values ($1, $2, 'baidu-iot', 'gz', $3, 'secret://tdd', 'example.iot.gz.baidubce.com', 1884, 'device_secret', 'active')
	`, uuid.NewString(), deviceID, mqttKey); err != nil {
		t.Fatalf("insert mqtt credential: %v", err)
	}
	return deviceID, mqttKey
}

func insertInboundCommand(t *testing.T, ctx context.Context, deviceID, mqttKey, commandID, command string) {
	t.Helper()
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_commands
		  (id, command_id, device_id, source, command_name, request_params, response_payload,
		   status, mqtt_topic, mqtt_qos, published_at, timeout_at, trace_id, owner_instance)
		values ($1, $2, $3, 'test', $4, '{}'::jsonb, '{}'::jsonb, 'sent', $5, 1, now(), now() + interval '15 seconds', 'trace-mqtt-inbound', 'test')
	`, uuid.NewString(), commandID, deviceID, command, "$iot/"+mqttKey+"/user/command"); err != nil {
		t.Fatalf("insert command: %v", err)
	}
}

func cleanupInboundDevice(t *testing.T, ctx context.Context, deviceID string) {
	t.Helper()
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_inbound_events where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_state_current where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	return data
}

func findInboundServerConfigPath(t *testing.T) string {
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
