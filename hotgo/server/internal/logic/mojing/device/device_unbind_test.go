package device

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/service"
)

func TestUnbindRevokesRuntimeIdentityAndAllowsFreshOwnerLifecycle(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restoreRegistrationPolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled: true, RegistrationSecret: "transfer-registration-secret", CodePrefix: "TDD", CodeLength: 8,
	})
	defer restoreRegistrationPolicy()
	restoreActivationPolicy := SetActivationPolicyForTest(ActivationPolicy{
		RequireMQTT: true, RequireLicense: true, RequireReachable: true, LicenseProvider: "volc_rtc",
	})
	defer restoreActivationPolicy()

	oldUserID, oldAppToken := createAppUserForBindTest(t, ctx)
	newUserID, newAppToken := createAppUserForBindTest(t, ctx)
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	fingerprint := "transfer-fingerprint-" + uuid.NewString()
	publicKey := "transfer-stable-public-key"
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set hardware_fingerprint_hint=$2,hardware_fingerprint_hash=$3,hardware_public_key=$4
		where id=$1
	`, deviceID, fingerprint, shared.HashSecret(fingerprint), publicKey); err != nil {
		t.Fatalf("prepare stable device identity: %v", err)
	}
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "old-owner"}, service.MojingRequestContext{Authorization: "Bearer " + oldAppToken}); err != nil {
		t.Fatalf("bind old owner: %v", err)
	}
	if _, err := New().RegisterDevice(ctx, g.Map{
		"hardware_fingerprint": fingerprint, "hardware_public_key": publicKey, "registration_secret": "transfer-registration-secret",
	}); err == nil {
		t.Fatalf("actively bound device was allowed to register into another flow")
	}
	firstDeviceToken, err := New().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		t.Fatalf("issue first device token: %v", err)
	}
	if _, err := New().IssueDeviceToken(ctx, deviceID); err != nil {
		t.Fatalf("issue second device token: %v", err)
	}
	setDeviceOnlineForBindTest(t, ctx, deviceID)

	mqttKey, err := mojingdb.DB().GetValue(ctx, `select mqtt_device_key from backend.device_mqtt_credentials where device_id=$1 and credential_status='active'`, deviceID)
	if err != nil {
		t.Fatalf("query MQTT key: %v", err)
	}
	restorePublisher := devicemqtt.SetPublisherForTest(&unbindAckPublisher{mqttKey: mqttKey.String()})
	defer restorePublisher()
	revoker := &recordingBaiduRevoker{}
	restoreRevoker := SetBaiduDeviceRevokerForTest(revoker)
	defer restoreRevoker()

	result, err := New().UnbindDevice(ctx, deviceID, service.MojingRequestContext{Authorization: "Bearer " + oldAppToken, TraceID: "trace-transfer-unbind"})
	if err != nil {
		t.Fatalf("UnbindDevice: %v", err)
	}
	if result["bound"] != false || result["hardware_cleanup_status"] != "ack_success" || result["mqtt_provider_revoked"] != true {
		t.Fatalf("unbind result = %#v", result)
	}
	assertHardwareCleanupStatus(t, ctx, deviceID, "completed")
	if revoker.CallCount() != 1 || revoker.Last().MQTTDeviceKey != mqttKey.String() {
		t.Fatalf("revoker calls=%d input=%#v", revoker.CallCount(), revoker.Last())
	}
	assertUnboundRuntimeState(t, ctx, deviceID, oldUserID)
	oldToken := g.NewVar(firstDeviceToken["device_token"]).String()
	if _, err := New().AuthenticateDevice(ctx, g.Map{"device_id": deviceID}, service.MojingRequestContext{Authorization: "Bearer " + oldToken}); err == nil {
		t.Fatalf("old device token remained valid after unbind")
	}
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "must-reregister"}, service.MojingRequestContext{Authorization: "Bearer " + newAppToken}); err == nil {
		t.Fatalf("new owner bound without fresh registration")
	}

	pairing, err := New().CreatePairingSession(ctx, g.Map{"device_hint": "transfer-test"}, service.MojingRequestContext{Authorization: "Bearer " + newAppToken})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	newMQTTKey := "transfer-mqtt-" + deviceID[:8]
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{result: BaiduProvisionResult{
		Provider: "baidu-iot", IoTCoreID: "core-transfer", Region: "gz", MQTTDeviceKey: newMQTTKey,
		MQTTDeviceSecret: "new-one-time-secret", MQTTSecretRef: "secret://mqtt/transfer", BrokerHost: "mqtt.transfer.test", BrokerPort: 1884, UseTLS: true,
	}})
	defer restoreProvisioner()
	registered, err := New().RegisterDevice(ctx, g.Map{
		"hardware_fingerprint": fingerprint, "hardware_public_key": publicKey,
		"registration_secret": "transfer-registration-secret",
		"pairing_session_id":  pairing["pairing_session_id"], "pairing_token": pairing["pairing_token"],
		"device_type": "mojing_mirror", "firmware_version": "transfer-test-1.0.0",
	})
	if err != nil {
		t.Fatalf("RegisterDevice for new owner: %v", err)
	}
	if registered["device_id"] != deviceID {
		t.Fatalf("fresh registration device_id=%v, want stable %s", registered["device_id"], deviceID)
	}
	if _, err := New().MQTTPresence(ctx, g.Map{"mqtt_device_key": newMQTTKey, "online_state": "online", "mqtt_state": "connected"}, service.MojingRequestContext{}); err != nil {
		t.Fatalf("new MQTT online: %v", err)
	}
	if _, err := New().ActivateDevice(ctx, deviceID); err != nil {
		t.Fatalf("reactivate transferred device: %v", err)
	}
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "new-owner"}, service.MojingRequestContext{Authorization: "Bearer " + newAppToken}); err != nil {
		t.Fatalf("bind new owner: %v", err)
	}
	owner, err := New().ActiveBindingOwner(ctx, deviceID)
	if err != nil || owner != newUserID {
		t.Fatalf("new owner=%s err=%v, want %s", owner, err, newUserID)
	}
}

func TestUnbindTimeoutStillRevokesCloudRuntimeIdentity(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	userID, appToken := createAppUserForBindTest(t, ctx)
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "timeout-owner"}, service.MojingRequestContext{Authorization: "Bearer " + appToken}); err != nil {
		t.Fatalf("bind owner: %v", err)
	}
	if _, err := New().IssueDeviceToken(ctx, deviceID); err != nil {
		t.Fatalf("issue token: %v", err)
	}
	setDeviceOnlineForBindTest(t, ctx, deviceID)
	mqttKey, err := mojingdb.DB().GetValue(ctx, `select mqtt_device_key from backend.device_mqtt_credentials where device_id=$1 and credential_status='active'`, deviceID)
	if err != nil {
		t.Fatalf("query MQTT key: %v", err)
	}
	restorePublisher := devicemqtt.SetPublisherForTest(&silentUnbindPublisher{})
	defer restorePublisher()
	revoker := &recordingBaiduRevoker{}
	restoreRevoker := SetBaiduDeviceRevokerForTest(revoker)
	defer restoreRevoker()
	previousTimeout := deviceUnbindTimeout
	deviceUnbindTimeout = 25 * time.Millisecond
	defer func() { deviceUnbindTimeout = previousTimeout }()

	result, err := New().UnbindDevice(ctx, deviceID, service.MojingRequestContext{Authorization: "Bearer " + appToken})
	if err != nil {
		t.Fatalf("UnbindDevice: %v", err)
	}
	if result["hardware_cleanup_status"] != "pending" || revoker.CallCount() != 1 || revoker.Last().MQTTDeviceKey != mqttKey.String() {
		t.Fatalf("result=%#v revoker=%#v", result, revoker.Last())
	}
	assertUnboundRuntimeState(t, ctx, deviceID, userID)
	assertHardwareCleanupStatus(t, ctx, deviceID, "pending")
}

func TestUnbindRejectsNonOwnerAndLeavesHardwareCleanupIdle(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	ownerID, ownerToken := createAppUserForBindTest(t, ctx)
	_, otherToken := createAppUserForBindTest(t, ctx)
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "owner"}, service.MojingRequestContext{Authorization: "Bearer " + ownerToken}); err != nil {
		t.Fatalf("bind owner: %v", err)
	}
	publisher := &countingDevicePublisher{}
	restorePublisher := devicemqtt.SetPublisherForTest(publisher)
	defer restorePublisher()
	revoker := &recordingBaiduRevoker{}
	restoreRevoker := SetBaiduDeviceRevokerForTest(revoker)
	defer restoreRevoker()

	_, err := New().UnbindDevice(ctx, deviceID, service.MojingRequestContext{Authorization: "Bearer " + otherToken})
	if err == nil || !strings.Contains(err.Error(), "DEVICE_NOT_BOUND") {
		t.Fatalf("non-owner unbind error = %v", err)
	}
	if userUnbindPublishCount(publisher) != 0 {
		t.Fatalf("published user_unbind for non-owner: %#v", publisher.messages)
	}
	if revoker.CallCount() != 0 {
		t.Fatalf("revoked MQTT for non-owner: %#v", revoker.Last())
	}
	owner, err := New().ActiveBindingOwner(ctx, deviceID)
	if err != nil || owner != ownerID {
		t.Fatalf("owner=%s err=%v, want %s", owner, err, ownerID)
	}
	assertHardwareCleanupStatus(t, ctx, deviceID, "idle")
}

func TestForceUnbindTimeoutMarksHardwareCleanupPending(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	userID, appToken := createAppUserForBindTest(t, ctx)
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "force-owner"}, service.MojingRequestContext{Authorization: "Bearer " + appToken}); err != nil {
		t.Fatalf("bind owner: %v", err)
	}
	if _, err := New().IssueDeviceToken(ctx, deviceID); err != nil {
		t.Fatalf("issue token: %v", err)
	}
	setDeviceOnlineForBindTest(t, ctx, deviceID)
	restorePublisher := devicemqtt.SetPublisherForTest(&silentUnbindPublisher{})
	defer restorePublisher()
	restoreRevoker := SetBaiduDeviceRevokerForTest(&recordingBaiduRevoker{})
	defer restoreRevoker()
	previousTimeout := deviceUnbindTimeout
	deviceUnbindTimeout = 25 * time.Millisecond
	defer func() { deviceUnbindTimeout = previousTimeout }()

	result, err := New().ForceUnbindDevice(ctx, deviceID, "admin_force_unbind", "trace-force-timeout")
	if err != nil {
		t.Fatalf("ForceUnbindDevice: %v", err)
	}
	if result["bound"] != false || result["hardware_cleanup_status"] != "pending" {
		t.Fatalf("result=%#v", result)
	}
	assertUnboundRuntimeState(t, ctx, deviceID, userID)
	assertHardwareCleanupStatus(t, ctx, deviceID, "pending")
}

func TestMQTTPresenceResendsUserUnbindWhileHardwareCleanupPending(t *testing.T) {
	ctx := context.Background()
	deviceID, mqttKey := timeoutUnbindLeavingPendingCleanup(t, ctx)
	publisher := &countingDevicePublisher{}
	restorePublisher := devicemqtt.SetPublisherForTest(publisher)
	defer restorePublisher()

	if _, err := New().MQTTPresence(ctx, g.Map{
		"mqtt_device_key": mqttKey, "online_state": "online", "mqtt_state": "connected",
	}, service.MojingRequestContext{}); err != nil {
		t.Fatalf("MQTTPresence: %v", err)
	}
	if userUnbindPublishCount(publisher) != 1 {
		t.Fatalf("resent user_unbind=%d, want 1; messages=%#v", userUnbindPublishCount(publisher), publisher.messages)
	}
	assertHardwareCleanupStatus(t, ctx, deviceID, "pending")
}

func TestMQTTStateResendsUserUnbindWhileHardwareCleanupPending(t *testing.T) {
	ctx := context.Background()
	deviceID, mqttKey := timeoutUnbindLeavingPendingCleanup(t, ctx)
	publisher := &countingDevicePublisher{}
	restorePublisher := devicemqtt.SetPublisherForTest(publisher)
	defer restorePublisher()

	if _, err := New().MQTTState(ctx, g.Map{
		"mqtt_device_key": mqttKey, "online_state": "online", "mqtt_state": "connected",
	}, service.MojingRequestContext{}); err != nil {
		t.Fatalf("MQTTState: %v", err)
	}
	if userUnbindPublishCount(publisher) != 1 {
		t.Fatalf("resent user_unbind=%d, want 1; messages=%#v", userUnbindPublishCount(publisher), publisher.messages)
	}
	assertHardwareCleanupStatus(t, ctx, deviceID, "pending")
}

func TestLateUserUnbindAckMarksHardwareCleanupCompleted(t *testing.T) {
	ctx := context.Background()
	deviceID, mqttKey, commandID := timeoutUnbindLeavingPendingCleanupWithCommand(t, ctx)

	if _, err := New().MQTTCommandResponse(ctx, g.Map{
		"mqtt_device_key": mqttKey, "command_id": commandID, "command": "user_unbind", "status": "success",
		"message": "late_user_unbind", "result": g.Map{"factory_identity_retained": true}, "timestamp": time.Now().UnixMilli(),
	}, service.MojingRequestContext{TraceID: "trace-late-unbind-ack"}); err != nil {
		t.Fatalf("MQTTCommandResponse: %v", err)
	}
	assertHardwareCleanupStatus(t, ctx, deviceID, "completed")
}

func TestRegisterDeviceMarksPendingHardwareCleanupCompleted(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restoreRegistrationPolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled: true, RegistrationSecret: "pending-cleanup-secret", CodePrefix: "CLN", CodeLength: 8,
	})
	defer restoreRegistrationPolicy()
	_, appToken := createAppUserForBindTest(t, ctx)
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	fingerprint := "pending-cleanup-fp-" + uuid.NewString()
	publicKey := "pending-cleanup-public-key"
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set hardware_fingerprint_hint=$2,hardware_fingerprint_hash=$3,hardware_public_key=$4
		where id=$1
	`, deviceID, fingerprint, shared.HashSecret(fingerprint), publicKey); err != nil {
		t.Fatalf("prepare device identity: %v", err)
	}
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "pending-owner"}, service.MojingRequestContext{Authorization: "Bearer " + appToken}); err != nil {
		t.Fatalf("bind owner: %v", err)
	}
	if _, err := New().IssueDeviceToken(ctx, deviceID); err != nil {
		t.Fatalf("issue token: %v", err)
	}
	setDeviceOnlineForBindTest(t, ctx, deviceID)
	restorePublisher := devicemqtt.SetPublisherForTest(&silentUnbindPublisher{})
	defer restorePublisher()
	restoreRevoker := SetBaiduDeviceRevokerForTest(&recordingBaiduRevoker{})
	defer restoreRevoker()
	previousTimeout := deviceUnbindTimeout
	deviceUnbindTimeout = 25 * time.Millisecond
	defer func() { deviceUnbindTimeout = previousTimeout }()
	if _, err := New().UnbindDevice(ctx, deviceID, service.MojingRequestContext{Authorization: "Bearer " + appToken}); err != nil {
		t.Fatalf("UnbindDevice: %v", err)
	}
	assertHardwareCleanupStatus(t, ctx, deviceID, "pending")

	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{result: BaiduProvisionResult{
		Provider: "baidu-iot", IoTCoreID: "core-cleanup", Region: "gz", MQTTDeviceKey: "cleanup-mqtt-" + deviceID[:8],
		MQTTDeviceSecret: "cleanup-secret", MQTTSecretRef: "secret://mqtt/cleanup", BrokerHost: "mqtt.cleanup.test", BrokerPort: 1884, UseTLS: true,
	}})
	defer restoreProvisioner()
	if _, err := New().RegisterDevice(ctx, g.Map{
		"hardware_fingerprint": fingerprint, "hardware_public_key": publicKey,
		"registration_secret": "pending-cleanup-secret",
	}); err != nil {
		t.Fatalf("RegisterDevice: %v", err)
	}
	assertHardwareCleanupStatus(t, ctx, deviceID, "completed")
}

