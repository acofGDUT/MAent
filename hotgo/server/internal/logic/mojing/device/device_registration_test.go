package device

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/factoryidentity"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func TestRegisterDeviceRejectsInvalidRegistrationSecret(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restorePolicy()

	deviceCode := "tdd-reg-secret-" + uuid.NewString()
	_, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          deviceCode,
		"registration_secret":  "wrong-secret",
		"hardware_fingerprint": "fingerprint-" + deviceCode,
	})
	if err == nil {
		t.Fatalf("RegisterDevice succeeded with an invalid registration secret")
	}
	if code := gerror.Code(err).Message(); code != "Invalid Parameter" && !strings.Contains(err.Error(), "DEVICE_REGISTER_SECRET_INVALID") {
		t.Fatalf("error = %v, want DEVICE_REGISTER_SECRET_INVALID", err)
	}
	count, err := mojingdb.DB().GetValue(ctx, `select count(*) from backend.devices where device_code = $1`, deviceCode)
	if err != nil {
		t.Fatalf("count devices: %v", err)
	}
	if count.Int() != 0 {
		t.Fatalf("created %d devices for invalid registration secret", count.Int())
	}
}

func TestSignedRegistrationPolicyKeepsOnlyConfiguredLegacyFallback(t *testing.T) {
	signingKey := strings.Repeat("mojing-factory-signing-key-", 2)
	policy := RegistrationPolicy{
		Enabled:                 true,
		RegistrationSecret:      "legacy-device-secret",
		RegistrationSigningKey:  signingKey,
		FactoryBatchID:          "MJ-20260714-CURRENT",
		FactoryManufacturedAtMS: 1783992600000,
	}
	claims, err := validateRegistrationRequest(context.Background(), g.Map{"registration_secret": "legacy-device-secret"}, policy)
	if err != nil || claims.Version != 0 {
		t.Fatalf("configured legacy fallback claims=%#v err=%v", claims, err)
	}
	oldBatchSecret, _, err := factoryidentity.IssueRegistrationSecret(signingKey, "MJ-20260701-OLD", 1782869400000)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validateRegistrationRequest(context.Background(), g.Map{"registration_secret": oldBatchSecret}, policy); err == nil || !strings.Contains(err.Error(), "DEVICE_REGISTER_SECRET_INVALID") {
		t.Fatalf("old signed batch error=%v", err)
	}
}

