package firmware

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	_ "hotgo/internal/logic/mojing/device"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/service"
)

type fakeDeviceMQTTPublisher struct {
	err error
}

func TestFirmwareCommandSourceRejectsUnknownValue(t *testing.T) {
	if source, err := firmwareCommandSource(g.Map{"source": "app"}); err != nil || source != "app" {
		t.Fatalf("app source = %q, %v", source, err)
	}
	if source, err := firmwareCommandSource(g.Map{}); err != nil || source != "admin" {
		t.Fatalf("default source = %q, %v", source, err)
	}
	if _, err := firmwareCommandSource(g.Map{"source": "client_supplied_value"}); err == nil || !strings.Contains(err.Error(), "FIRMWARE_COMMAND_SOURCE_INVALID") {
		t.Fatalf("invalid source error = %v", err)
	}
}

func (p fakeDeviceMQTTPublisher) Publish(context.Context, devicemqtt.Message) error {
	return p.err
}

func (p fakeDeviceMQTTPublisher) Check(context.Context) error {
	return p.err
}

func TestLatestForDeviceUsesHardwareModelAndChannel(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	cleanupFirmwareTestRows(t, ctx, "tdd-fw")

	deviceID := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, current_firmware_version, current_firmware_version_code, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', '1.0.0', 100, 'activated')
	`, deviceID, "tdd-fw-device-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	firmwareSvc := New()
	_, err = firmwareSvc.PublishRelease(ctx, g.Map{
		"hardware_model":      "mirror-v1",
		"firmware_channel":    "stable",
		"version_code":        101,
		"version_name":        "1.0.1",
		"artifact_object_key": "tdd-fw/releases/mirror-v1/stable/1.0.1.bin",
		"file_size":           4096,
		"file_md5":            "0123456789abcdef0123456789abcdef",
		"release_notes":       "stable upgrade",
		"set_latest":          true,
	})
	if err != nil {
		t.Fatalf("PublishRelease stable: %v", err)
	}
	_, err = firmwareSvc.PublishRelease(ctx, g.Map{
		"hardware_model":      "mirror-v1",
		"firmware_channel":    "beta",
		"version_code":        200,
		"version_name":        "2.0.0-beta",
		"artifact_object_key": "tdd-fw/releases/mirror-v1/beta/2.0.0.bin",
		"file_size":           4096,
		"file_md5":            "abcdefabcdefabcdefabcdefabcdefab",
		"set_latest":          true,
	})
	if err != nil {
		t.Fatalf("PublishRelease beta: %v", err)
	}

	latest, err := firmwareSvc.LatestForDevice(ctx, deviceID)
	if err != nil {
		t.Fatalf("LatestForDevice: %v", err)
	}
	if latest["upgrade_available"] != true {
		t.Fatalf("upgrade_available = %#v, want true", latest["upgrade_available"])
	}
	release := g.NewVar(latest["release"]).Map()
	if release["firmware_channel"] != "stable" {
		t.Fatalf("firmware_channel = %#v, want stable", release["firmware_channel"])
	}
	if release["version_name"] != "1.0.1" {
		t.Fatalf("version_name = %#v, want 1.0.1", release["version_name"])
	}
	if release["artifact_media_asset_id"] == "" {
		t.Fatalf("artifact_media_asset_id is empty: %#v", release)
	}
	if !strings.Contains(g.NewVar(release["download_url"]).String(), "/api/mojing/firmware/releases/") {
		t.Fatalf("download_url = %#v, want stable firmware download URL", release["download_url"])
	}

	_, err = mojingdb.DB().Exec(ctx, `
		update backend.devices
		set current_firmware_version = '1.0.1', current_firmware_version_code = 101
		where id = $1
	`, deviceID)
	if err != nil {
		t.Fatalf("update current firmware: %v", err)
	}
	latest, err = firmwareSvc.LatestForDevice(ctx, deviceID)
	if err != nil {
		t.Fatalf("LatestForDevice same version: %v", err)
	}
	if latest["upgrade_available"] != false {
		t.Fatalf("upgrade_available = %#v, want false for same version", latest["upgrade_available"])
	}
}

type fakeFirmwareArtifactStore struct {
	putKey     string
	putContent []byte
	deletedKey string
	downloaded string
}

func (s *fakeFirmwareArtifactStore) Put(_ context.Context, key string, content []byte) error {
	s.putKey = key
	s.putContent = append([]byte(nil), content...)
	return nil
}

func (s *fakeFirmwareArtifactStore) Delete(_ context.Context, key string) error {
	s.deletedKey = key
	return nil
}

func (s *fakeFirmwareArtifactStore) DownloadURL(_ context.Context, key string, _ int64) (string, error) {
	s.downloaded = key
	return "https://tos.example/firmware.bin?signature=test", nil
}

func TestPublishArtifactUploadsVerifiedBytesAndReturnsStableDownloadURL(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	store := &fakeFirmwareArtifactStore{}
	restore := SetFirmwareArtifactStoreForTest(store)
	t.Cleanup(restore)

	content := []byte("stage10-real-firmware-content")
	release, err := New().PublishArtifact(ctx, g.Map{
		"hardware_model": "tdd-stage10-mirror", "firmware_channel": "stable",
		"version_code": 1001, "version_name": "1.0.1", "filename": "firmware.tar",
		"artifact_content": content, "set_latest": true,
	})
	if err != nil {
		t.Fatalf("PublishArtifact: %v", err)
	}
	releaseID := g.NewVar(release["release_id"]).String()
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.firmware_releases where id=$1`, releaseID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.media_assets where object_key=$1`, store.putKey)
	})
	if string(store.putContent) != string(content) || !strings.HasPrefix(store.putKey, "firmware/tdd-stage10-mirror/stable/1.0.1/") {
		t.Fatalf("uploaded key/content = %q/%q", store.putKey, store.putContent)
	}
	if release["file_size"] != len(content) || release["file_md5"] != "d9fb148d691047eeb8192246c5131630" {
		t.Fatalf("release metadata = %#v", release)
	}
	if !strings.Contains(g.NewVar(release["download_url"]).String(), "/api/mojing/firmware/releases/"+releaseID+"/download") {
		t.Fatalf("stable download URL = %#v", release["download_url"])
	}
	signed, err := New().FirmwareDownloadURL(ctx, releaseID)
	if err != nil {
		t.Fatalf("FirmwareDownloadURL: %v", err)
	}
	if signed != "https://tos.example/firmware.bin?signature=test" || store.downloaded != store.putKey {
		t.Fatalf("signed URL/key = %q/%q", signed, store.downloaded)
	}
}

func TestStartOTACreatesTrackedFirmwareCommand(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	cleanupFirmwareTestRows(t, ctx, "tdd-fw-ota")

	deviceID := uuid.NewString()
	mqttKey := "tdd-fw-ota-mqtt-" + deviceID
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, current_firmware_version, current_firmware_version_code, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', '1.0.0', 100, 'activated')
	`, deviceID, "tdd-fw-ota-device-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, mqtt_device_key, mqtt_secret_ref, credential_status)
		values ($1, $2, 'baidu-iot', $3, 'tdd-fw-ota-secret', 'active')
	`, uuid.NewString(), deviceID, mqttKey)
	if err != nil {
		t.Fatalf("insert mqtt credential: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	firmwareSvc := New()
	_, err = firmwareSvc.PublishRelease(ctx, g.Map{
		"hardware_model":      "mirror-v1",
		"firmware_channel":    "stable",
		"version_code":        102,
		"version_name":        "1.0.2",
		"artifact_object_key": "tdd-fw-ota/releases/mirror-v1/stable/1.0.2.bin",
		"file_size":           8192,
		"file_md5":            "22222222222222222222222222222222",
		"set_latest":          true,
	})
	if err != nil {
		t.Fatalf("PublishRelease: %v", err)
	}

	ota, err := firmwareSvc.StartOTA(ctx, deviceID, g.Map{"source": "admin", "trace_id": "tdd-fw-ota-trace"})
	if err != nil {
		t.Fatalf("StartOTA: %v", err)
	}
	if ota["status"] != "accepted" {
		t.Fatalf("status = %#v, want accepted", ota["status"])
	}
	commandID := g.NewVar(ota["command_id"]).String()
	if commandID == "" {
		t.Fatalf("command_id is empty: %#v", ota)
	}
	downlink := g.NewVar(ota["downlink"]).Map()
	payload := g.NewVar(downlink["payload"]).Map()
	if payload["cmd"] != "firmware_update" {
		t.Fatalf("payload cmd = %#v, want firmware_update", payload["cmd"])
	}
	data := g.NewVar(payload["data"]).Map()
	if data["version_name"] != "1.0.2" || g.NewVar(data["version_code"]).Int() != 102 {
		t.Fatalf("payload data version = %#v", data)
	}
	if data["download_url"] == "" || data["file_md5"] == "" || g.NewVar(data["file_size"]).Int() != 8192 {
		t.Fatalf("payload data file fields = %#v", data)
	}

	record, err := mojingdb.DB().GetOne(ctx, `
		select command_name, status, request_params::text as request_params
		from backend.device_commands
		where command_id = $1 and deleted = false
	`, commandID)
	if err != nil {
		t.Fatalf("query command: %v", err)
	}
	if record.IsEmpty() {
		t.Fatalf("device command was not recorded")
	}
	if record["command_name"].String() != "firmware_update" {
		t.Fatalf("command_name = %q", record["command_name"].String())
	}
	if record["status"].String() != "sent" {
		t.Fatalf("status = %q, want sent after MQTT publish", record["status"].String())
	}
}

func TestStartOTAMarksCommandPublishFailedWhenMQTTUnavailable(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	restore := devicemqtt.SetPublisherForTest(fakeDeviceMQTTPublisher{err: errors.New("mqtt device identity already connected")})
	t.Cleanup(restore)
	cleanupFirmwareTestRows(t, ctx, "tdd-fw-publish-failed")

	deviceID := uuid.NewString()
	mqttKey := "tdd-fw-publish-failed-mqtt-" + deviceID
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, current_firmware_version, current_firmware_version_code, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', '1.0.0', 100, 'activated')
	`, deviceID, "tdd-fw-publish-failed-device-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, mqtt_device_key, mqtt_secret_ref, credential_status)
		values ($1, $2, 'baidu-iot', $3, 'tdd-fw-publish-failed-secret', 'active')
	`, uuid.NewString(), deviceID, mqttKey)
	if err != nil {
		t.Fatalf("insert mqtt credential: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	firmwareSvc := New()
	_, err = firmwareSvc.PublishRelease(ctx, g.Map{
		"hardware_model":      "mirror-v1",
		"firmware_channel":    "stable",
		"version_code":        106,
		"version_name":        "1.0.6",
		"artifact_object_key": "tdd-fw-publish-failed/releases/mirror-v1/stable/1.0.6.bin",
		"file_size":           8192,
		"file_md5":            "66666666666666666666666666666666",
		"set_latest":          true,
	})
	if err != nil {
		t.Fatalf("PublishRelease: %v", err)
	}

	_, err = firmwareSvc.StartOTA(ctx, deviceID, g.Map{"source": "admin", "trace_id": "tdd-fw-publish-failed-trace"})
	if err == nil {
		t.Fatalf("StartOTA error = nil, want MQTT publish error")
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select command_name, status, error_code, error_message, published_at
		from backend.device_commands
		where trace_id = $1 and deleted = false
	`, "tdd-fw-publish-failed-trace")
	if err != nil {
		t.Fatalf("query command: %v", err)
	}
	if record.IsEmpty() {
		t.Fatalf("device command was not recorded")
	}
	if record["command_name"].String() != "firmware_update" {
		t.Fatalf("command_name = %q", record["command_name"].String())
	}
	if record["status"].String() != "publish_failed" {
		t.Fatalf("status = %q, want publish_failed", record["status"].String())
	}
	if record["error_code"].String() != "DEVICE_MQTT_PUBLISH_FAILED" {
		t.Fatalf("error_code = %q", record["error_code"].String())
	}
	if !strings.Contains(record["error_message"].String(), "mqtt device identity already connected") {
		t.Fatalf("error_message = %q", record["error_message"].String())
	}
	if !record["published_at"].IsNil() {
		t.Fatalf("published_at = %v, want null", record["published_at"])
	}
}