func timeoutUnbindLeavingPendingCleanup(t *testing.T, ctx context.Context) (deviceID, mqttKey string) {
	t.Helper()
	deviceID, mqttKey, _ = timeoutUnbindLeavingPendingCleanupWithCommand(t, ctx)
	return deviceID, mqttKey
}

func timeoutUnbindLeavingPendingCleanupWithCommand(t *testing.T, ctx context.Context) (deviceID, mqttKey, commandID string) {
	t.Helper()
	configureDeviceTestDB(t, ctx)
	_, appToken := createAppUserForBindTest(t, ctx)
	deviceID = insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "pending-owner"}, service.MojingRequestContext{Authorization: "Bearer " + appToken}); err != nil {
		t.Fatalf("bind owner: %v", err)
	}
	if _, err := New().IssueDeviceToken(ctx, deviceID); err != nil {
		t.Fatalf("issue token: %v", err)
	}
	setDeviceOnlineForBindTest(t, ctx, deviceID)
	key, err := mojingdb.DB().GetValue(ctx, `select mqtt_device_key from backend.device_mqtt_credentials where device_id=$1 and credential_status='active'`, deviceID)
	if err != nil {
		t.Fatalf("query MQTT key: %v", err)
	}
	mqttKey = key.String()
	restorePublisher := devicemqtt.SetPublisherForTest(&silentUnbindPublisher{})
	t.Cleanup(restorePublisher)
	restoreRevoker := SetBaiduDeviceRevokerForTest(&recordingBaiduRevoker{})
	t.Cleanup(restoreRevoker)
	previousTimeout := deviceUnbindTimeout
	deviceUnbindTimeout = 25 * time.Millisecond
	t.Cleanup(func() { deviceUnbindTimeout = previousTimeout })
	result, err := New().UnbindDevice(ctx, deviceID, service.MojingRequestContext{Authorization: "Bearer " + appToken})
	if err != nil {
		t.Fatalf("UnbindDevice: %v", err)
	}
	commandID = g.NewVar(result["unbind_command_id"]).String()
	assertHardwareCleanupStatus(t, ctx, deviceID, "pending")
	return deviceID, mqttKey, commandID
}

