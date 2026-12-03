package adminops

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	_ "hotgo/internal/logic/mojing/device"
	_ "hotgo/internal/logic/mojing/firmware"
	_ "hotgo/internal/logic/mojing/license"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func TestAdminSetFirmwareLatestRequiresReasonAndWritesAudit(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	cleanupAdminOpsTestRows(t, ctx, "tdd-admin-fw")

	releaseA, err := service.MojingFirmware().PublishRelease(ctx, g.Map{
		"hardware_model":      "admin-mirror-v1",
		"firmware_channel":    "stable",
		"version_code":        101,
		"version_name":        "1.0.1",
		"artifact_object_key": "tdd-admin-fw/releases/1.0.1.bin",
		"file_size":           1024,
		"file_md5":            "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"set_latest":          true,
	})
	if err != nil {
		t.Fatalf("PublishRelease A: %v", err)
	}
	releaseB, err := service.MojingFirmware().PublishRelease(ctx, g.Map{
		"hardware_model":      "admin-mirror-v1",
		"firmware_channel":    "stable",
		"version_code":        102,
		"version_name":        "1.0.2",
		"artifact_object_key": "tdd-admin-fw/releases/1.0.2.bin",
		"file_size":           1024,
		"file_md5":            "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	})
	if err != nil {
		t.Fatalf("PublishRelease B: %v", err)
	}
	t.Cleanup(func() {
		cleanupAdminOpsTestRows(t, ctx, "tdd-admin-fw")
	})

	admin := New()
	if _, err := admin.SetFirmwareLatest(ctx, g.NewVar(releaseB["release_id"]).String(), g.Map{
		"actor_admin_id": "admin-1",
		"trace_id":       "trace-admin-missing-reason",
	}); err == nil {
		t.Fatalf("SetFirmwareLatest without reason error = nil, want error")
	}

	result, err := admin.SetFirmwareLatest(ctx, g.NewVar(releaseB["release_id"]).String(), g.Map{
		"actor_admin_id": "admin-1",
		"reason":         "roll out tested stable firmware",
		"trace_id":       "trace-admin-set-latest",
	})
	if err != nil {
		t.Fatalf("SetFirmwareLatest: %v", err)
	}
	if result["is_latest"] != true {
		t.Fatalf("is_latest = %#v, want true", result["is_latest"])
	}

	oldLatest, err := mojingdb.DB().GetValue(ctx, `select is_latest from backend.firmware_releases where id = $1`, releaseA["release_id"])
	if err != nil {
		t.Fatalf("query old latest: %v", err)
	}
	if oldLatest.Bool() {
		t.Fatalf("old release remained latest")
	}
	audit, err := mojingdb.DB().GetOne(ctx, `
		select action, target_type, target_id, reason, trace_id, before_summary::text as before_summary, after_summary::text as after_summary
		from backend.admin_operation_audits
		where trace_id = 'trace-admin-set-latest' and deleted = false
	`)
	if err != nil {
		t.Fatalf("query audit: %v", err)
	}
	if audit.IsEmpty() {
		t.Fatalf("audit row not found")
	}
	if audit["action"].String() != "firmware.set_latest" || audit["target_type"].String() != "firmware_release" {
		t.Fatalf("unexpected audit action/target: %#v", audit)
	}
	if audit["reason"].String() != "roll out tested stable firmware" {
		t.Fatalf("reason = %q", audit["reason"].String())
	}
	if audit["before_summary"].String() == "{}" || audit["after_summary"].String() == "{}" {
		t.Fatalf("audit summaries must not be empty: %#v", audit)
	}
}

func TestAdminRetryLicenseRequiresReasonAndWritesAudit(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)

	deviceID := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'admin-license-v1', 'stable', 'activated')
	`, deviceID, "tdd-admin-license-device-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.admin_operation_audits where target_type = 'device_license' and target_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_licenses where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	if _, err := service.MojingLicense().BindLicense(ctx, deviceID, g.Map{
		"license_provider":      "volc_rtc",
		"product_no":            "product-admin-tdd",
		"provider_device_id":    "admin-provider-device-secret",
		"credential_object_key": "tdd-admin-license/license.zip",
		"trace_id":              "trace-admin-license-bind",
	}); err != nil {
		t.Fatalf("BindLicense: %v", err)
	}
	if _, err := service.MojingLicense().FailLicense(ctx, deviceID, "volc_rtc", g.Map{
		"error_code":    "PROVIDER_TIMEOUT",
		"error_message": "provider timeout",
		"trace_id":      "trace-admin-license-fail",
	}); err != nil {
		t.Fatalf("FailLicense: %v", err)
	}

	admin := New()
	if _, err := admin.RetryLicense(ctx, deviceID, "volc_rtc", g.Map{
		"actor_admin_id": "admin-2",
		"trace_id":       "trace-admin-license-retry-missing-reason",
	}); err == nil {
		t.Fatalf("RetryLicense without reason error = nil, want error")
	}

	result, err := admin.RetryLicense(ctx, deviceID, "volc_rtc", g.Map{
		"actor_admin_id": "admin-2",
		"reason":         "provider recovered after timeout",
		"trace_id":       "trace-admin-license-retry",
	})
	if err != nil {
		t.Fatalf("RetryLicense: %v", err)
	}
	if result["license_status"] != "activated" {
		t.Fatalf("license_status = %#v, want activated", result["license_status"])
	}
	if g.NewVar(result["retry_count"]).Int() != 1 {
		t.Fatalf("retry_count = %#v, want 1", result["retry_count"])
	}

	audit, err := mojingdb.DB().GetOne(ctx, `
		select action, target_type, target_id, reason, trace_id, before_summary::text as before_summary, after_summary::text as after_summary
		from backend.admin_operation_audits
		where trace_id = 'trace-admin-license-retry' and deleted = false
	`)
	if err != nil {
		t.Fatalf("query audit: %v", err)
	}
	if audit.IsEmpty() {
		t.Fatalf("audit row not found")
	}
	if audit["action"].String() != "license.retry" || audit["target_type"].String() != "device_license" {
		t.Fatalf("unexpected audit action/target: %#v", audit)
	}
	if audit["reason"].String() != "provider recovered after timeout" {
		t.Fatalf("reason = %q", audit["reason"].String())
	}
	if audit["before_summary"].String() == "{}" || audit["after_summary"].String() == "{}" {
		t.Fatalf("audit summaries must not be empty: %#v", audit)
	}
}

func TestAdminOverviewCoversCoreTroubleshootingViews(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)

	overview, err := New().Overview(ctx, g.Map{})
	if err != nil {
		t.Fatalf("Overview: %v", err)
	}
	for _, key := range []string{"users", "devices", "commands", "tasks", "notifications", "firmware", "licenses"} {
		section := g.NewVar(overview[key]).Map()
		if section == nil {
			t.Fatalf("overview[%s] missing", key)
		}
		if _, ok := section["total"]; !ok {
			t.Fatalf("overview[%s].total missing: %#v", key, section)
		}
	}
}

func TestAdminRetryActivationRequiresReasonWritesAuditAndListsAudit(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)

	deviceID := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1,$2,'mojing_mirror','admin-activation-v1','stable','registered')
	`, deviceID, "tdd-admin-activation-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, _ = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, mqtt_device_key, mqtt_secret_ref, credential_status)
		values ($1,$2,'baidu-iot',$3,'secret://x','active')
	`, uuid.NewString(), deviceID, "tdd-admin-activation-"+deviceID[:8])
	_, _ = mojingdb.DB().Exec(ctx, `
		insert into backend.device_licenses
		  (id, device_id, license_provider, license_status)
		values ($1,$2,'volc_rtc','activated')
	`, uuid.NewString(), deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `
		insert into backend.device_state_current
		  (id, device_id, online_state, mqtt_state, last_message_at)
		values ($1,$2,'online','connected',now())
	`, uuid.NewString(), deviceID)
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.admin_operation_audits where target_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_licenses where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_state_current where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	admin := New()
	if _, err := admin.RetryActivation(ctx, deviceID, g.Map{"trace_id": "trace-admin-activation-missing"}); err == nil {
		t.Fatalf("RetryActivation without reason error = nil, want error")
	}
	result, err := admin.RetryActivation(ctx, deviceID, g.Map{
		"actor_admin_id": "admin-activation",
		"reason":         "mqtt and license are now ready",
		"trace_id":       "trace-admin-activation-retry",
	})
	if err != nil {
		t.Fatalf("RetryActivation: %v", err)
	}
	if result["lifecycle_state"] != "activated" {
		t.Fatalf("result = %#v", result)
	}

	logs, err := admin.AuditLogs(ctx, g.Map{"trace_id": "trace-admin-activation-retry"})
	if err != nil {
		t.Fatalf("AuditLogs: %v", err)
	}
	items := g.NewVar(logs["items"]).Array()
	if len(items) != 1 {
		t.Fatalf("audit item count = %d, want 1: %#v", len(items), logs)
	}
	item := g.NewVar(items[0]).Map()
	if item["action"] != "device.activation.retry" || item["reason"] != "mqtt and license are now ready" {
		t.Fatalf("audit item = %#v", item)
	}
}

func TestAdminDeviceTroubleshootingCoversHardwareViews(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)

	deviceID := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status, ota_status, current_firmware_version)
		values ($1,$2,'mojing_mirror','admin-troubleshoot-v1','stable','activated','failed','1.0.0')
	`, deviceID, "tdd-admin-troubleshoot-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, _ = mojingdb.DB().Exec(ctx, `insert into backend.device_mqtt_credentials (id, device_id, provider, mqtt_device_key, mqtt_secret_ref, credential_status) values ($1,$2,'baidu-iot',$3,'secret://x','active')`, uuid.NewString(), deviceID, "tdd-admin-mqtt-"+deviceID[:8])
	_, _ = mojingdb.DB().Exec(ctx, `insert into backend.device_licenses (id, device_id, license_provider, license_status, retry_count, last_error_message) values ($1,$2,'volc_rtc','failed',2,'provider timeout')`, uuid.NewString(), deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `insert into backend.device_commands (id, command_id, device_id, source, command_name, request_params, response_payload, status, trace_id) values ($1,$2,$3,'admin','firmware_update','{}'::jsonb,'{}'::jsonb,'sent','trace-admin-troubleshoot')`, uuid.NewString(), "cmd-admin-"+deviceID[:8], deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `insert into backend.device_mqtt_inbound_events (id, mqtt_device_key, device_id, topic, message_type, processing_status, error_code, payload, result_summary) values ($1,$2,$3,'$iot/x/user/status','status','error','MQTT_INBOUND_STATUS_FAILED','{}'::jsonb,'{}'::jsonb)`, uuid.NewString(), "tdd-admin-mqtt-"+deviceID[:8], deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `insert into backend.device_rtc_rooms (id, device_id, room_id, task_id, rtc_user_id, bot_user_id, room_status, start_status) values ($1,$2,'room-admin','task-admin','user-admin','bot-admin','active','failed')`, uuid.NewString(), deviceID)
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_rtc_rooms where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_inbound_events where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_licenses where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	view, err := New().DeviceTroubleshooting(ctx, deviceID, g.Map{})
	if err != nil {
		t.Fatalf("DeviceTroubleshooting: %v", err)
	}
	for _, key := range []string{"device", "mqtt", "license", "commands", "ota", "rtc", "inbound_errors"} {
		if view[key] == nil {
			t.Fatalf("view[%s] missing: %#v", key, view)
		}
	}
	if g.NewVar(view["ota"]).Map()["status"] != "failed" {
		t.Fatalf("ota = %#v", view["ota"])
	}
}

