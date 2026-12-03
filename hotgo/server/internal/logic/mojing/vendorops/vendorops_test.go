package vendorops

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	_ "hotgo/internal/logic/mojing/device"
	firmwarelogic "hotgo/internal/logic/mojing/firmware"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
)

type fakePublisher struct{}

func (fakePublisher) Publish(context.Context, devicemqtt.Message) error { return nil }
func (fakePublisher) Check(context.Context) error                       { return nil }

type fakeFirmwareArtifactStore struct {
	objects map[string][]byte
}

func (s *fakeFirmwareArtifactStore) Put(_ context.Context, objectKey string, content []byte) error {
	s.objects[objectKey] = append([]byte(nil), content...)
	return nil
}

func (s *fakeFirmwareArtifactStore) Delete(_ context.Context, objectKey string) error {
	delete(s.objects, objectKey)
	return nil
}

func (s *fakeFirmwareArtifactStore) DownloadURL(_ context.Context, objectKey string, _ int64) (string, error) {
	return "https://firmware.example/" + objectKey, nil
}

func TestVendorTokenFetchesFactoryBootstrapWithoutAuditingSecretValue(t *testing.T) {
	ctx := context.Background()
	configureVendorTestDB(t, ctx)

	tokenID, token := uuid.NewString(), "hgv_test_"+shared.RandomToken()
	_, err := mojingdb.DB().Exec(ctx, `insert into backend.vendor_test_tokens (id,name,token_hash) values ($1,'factory bootstrap test',$2)`, tokenID, shared.HashSecret(token))
	if err != nil {
		t.Fatalf("insert token: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.admin_operation_audits where actor_admin_id=$1`, "vendor-token:"+tokenID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.vendor_test_tokens where id=$1`, tokenID)
	})

	result, err := New().FactoryBootstrap(ctx, "Bearer "+token)
	if err != nil {
		t.Fatalf("FactoryBootstrap: %v", err)
	}
	secret := shared.StringField(result, "registration_secret")
	if secret == "" {
		t.Fatal("FactoryBootstrap returned an empty registration_secret")
	}
	if shared.StringField(result, "registration_secret_version") != "mrs4" ||
		shared.StringField(result, "factory_batch_id") == "" || g.NewVar(result["factory_manufactured_at"]).Int64() <= 0 {
		t.Fatalf("signed factory metadata is incomplete: %#v", result)
	}
	if shared.StringField(result, "device_sn") != "hardware_fingerprint" || shared.StringField(result, "ap_ssid_pattern") != "MoJing_{device_sn}_AP" || shared.IntField(result, "tcp_port") != 9999 {
		t.Fatalf("result=%#v", result)
	}
	audit, err := mojingdb.DB().GetOne(ctx, `
		select action, after_summary::text as after_summary,
		       jsonb_typeof(after_summary->'factory_manufactured_at') as manufactured_at_type
		from backend.admin_operation_audits
		where actor_admin_id=$1 and action='factory.bootstrap.read'
		order by created_at desc limit 1
	`, "vendor-token:"+tokenID)
	if err != nil || audit.IsEmpty() {
		t.Fatalf("audit=%#v err=%v", audit.Map(), err)
	}
	if strings.Contains(audit["after_summary"].String(), secret) {
		t.Fatal("factory bootstrap audit leaked registration_secret")
	}
	if audit["manufactured_at_type"].String() != "number" {
		t.Fatalf("factory bootstrap audit manufactured_at type=%q, want number", audit["manufactured_at_type"].String())
	}
	if _, err := New().FactoryBootstrap(ctx, "Bearer invalid"); err == nil || !strings.Contains(err.Error(), "VENDOR_TOKEN_INVALID") {
		t.Fatalf("invalid token error=%v", err)
	}
}