func userUnbindPublishCount(p *countingDevicePublisher) int {
	n := 0
	for _, message := range p.messages {
		if g.NewVar(message.Payload["cmd"]).String() == "user_unbind" {
			n++
		}
	}
	return n
}

type unbindAckPublisher struct {
	mqttKey string
}

func (p *unbindAckPublisher) Publish(_ context.Context, message devicemqtt.Message) error {
	commandID := g.NewVar(message.Payload["command_id"]).String()
	command := g.NewVar(message.Payload["cmd"]).String()
	if command != "user_unbind" {
		return nil
	}
	go func() {
		time.Sleep(25 * time.Millisecond)
		_, _ = New().MQTTCommandResponse(context.Background(), g.Map{
			"mqtt_device_key": p.mqttKey, "command_id": commandID, "command": command, "status": "success",
			"message": "user_unbind_completed", "result": g.Map{"factory_identity_retained": true}, "timestamp": time.Now().UnixMilli(),
		}, service.MojingRequestContext{TraceID: "trace-device-unbind-ack"})
	}()
	return nil
}

func (p *unbindAckPublisher) Check(context.Context) error { return nil }

type silentUnbindPublisher struct{}

func (p *silentUnbindPublisher) Publish(context.Context, devicemqtt.Message) error { return nil }
func (p *silentUnbindPublisher) Check(context.Context) error                       { return nil }