func TestRegisterDeviceStoresDeviceSNAndSignedFactoryClaims(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	signingKey := strings.Repeat("mojing-factory-signing-key-", 2)
	batchID := "MJ-20260714-TDD"
	manufacturedAtMS := int64(1783992600000)
	secret, _, err := factoryidentity.IssueRegistrationSecret(signingKey, batchID, manufacturedAtMS)
	if err != nil {
		t.Fatal(err)
	}
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:                 true,
		RegistrationSigningKey:  signingKey,
		FactoryBatchID:          batchID,
		FactoryManufacturedAtMS: manufacturedAtMS,
		CodePrefix:              "TDD",
		CodeLength:              8,
	})
	defer restorePolicy()
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{result: BaiduProvisionResult{
		Provider: "baidu-iot", IoTCoreID: "core-signed", Region: "gz",
		MQTTDeviceKey: "mqtt-signed-" + uuid.NewString(), MQTTDeviceSecret: "mqtt-secret",
		MQTTSecretRef: "secret://mqtt/signed", BrokerHost: "mqtt.example.test", BrokerPort: 1884,
	}})
	defer restoreProvisioner()

	deviceSN := "MJTDD" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:16]
	result, err := New().RegisterDevice(ctx, g.Map{
		"device_sn": deviceSN, "hardware_fingerprint": "signed-fingerprint-" + uuid.NewString(),
		"hardware_public_key": "signed-public-key", "registration_secret": secret,
	})
	if err != nil {
		t.Fatalf("RegisterDevice: %v", err)
	}
	deviceID := g.NewVar(result["device_id"]).String()
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	if result["device_sn"] != deviceSN {
		t.Fatalf("device_sn = %#v", result["device_sn"])
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select device_sn, factory_batch_id, factory_manufactured_at, registration_secret_version, registration_secret
		from backend.devices where id=$1
	`, deviceID)
	if err != nil {
		t.Fatal(err)
	}
	if record["device_sn"].String() != deviceSN || record["factory_batch_id"].String() != batchID ||
		record["registration_secret_version"].String() != "mrs4" || record["registration_secret"].String() != secret ||
		record["factory_manufactured_at"].IsNil() {
		t.Fatalf("stored factory identity = %#v", record.Map())
	}
}

func TestRegisterDeviceRequiresHardwareFingerprint(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restorePolicy()

	deviceCode := "tdd-reg-no-fingerprint-" + uuid.NewString()
	_, err := New().RegisterDevice(ctx, g.Map{
		"device_code":         deviceCode,
		"registration_secret": "valid-registration-secret",
	})
	if err == nil || !strings.Contains(err.Error(), "DEVICE_HARDWARE_FINGERPRINT_REQUIRED") {
		t.Fatalf("RegisterDevice error = %v, want DEVICE_HARDWARE_FINGERPRINT_REQUIRED", err)
	}
	count, err := mojingdb.DB().GetValue(ctx, `select count(*) from backend.devices where device_code = $1`, deviceCode)
	if err != nil {
		t.Fatalf("count devices: %v", err)
	}
	if count.Int() != 0 {
		t.Fatalf("created %d devices without hardware fingerprint", count.Int())
	}
}

func TestRegisterDeviceIsIdempotentByHardwareFingerprint(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restorePolicy()
	mqttKey := "mqtt-key-idempotent-" + uuid.NewString()
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{
		result: BaiduProvisionResult{
			Provider:         "baidu-iot",
			IoTCoreID:        "core-provider",
			Region:           "gz",
			MQTTDeviceKey:    mqttKey,
			MQTTDeviceSecret: "mqtt-secret-idempotent",
			MQTTSecretRef:    "secret://mqtt/idempotent",
			BrokerHost:       "mqtt.example.test",
			BrokerPort:       1884,
			UseTLS:           true,
		},
	})
	defer restoreProvisioner()

	fingerprint := "  HW-FP-IDEMPOTENT-" + uuid.NewString() + "  "
	first, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          "tdd-reg-first-" + uuid.NewString(),
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": fingerprint,
		"hardware_public_key":  "public-key-first",
	})
	if err != nil {
		t.Fatalf("first RegisterDevice: %v", err)
	}
	second, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          "tdd-reg-second-" + uuid.NewString(),
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": strings.ToLower(strings.TrimSpace(fingerprint)),
		"hardware_public_key":  "public-key-first",
	})
	if err != nil {
		t.Fatalf("second RegisterDevice: %v", err)
	}
	if second["device_id"] != first["device_id"] {
		t.Fatalf("device_id = %v, want idempotent %v", second["device_id"], first["device_id"])
	}
	if second["device_code"] != first["device_code"] {
		t.Fatalf("device_code = %v, want original %v", second["device_code"], first["device_code"])
	}

	deviceID := g.NewVar(first["device_id"]).String()
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	count, err := mojingdb.DB().GetValue(ctx, `
		select count(*) from backend.devices
		where hardware_fingerprint_hash = (
		  select hardware_fingerprint_hash from backend.devices where id = $1
		)
	`, deviceID)
	if err != nil {
		t.Fatalf("count devices by fingerprint hash: %v", err)
	}
	if count.Int() != 1 {
		t.Fatalf("created %d devices for the same hardware fingerprint", count.Int())
	}
}

func TestRegisterDeviceRejectsChangedHardwarePublicKey(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{Enabled: true, RegistrationSecret: "valid-registration-secret"})
	defer restorePolicy()
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{result: BaiduProvisionResult{
		Provider: "baidu-iot", IoTCoreID: "core-provider", Region: "gz", MQTTDeviceKey: "mqtt-public-key",
		MQTTDeviceSecret: "mqtt-secret", MQTTSecretRef: "secret://mqtt/public-key",
	}})
	defer restoreProvisioner()

	fingerprint := "public-key-fingerprint-" + uuid.NewString()
	first, err := New().RegisterDevice(ctx, g.Map{
		"device_code": "tdd-public-key-" + uuid.NewString(), "registration_secret": "valid-registration-secret",
		"hardware_fingerprint": fingerprint, "hardware_public_key": "stable-public-key",
	})
	if err != nil {
		t.Fatalf("first RegisterDevice: %v", err)
	}
	deviceID := g.NewVar(first["device_id"]).String()
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	_, err = New().RegisterDevice(ctx, g.Map{
		"device_code": "tdd-public-key-retry-" + uuid.NewString(), "registration_secret": "valid-registration-secret",
		"hardware_fingerprint": fingerprint, "hardware_public_key": "attacker-public-key",
	})
	if err == nil || !strings.Contains(err.Error(), "DEVICE_HARDWARE_PUBLIC_KEY_MISMATCH") {
		t.Fatalf("changed public key error = %v", err)
	}
	_, err = New().RegisterDevice(ctx, g.Map{
		"device_code": "tdd-public-key-missing-" + uuid.NewString(), "registration_secret": "valid-registration-secret",
		"hardware_fingerprint": fingerprint,
	})
	if err == nil || !strings.Contains(err.Error(), "DEVICE_HARDWARE_PUBLIC_KEY_REQUIRED") {
		t.Fatalf("missing stable public key error = %v", err)
	}
}

func TestRegisterDeviceUsesBaiduProvisionerWhenMQTTCredentialNotProvided(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restorePolicy()
	provisioner := &recordingBaiduProvisioner{
		result: BaiduProvisionResult{
			Provider:         "baidu-iot",
			IoTCoreID:        "core-provider",
			Region:           "gz",
			MQTTDeviceKey:    "mqtt-key-provider",
			MQTTDeviceSecret: "mqtt-secret-one-time",
			MQTTSecretRef:    "secret://mqtt/provider",
			AuthAlgorithm:    "SHA256",
			BrokerHost:       "mqtt.provider.example",
			BrokerPort:       8883,
			UseTLS:           true,
		},
	}
	restoreProvisioner := SetBaiduProvisionerForTest(provisioner)
	defer restoreProvisioner()

	result, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          "tdd-reg-provider-" + uuid.NewString(),
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": "provider-fingerprint-" + uuid.NewString(),
		"hardware_public_key":  "provider-public-key",
	})
	if err != nil {
		t.Fatalf("RegisterDevice: %v", err)
	}
	deviceID := g.NewVar(result["device_id"]).String()
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	if provisioner.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", provisioner.calls)
	}
	mqtt := g.NewVar(result["mqtt"]).Map()
	if mqtt["device_key"] != "mqtt-key-provider" {
		t.Fatalf("mqtt.device_key = %#v", mqtt["device_key"])
	}
	if mqtt["device_secret"] != "mqtt-secret-one-time" {
		t.Fatalf("mqtt.device_secret = %#v", mqtt["device_secret"])
	}
	if mqtt["iotcore_id"] != "core-provider" || mqtt["auth_algorithm"] != "SHA256" {
		t.Fatalf("mqtt auth contract = %#v", mqtt)
	}
	if _, ok := mqtt["secret_ref"]; ok {
		t.Fatalf("registration response leaked internal secret_ref: %#v", mqtt)
	}
	deviceAuth := g.NewVar(result["device_auth"]).Map()
	token := g.NewVar(deviceAuth["device_token"]).String()
	if token == "" {
		t.Fatalf("registration did not return a device token")
	}
	auth, err := New().AuthenticateDevice(ctx, g.Map{"device_code": result["device_code"]}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("AuthenticateDevice with registration token: %v", err)
	}
	if auth.DeviceID != deviceID {
		t.Fatalf("auth device id = %s, want %s", auth.DeviceID, deviceID)
	}

	record, err := mojingdb.DB().GetOne(ctx, `
		select provider, provider_instance_id, region, mqtt_device_key, mqtt_secret_ref, broker_host, broker_port
		from backend.device_mqtt_credentials
		where device_id = $1 and credential_status = 'active' and deleted = false
	`, deviceID)
	if err != nil {
		t.Fatalf("query mqtt credential: %v", err)
	}
	if record.IsEmpty() {
		t.Fatalf("mqtt credential was not saved")
	}
	if record["mqtt_device_key"].String() != "mqtt-key-provider" || record["mqtt_secret_ref"].String() != "secret://mqtt/provider" {
		t.Fatalf("saved credential = %#v", record.Map())
	}
	if record["provider_instance_id"].String() != "core-provider" {
		t.Fatalf("saved provider instance = %#v", record.Map())
	}
}

func TestRegisterDeviceRecordsProviderFailureWithoutActivating(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restorePolicy()
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{err: errors.New("provider timeout")})
	defer restoreProvisioner()

	deviceCode := "tdd-reg-provider-fail-" + uuid.NewString()
	_, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          deviceCode,
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": "provider-failure-" + uuid.NewString(),
	})
	if err == nil || !strings.Contains(err.Error(), "BAIDU_IOT_PROVISION_FAILED") {
		t.Fatalf("RegisterDevice error = %v, want BAIDU_IOT_PROVISION_FAILED", err)
	}

	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id, lifecycle_status, last_registration_error_code, last_registration_error_message
		from backend.devices
		where device_code = $1 and deleted = false
	`, deviceCode)
	if err != nil {
		t.Fatalf("query device: %v", err)
	}
	if record.IsEmpty() {
		t.Fatalf("provider failure should leave a provisioning device record for retry")
	}
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, record["id"].String()) })
	if record["lifecycle_status"].String() != "provisioning" {
		t.Fatalf("provider failure lifecycle = %q, want provisioning", record["lifecycle_status"].String())
	}
	if record["last_registration_error_code"].String() != "BAIDU_IOT_PROVISION_FAILED" {
		t.Fatalf("last_registration_error_code = %q", record["last_registration_error_code"].String())
	}
}