func TestVendorTokenStartsSpecifiedReleaseForUnboundDeviceAndCanBeRevoked(t *testing.T) {
	ctx := context.Background()
	configureVendorTestDB(t, ctx)

	tokenID, token := uuid.NewString(), "hgv_test_"+shared.RandomToken()
	deviceID, releaseModel := uuid.NewString(), "vendor-test-"+shared.RandomToken()[:10]
	mqttKey := "vendor-test-mqtt-" + shared.RandomToken()[:12]
	_, err := mojingdb.DB().Exec(ctx, `insert into backend.vendor_test_tokens (id,name,token_hash) values ($1,'vendor test',$2)`, tokenID, shared.HashSecret(token))
	if err != nil {
		t.Fatalf("insert token: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id,device_code,device_type,hardware_model,firmware_channel,current_firmware_version,current_firmware_version_code,lifecycle_status)
		values ($1,$2,'mojing_mirror',$3,'stable','vendor-1',1,'activated')
	`, deviceID, "vendor-device-"+shared.RandomToken()[:10], releaseModel)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id,device_id,provider,mqtt_device_key,mqtt_secret_ref,credential_status)
		values ($1,$2,'baidu-iot',$3,'vendor-test-secret','active')
	`, uuid.NewString(), deviceID, mqttKey)
	if err != nil {
		t.Fatalf("insert MQTT credential: %v", err)
	}
	release, err := firmwarelogic.New().PublishRelease(ctx, g.Map{
		"hardware_model": releaseModel, "firmware_channel": "stable", "version_code": 2,
		"version_name": "vendor-2", "artifact_object_key": "vendor-test/firmware.bin",
		"file_size": 1024, "file_md5": "11111111111111111111111111111111", "set_latest": false,
	})
	if err != nil {
		t.Fatalf("publish release: %v", err)
	}
	releaseID := g.NewVar(release["release_id"]).String()
	mediaID := g.NewVar(release["artifact_media_asset_id"]).String()
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.admin_operation_audits where actor_admin_id=$1`, "vendor-token:"+tokenID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where device_id=$1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id=$1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id=$1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.firmware_releases where id=$1`, releaseID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.media_assets where id=$1`, mediaID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.vendor_test_tokens where id=$1`, tokenID)
	})

	result, err := New().StartDeviceOTA(ctx, "Bearer "+token, deviceID, releaseID, g.Map{"reason": "specified release test"})
	if err != nil {
		t.Fatalf("StartDeviceOTA: %v", err)
	}
	if result["firmware_release_id"] != releaseID || result["device_id"] != deviceID || result["version_name"] != "vendor-2" {
		t.Fatalf("result=%#v", result)
	}
	commandID := g.NewVar(result["command_id"]).String()
	record, err := mojingdb.DB().GetOne(ctx, `select source,command_name,request_params::text as request_params from backend.device_commands where command_id=$1`, commandID)
	if err != nil {
		t.Fatal(err)
	}
	if record["source"].String() != "vendor" || record["command_name"].String() != "firmware_update" || !strings.Contains(record["request_params"].String(), releaseID) {
		t.Fatalf("command=%#v", record.Map())
	}
	audit, err := mojingdb.DB().GetOne(ctx, `
		select action,after_summary->>'command_id' as command_id,after_summary->>'firmware_release_id' as release_id
		from backend.admin_operation_audits where actor_admin_id=$1 and target_id=$2
		order by created_at desc limit 1
	`, "vendor-token:"+tokenID, deviceID)
	if err != nil || audit.IsEmpty() || audit["action"].String() != "firmware.ota.vendor" || audit["command_id"].String() != commandID || audit["release_id"].String() != releaseID {
		t.Fatalf("audit=%#v err=%v", audit.Map(), err)
	}
	status, err := New().DeviceOTAStatus(ctx, "Bearer "+token, deviceID)
	if err != nil || status["last_ota_command_id"] != commandID || status["target_firmware_release_id"] != releaseID {
		t.Fatalf("status=%#v err=%v", status, err)
	}
	_, err = mojingdb.DB().Exec(ctx, `update backend.vendor_test_tokens set enabled=false,revoked_at=now() where id=$1`, tokenID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New().DeviceOTAStatus(ctx, "Bearer "+token, deviceID); err == nil || !strings.Contains(err.Error(), "VENDOR_TOKEN_INVALID") {
		t.Fatalf("revoked token error=%v", err)
	}
}