type recordingBaiduRevoker struct {
	mu     sync.Mutex
	inputs []BaiduRevokeInput
}

func (r *recordingBaiduRevoker) RevokeDevice(_ context.Context, input BaiduRevokeInput) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.inputs = append(r.inputs, input)
	return nil
}

func (r *recordingBaiduRevoker) CallCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.inputs)
}

func (r *recordingBaiduRevoker) Last() BaiduRevokeInput {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.inputs) == 0 {
		return BaiduRevokeInput{}
	}
	return r.inputs[len(r.inputs)-1]
}

func assertUnboundRuntimeState(t *testing.T, ctx context.Context, deviceID, oldUserID string) {
	t.Helper()
	row, err := mojingdb.DB().GetOne(ctx, `
		select
		  (select status from backend.user_device_bindings where device_id=$1 and user_id=$2 order by created_at desc limit 1) as binding_status,
		  (select count(*) from backend.device_tokens where device_id=$1 and revoked_at is null and deleted=false) as active_tokens,
		  (select count(*) from backend.device_mqtt_credentials where device_id=$1 and credential_status='active' and deleted=false) as active_mqtt,
		  (select online_state from backend.device_state_current where device_id=$1 and deleted=false) as online_state,
		  (select mqtt_state from backend.device_state_current where device_id=$1 and deleted=false) as mqtt_state
	`, deviceID, oldUserID)
	if err != nil {
		t.Fatalf("query unbound state: %v", err)
	}
	if row["binding_status"].String() != "unbound" || row["active_tokens"].Int() != 0 || row["active_mqtt"].Int() != 0 {
		t.Fatalf("unbound identity state = %#v", row)
	}
	if row["online_state"].String() != "offline" || row["mqtt_state"].String() != "disconnected" {
		t.Fatalf("unbound runtime state = %#v", row)
	}
}