type fakeBaiduProvisioner struct {
	result BaiduProvisionResult
	err    error
}

func (p fakeBaiduProvisioner) ProvisionDevice(ctx context.Context, in BaiduProvisionInput) (BaiduProvisionResult, error) {
	return p.result, p.err
}

type recordingBaiduProvisioner struct {
	result BaiduProvisionResult
	calls  int
	lastIn BaiduProvisionInput
}

func (p *recordingBaiduProvisioner) ProvisionDevice(ctx context.Context, in BaiduProvisionInput) (BaiduProvisionResult, error) {
	p.calls++
	p.lastIn = in
	return p.result, nil
}

func configureDeviceTestDB(t *testing.T, ctx context.Context) {
	t.Helper()
	if os.Getenv("GF_GCFG_PATH") == "" {
		os.Setenv("GF_GCFG_PATH", findDeviceConfigPath(t))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		os.Setenv("GF_GCFG_FILE", "config.yaml")
	}
	if err := mojingdb.Configure(ctx); err != nil {
		t.Fatalf("configure Mojing DB: %v", err)
	}
	if err := mojingdb.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure Mojing DB schema: %v", err)
	}
}

func findDeviceConfigPath(t *testing.T) string {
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

func cleanupDeviceRegistrationTestRows(ctx context.Context, deviceID string) {
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_rtc_callback_events where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_rtc_rooms where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_pairing_sessions where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_tokens where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.user_device_bindings where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_state_current where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_licenses where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
}