func TestVendorTokenUploadsFirmwareReleaseWithoutSettingLatestAndWritesAudit(t *testing.T) {
	ctx := context.Background()
	configureVendorTestDB(t, ctx)
	store := &fakeFirmwareArtifactStore{objects: map[string][]byte{}}
	restoreStore := firmwarelogic.SetFirmwareArtifactStoreForTest(store)
	t.Cleanup(restoreStore)

	tokenID, token := uuid.NewString(), "hgv_test_"+shared.RandomToken()
	model := "vendor-upload-" + shared.RandomToken()[:10]
	versionName := "upload-" + shared.RandomToken()[:10]
	_, err := mojingdb.DB().Exec(ctx, `insert into backend.vendor_test_tokens (id,name,token_hash) values ($1,'vendor upload test',$2)`, tokenID, shared.HashSecret(token))
	if err != nil {
		t.Fatalf("insert token: %v", err)
	}
	var releaseID, mediaID string
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.admin_operation_audits where actor_admin_id=$1`, "vendor-token:"+tokenID)
		if releaseID != "" {
			_, _ = mojingdb.DB().Exec(ctx, `delete from backend.firmware_releases where id=$1`, releaseID)
		}
		if mediaID != "" {
			_, _ = mojingdb.DB().Exec(ctx, `delete from backend.media_assets where id=$1`, mediaID)
		}
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.vendor_test_tokens where id=$1`, tokenID)
	})

	if _, err := New().PublishFirmwareRelease(ctx, "Bearer invalid", g.Map{"artifact_content": []byte("firmware")}); err == nil || !strings.Contains(err.Error(), "VENDOR_TOKEN_INVALID") {
		t.Fatalf("invalid token error=%v", err)
	}
	content := []byte("vendor-real-firmware-content")
	result, err := New().PublishFirmwareRelease(ctx, "Bearer "+token, g.Map{
		"hardware_model": model, "firmware_channel": "stable",
		"version_name": versionName, "version_code": 2001,
		"filename": "vendor-firmware.tar", "artifact_content": content,
		"release_notes": "vendor upload acceptance", "reason": "prepare two-version OTA acceptance",
		"set_latest": true, "trace_id": "trace-vendor-firmware-upload",
	})
	if err != nil {
		t.Fatalf("PublishFirmwareRelease: %v", err)
	}
	releaseID = shared.StringField(result, "release_id")
	mediaID = shared.StringField(result, "artifact_media_asset_id")
	if releaseID == "" || shared.StringField(result, "firmware_release_id") != releaseID {
		t.Fatalf("release identifiers are incomplete: %#v", result)
	}
	if g.NewVar(result["is_latest"]).Bool() {
		t.Fatalf("vendor upload must not set latest: %#v", result)
	}
	if len(store.objects) != 1 {
		t.Fatalf("stored objects=%d, want 1", len(store.objects))
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select release_status,is_latest,file_size_bytes,checksum_md5,checksum_sha256
		from backend.firmware_releases where id=$1
	`, releaseID)
	if err != nil || record.IsEmpty() {
		t.Fatalf("release=%#v err=%v", record.Map(), err)
	}
	if record["release_status"].String() != "released" || record["is_latest"].Bool() || record["file_size_bytes"].Int64() != int64(len(content)) || len(record["checksum_md5"].String()) != 32 || len(record["checksum_sha256"].String()) != 64 {
		t.Fatalf("release=%#v", record.Map())
	}
	audit, err := mojingdb.DB().GetOne(ctx, `
		select action,target_type,target_id,reason,trace_id,after_summary->>'firmware_release_id' as release_id
		from backend.admin_operation_audits
		where actor_admin_id=$1 and action='firmware.release.publish.vendor'
		order by created_at desc limit 1
	`, "vendor-token:"+tokenID)
	if err != nil || audit.IsEmpty() || audit["target_type"].String() != "firmware_release" || audit["target_id"].String() != releaseID || audit["release_id"].String() != releaseID || audit["reason"].String() != "prepare two-version OTA acceptance" || audit["trace_id"].String() != "trace-vendor-firmware-upload" {
		t.Fatalf("audit=%#v err=%v", audit.Map(), err)
	}
}

func configureVendorTestDB(t *testing.T, ctx context.Context) {
	t.Helper()
	restore := devicemqtt.SetPublisherForTest(fakePublisher{})
	t.Cleanup(restore)
	if os.Getenv("GF_GCFG_PATH") == "" {
		os.Setenv("GF_GCFG_PATH", findConfigPath(t))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		os.Setenv("GF_GCFG_FILE", "config.yaml")
	}
	if err := mojingdb.Configure(ctx); err != nil {
		t.Fatalf("configure DB: %v", err)
	}
	if err := mojingdb.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
}

func findConfigPath(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		candidate := filepath.Join(dir, "manifest", "config", "config.yaml")
		if _, err := os.Stat(candidate); err == nil {
			return filepath.Dir(candidate)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("config.yaml not found from %s", dir)
		}
		dir = parent
	}
}