func assertHardwareCleanupStatus(t *testing.T, ctx context.Context, deviceID, want string) {
	t.Helper()
	value, err := mojingdb.DB().GetValue(ctx, `
		select coalesce(hardware_cleanup_status, '') from backend.devices where id=$1
	`, deviceID)
	if err != nil {
		t.Fatalf("query hardware_cleanup_status: %v", err)
	}
	if value.String() != want {
		t.Fatalf("hardware_cleanup_status=%q, want %q", value.String(), want)
	}
}

func TestResetDeviceToUnpairedRevokesLeftoverMQTTWhenAlreadyUnbound(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	sn := "NB" + strings.ToUpper(uuid.NewString()[:10])
	publicKey := "reset-stable-public-key"
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.devices set device_sn=$2, hardware_public_key=$3 where id=$1
	`, deviceID, sn, publicKey); err != nil {
		t.Fatalf("set sn: %v", err)
	}
	if _, err := New().IssueDeviceToken(ctx, deviceID); err != nil {
		t.Fatalf("issue token: %v", err)
	}
	setDeviceOnlineForBindTest(t, ctx, deviceID)
	if _, err := New().ForceUnbindDevice(ctx, deviceID, "expect-not-bound", "trace-not-bound"); err == nil {
		t.Fatalf("ForceUnbindDevice succeeded on unbound device")
	}
	mqttKey, err := mojingdb.DB().GetValue(ctx, `select mqtt_device_key from backend.device_mqtt_credentials where device_id=$1`, deviceID)
	if err != nil {
		t.Fatalf("query MQTT key: %v", err)
	}
	revoker := &recordingBaiduRevoker{}
	restoreRevoker := SetBaiduDeviceRevokerForTest(revoker)
	defer restoreRevoker()

	result, err := New().ResetDeviceToUnpaired(ctx, sn, "new-board-reset", "trace-reset-unbound")
	if err != nil {
		t.Fatalf("ResetDeviceToUnpaired: %v", err)
	}
	if result["cloud_device"] != "present" || result["device_id"] != deviceID || result["uuid_preserved"] != true {
		t.Fatalf("result=%#v", result)
	}
	if result["public_key_preserved"] != true || result["license_status"] != "activated" {
		t.Fatalf("identity not preserved: %#v", result)
	}
	if revoker.CallCount() != 1 || revoker.Last().MQTTDeviceKey != mqttKey.String() {
		t.Fatalf("revoker calls=%d input=%#v", revoker.CallCount(), revoker.Last())
	}
	assertResetUnpairedState(t, ctx, deviceID)
}

func TestResetDeviceToUnpairedAndClearPublicKeyClearsHardwareKey(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	sn := "NB" + strings.ToUpper(uuid.NewString()[:10])
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.devices set device_sn=$2, hardware_public_key=$3 where id=$1
	`, deviceID, sn, "reset-clear-public-key"); err != nil {
		t.Fatalf("set sn: %v", err)
	}

	revoker := &recordingBaiduRevoker{}
	restoreRevoker := SetBaiduDeviceRevokerForTest(revoker)
	defer restoreRevoker()

	result, err := New().ResetDeviceToUnpairedAndClearPublicKey(ctx, sn, "new-board-reset", "trace-reset-clear-key")
	if err != nil {
		t.Fatalf("ResetDeviceToUnpairedAndClearPublicKey: %v", err)
	}
	if result["cloud_device"] != "present" || result["uuid_preserved"] != true || result["public_key_preserved"] != false {
		t.Fatalf("result=%#v", result)
	}
	key, err := mojingdb.DB().GetValue(ctx, `
		select coalesce(hardware_public_key,'') from backend.devices where id=$1
	`, deviceID)
	if err != nil {
		t.Fatalf("query hardware public key: %v", err)
	}
	if key.String() != "" {
		t.Fatalf("hardware public key still present: %q", key.String())
	}
	assertResetUnpairedState(t, ctx, deviceID)
}