func TestAdminDisableDeviceRequiresReasonAndWritesAudit(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	deviceID := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1,$2,'mojing_mirror','admin-disable-v1','stable','activated')
	`, deviceID, "tdd-admin-disable-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.admin_operation_audits where target_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})
	if _, err := New().DisableDevice(ctx, deviceID, g.Map{"trace_id": "trace-admin-disable-missing"}); err == nil {
		t.Fatalf("DisableDevice without reason error = nil, want error")
	}
	result, err := New().DisableDevice(ctx, deviceID, g.Map{"reason": "hardware lost", "trace_id": "trace-admin-disable"})
	if err != nil {
		t.Fatalf("DisableDevice: %v", err)
	}
	if result["lifecycle_state"] != "disabled" {
		t.Fatalf("result = %#v", result)
	}
	audit, err := mojingdb.DB().GetOne(ctx, `select action, reason from backend.admin_operation_audits where trace_id = 'trace-admin-disable' and deleted = false`)
	if err != nil {
		t.Fatalf("query audit: %v", err)
	}
	if audit["action"].String() != "device.disable" || audit["reason"].String() != "hardware lost" {
		t.Fatalf("audit = %#v", audit)
	}
}

func configureTestDB(t *testing.T, ctx context.Context) {
	t.Helper()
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

func cleanupAdminOpsTestRows(t *testing.T, ctx context.Context, prefix string) {
	t.Helper()
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.admin_operation_audits where target_id in (select id::text from backend.firmware_releases where artifact_object_key like $1)`, prefix+"%")
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.firmware_releases where artifact_object_key like $1`, prefix+"%")
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.media_assets where source_type = 'firmware_release' and object_key like $1`, prefix+"%")
}