func TestFirmwareCommandAckUpdatesDeviceFirmwareState(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	cleanupFirmwareTestRows(t, ctx, "tdd-fw-ack")

	deviceID := uuid.NewString()
	mqttKey := "tdd-fw-ack-mqtt-" + deviceID
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, current_firmware_version, current_firmware_version_code, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', '1.0.0', 100, 'activated')
	`, deviceID, "tdd-fw-ack-device-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, mqtt_device_key, mqtt_secret_ref, credential_status)
		values ($1, $2, 'baidu-iot', $3, 'tdd-fw-ack-secret', 'active')
	`, uuid.NewString(), deviceID, mqttKey)
	if err != nil {
		t.Fatalf("insert mqtt credential: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	firmwareSvc := New()
	_, err = firmwareSvc.PublishRelease(ctx, g.Map{
		"hardware_model":      "mirror-v1",
		"firmware_channel":    "stable",
		"version_code":        103,
		"version_name":        "1.0.3",
		"artifact_object_key": "tdd-fw-ack/releases/mirror-v1/stable/1.0.3.bin",
		"file_size":           8192,
		"file_md5":            "33333333333333333333333333333333",
		"set_latest":          true,
	})
	if err != nil {
		t.Fatalf("PublishRelease: %v", err)
	}
	ota, err := firmwareSvc.StartOTA(ctx, deviceID, g.Map{"source": "admin", "trace_id": "tdd-fw-ack-trace"})
	if err != nil {
		t.Fatalf("StartOTA: %v", err)
	}
	commandID := g.NewVar(ota["command_id"]).String()
	accepted, err := service.MojingDevice().MQTTCommandResponse(ctx, g.Map{
		"mqtt_device_key": mqttKey,
		"command_id":      commandID,
		"command":         "firmware_update",
		"status":          "accepted",
		"message":         "ota download started",
		"result":          g.Map{},
	}, service.MojingRequestContext{TraceID: "tdd-fw-ack-trace"})
	if err != nil || accepted["status"] != "executing" {
		t.Fatalf("accepted=%#v err=%v", accepted, err)
	}

	ack, err := service.MojingDevice().MQTTCommandResponse(ctx, g.Map{
		"mqtt_device_key": mqttKey,
		"command_id":      commandID,
		"command":         "firmware_update",
		"status":          "success",
		"message":         "ota installed",
		"result": g.Map{
			"version_name": "1.0.3",
			"version_code": 103,
		},
	}, service.MojingRequestContext{TraceID: "tdd-fw-ack-trace"})
	if err != nil {
		t.Fatalf("MQTTCommandResponse: %v", err)
	}
	if ack["status"] != "ack_success" {
		t.Fatalf("ack status = %#v, want ack_success", ack["status"])
	}
	device, err := mojingdb.DB().GetOne(ctx, `
		select current_firmware_version, current_firmware_version_code, ota_status, last_ota_command_id
		from backend.devices
		where id = $1
	`, deviceID)
	if err != nil {
		t.Fatalf("query device: %v", err)
	}
	if device["current_firmware_version"].String() != "1.0.3" || device["current_firmware_version_code"].Int() != 103 {
		t.Fatalf("device firmware = %s/%d", device["current_firmware_version"].String(), device["current_firmware_version_code"].Int())
	}
	if device["ota_status"].String() != "completed" {
		t.Fatalf("ota_status = %q, want completed", device["ota_status"].String())
	}
	if device["last_ota_command_id"].String() != commandID {
		t.Fatalf("last_ota_command_id = %q, want %q", device["last_ota_command_id"].String(), commandID)
	}
}

func TestFirmwareCommandTimeoutUpdatesDeviceOTAState(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	cleanupFirmwareTestRows(t, ctx, "tdd-fw-timeout")

	deviceID := uuid.NewString()
	mqttKey := "tdd-fw-timeout-mqtt-" + deviceID
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, current_firmware_version, current_firmware_version_code, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', '1.0.0', 100, 'activated')
	`, deviceID, "tdd-fw-timeout-device-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, mqtt_device_key, mqtt_secret_ref, credential_status)
		values ($1, $2, 'baidu-iot', $3, 'tdd-fw-timeout-secret', 'active')
	`, uuid.NewString(), deviceID, mqttKey)
	if err != nil {
		t.Fatalf("insert mqtt credential: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	firmwareSvc := New()
	_, err = firmwareSvc.PublishRelease(ctx, g.Map{
		"hardware_model":      "mirror-v1",
		"firmware_channel":    "stable",
		"version_code":        105,
		"version_name":        "1.0.5",
		"artifact_object_key": "tdd-fw-timeout/releases/mirror-v1/stable/1.0.5.bin",
		"file_size":           8192,
		"file_md5":            "55555555555555555555555555555555",
		"set_latest":          true,
	})
	if err != nil {
		t.Fatalf("PublishRelease: %v", err)
	}
	ota, err := firmwareSvc.StartOTA(ctx, deviceID, g.Map{"source": "admin", "trace_id": "tdd-fw-timeout-trace"})
	if err != nil {
		t.Fatalf("StartOTA: %v", err)
	}
	commandID := g.NewVar(ota["command_id"]).String()
	_, err = mojingdb.DB().Exec(ctx, `update backend.device_commands set timeout_at=now()-interval '1 second' where command_id=$1`, commandID)
	if err != nil {
		t.Fatalf("expire command deadline: %v", err)
	}

	timeout, err := service.MojingDevice().CommandTimeout(ctx, commandID, service.MojingRequestContext{TraceID: "tdd-fw-timeout-trace"})
	if err != nil {
		t.Fatalf("CommandTimeout: %v", err)
	}
	if timeout["status"] != "timeout" {
		t.Fatalf("timeout status = %#v, want timeout", timeout["status"])
	}
	device, err := mojingdb.DB().GetOne(ctx, `
		select ota_status, last_ota_command_id, last_ota_error_code
		from backend.devices
		where id = $1
	`, deviceID)
	if err != nil {
		t.Fatalf("query device: %v", err)
	}
	if device["ota_status"].String() != "timeout" {
		t.Fatalf("ota_status = %q, want timeout", device["ota_status"].String())
	}
	if device["last_ota_command_id"].String() != commandID {
		t.Fatalf("last_ota_command_id = %q, want %q", device["last_ota_command_id"].String(), commandID)
	}
	if device["last_ota_error_code"].String() != "DEVICE_COMMAND_TIMEOUT" {
		t.Fatalf("last_ota_error_code = %q", device["last_ota_error_code"].String())
	}
}

func TestHardwareStateReportUpdatesFirmwareVersion(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	cleanupFirmwareTestRows(t, ctx, "tdd-fw-report")

	deviceID := uuid.NewString()
	mqttKey := "tdd-fw-report-mqtt-" + deviceID
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, current_firmware_version, current_firmware_version_code, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', '1.0.0', 100, 'activated')
	`, deviceID, "tdd-fw-report-device-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, mqtt_device_key, mqtt_secret_ref, credential_status)
		values ($1, $2, 'baidu-iot', $3, 'tdd-fw-report-secret', 'active')
	`, uuid.NewString(), deviceID, mqttKey)
	if err != nil {
		t.Fatalf("insert mqtt credential: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	_, err = service.MojingDevice().MQTTState(ctx, g.Map{
		"mqtt_device_key":  mqttKey,
		"online_state":     "online",
		"mqtt_state":       "connected",
		"firmware_version": "1.0.4",
		"version_code":     104,
		"ota_status":       "completed",
	}, service.MojingRequestContext{TraceID: "tdd-fw-report-trace"})
	if err != nil {
		t.Fatalf("MQTTState: %v", err)
	}
	device, err := mojingdb.DB().GetOne(ctx, `
		select current_firmware_version, current_firmware_version_code, ota_status
		from backend.devices
		where id = $1
	`, deviceID)
	if err != nil {
		t.Fatalf("query device: %v", err)
	}
	if device["current_firmware_version"].String() != "1.0.4" || device["current_firmware_version_code"].Int() != 104 {
		t.Fatalf("device firmware = %s/%d", device["current_firmware_version"].String(), device["current_firmware_version_code"].Int())
	}
	if device["ota_status"].String() != "completed" {
		t.Fatalf("ota_status = %q, want completed", device["ota_status"].String())
	}
}

func configureTestDB(t *testing.T, ctx context.Context) {
	t.Helper()
	restorePublisher := devicemqtt.SetPublisherForTest(fakeDeviceMQTTPublisher{})
	t.Cleanup(restorePublisher)
	if os.Getenv("GF_GCFG_PATH") == "" {
		os.Setenv("GF_GCFG_PATH", findServerConfigPath(t))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		os.Setenv("GF_GCFG_FILE", "config.yaml")
	}
	if err := mojingdb.Configure(ctx); err != nil {
		t.Fatalf("configure Mojing DB: %v", err)
	}
}

func findServerConfigPath(t *testing.T) string {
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

func cleanupFirmwareTestRows(t *testing.T, ctx context.Context, prefix string) {
	t.Helper()
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where trace_id like $1`, prefix+"%")
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.firmware_releases where artifact_object_key like $1`, prefix+"%")
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.media_assets where source_type = 'firmware_release' and object_key like $1`, prefix+"%")
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where device_code like $1`, prefix+"%")
}