func TestResetDeviceToUnpairedCancelsOpenPairingWithoutWaitingUnbindAck(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	_, appToken := createAppUserForBindTest(t, ctx)
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	sn := "NB" + strings.ToUpper(uuid.NewString()[:10])
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.devices set device_sn=$2, hardware_public_key=$3 where id=$1
	`, deviceID, sn, "reset-bound-public-key"); err != nil {
		t.Fatalf("set sn: %v", err)
	}
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "reset-owner"}, service.MojingRequestContext{Authorization: "Bearer " + appToken}); err != nil {
		t.Fatalf("bind owner: %v", err)
	}
	if _, err := New().IssueDeviceToken(ctx, deviceID); err != nil {
		t.Fatalf("issue token: %v", err)
	}
	setDeviceOnlineForBindTest(t, ctx, deviceID)
	pairing, err := New().CreatePairingSession(ctx, g.Map{"device_hint": sn}, service.MojingRequestContext{Authorization: "Bearer " + appToken})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.device_pairing_sessions
		set device_id=$1, status='wifi_sent', wifi_sent_at=now()
		where id=$2
	`, deviceID, pairing["pairing_session_id"]); err != nil {
		t.Fatalf("attach pairing: %v", err)
	}
	restorePublisher := devicemqtt.SetPublisherForTest(&silentUnbindPublisher{})
	defer restorePublisher()
	revoker := &recordingBaiduRevoker{}
	restoreRevoker := SetBaiduDeviceRevokerForTest(revoker)
	defer restoreRevoker()

	started := time.Now()
	result, err := New().ResetDeviceToUnpaired(ctx, sn, "new-board-reset", "trace-reset-bound")
	if err != nil {
		t.Fatalf("ResetDeviceToUnpaired: %v", err)
	}
	if time.Since(started) > 2*time.Second {
		t.Fatalf("reset waited for unbind ack: %s", time.Since(started))
	}
	if result["bound"] != false || g.NewVar(result["pairing_sessions_cancelled"]).Int() != 1 {
		t.Fatalf("result=%#v", result)
	}
	if result["hardware_cleanup_status"] != "external_board_script" || revoker.CallCount() != 1 {
		t.Fatalf("result=%#v revoker=%d", result, revoker.CallCount())
	}
	status, err := mojingdb.DB().GetValue(ctx, `select status from backend.device_pairing_sessions where id=$1`, pairing["pairing_session_id"])
	if err != nil || status.String() != "cancelled" {
		t.Fatalf("pairing status=%v err=%v", status, err)
	}
	assertResetUnpairedState(t, ctx, deviceID)
}

func TestResetDeviceToUnpairedAbsentSNLeavesCloudEmpty(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	result, err := New().ResetDeviceToUnpaired(ctx, "ZZZZNOSUCHSN01", "new-board-reset", "trace-absent")
	if err != nil {
		t.Fatalf("ResetDeviceToUnpaired: %v", err)
	}
	if result["cloud_device"] != "absent" || result["uuid_preserved"] != false {
		t.Fatalf("result=%#v", result)
	}
}

func assertResetUnpairedState(t *testing.T, ctx context.Context, deviceID string) {
	t.Helper()
	row, err := mojingdb.DB().GetOne(ctx, `
		select
		  (select count(*) from backend.user_device_bindings where device_id=$1 and status='active' and deleted=false) as active_bindings,
		  (select count(*) from backend.device_tokens where device_id=$1 and revoked_at is null and deleted=false) as active_tokens,
		  (select count(*) from backend.device_mqtt_credentials where device_id=$1 and credential_status='active' and deleted=false) as active_mqtt,
		  (select count(*) from backend.device_pairing_sessions where device_id=$1 and deleted=false and status not in ('success','timeout','cancelled','failed')) as open_pairing,
		  (select online_state from backend.device_state_current where device_id=$1 and deleted=false) as online_state,
		  (select mqtt_state from backend.device_state_current where device_id=$1 and deleted=false) as mqtt_state,
		  (select count(*) from backend.devices where id=$1 and deleted=false) as devices,
		  (select license_status from backend.device_licenses where device_id=$1 and deleted=false limit 1) as license_status
	`, deviceID)
	if err != nil {
		t.Fatalf("query reset state: %v", err)
	}
	if row["active_bindings"].Int() != 0 || row["active_tokens"].Int() != 0 || row["active_mqtt"].Int() != 0 || row["open_pairing"].Int() != 0 {
		t.Fatalf("reset cloud state = %#v", row)
	}
	if row["online_state"].String() != "offline" || row["mqtt_state"].String() != "disconnected" {
		t.Fatalf("reset runtime state = %#v", row)
	}
	if row["devices"].Int() != 1 || row["license_status"].String() != "activated" {
		t.Fatalf("uuid/license not preserved = %#v", row)
	}
}
