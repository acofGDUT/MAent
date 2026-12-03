package device

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func TestCreatePairingSessionReturnsTokenAndPendingStatus(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	userID, token := createAppUserForBindTest(t, ctx)

	session, err := New().CreatePairingSession(ctx, g.Map{
		"device_hint": "front-desk-mirror",
		"trace_id":    "trace-pairing-create",
	}, service.MojingRequestContext{Authorization: "Bearer " + token, TraceID: "trace-pairing-create"})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	sessionID := g.NewVar(session["pairing_session_id"]).String()
	pairingToken := g.NewVar(session["pairing_token"]).String()
	if sessionID == "" || pairingToken == "" {
		t.Fatalf("session = %#v, want pairing_session_id and pairing_token", session)
	}
	if session["status"] != "pending" {
		t.Fatalf("status = %#v, want pending", session["status"])
	}
	expiresAt, err := time.Parse(time.RFC3339Nano, g.NewVar(session["expires_at"]).String())
	if err != nil {
		t.Fatalf("parse expires_at %q: %v", session["expires_at"], err)
	}
	ttl := time.Until(expiresAt)
	if ttl < 29*time.Minute || ttl > 31*time.Minute {
		t.Fatalf("pairing session ttl = %v, want configured production default near 30m", ttl)
	}
	if _, leaked := session["wifi_password"]; leaked {
		t.Fatalf("pairing session response must not include WiFi secrets: %#v", session)
	}
	t.Cleanup(func() { cleanupPairingSessionRows(ctx, sessionID) })

	status, err := New().PairingSessionStatus(ctx, sessionID, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("PairingSessionStatus: %v", err)
	}
	if status["status"] != "pending" || status["user_id"] != userID {
		t.Fatalf("status = %#v, want pending for user %s", status, userID)
	}
	if _, leaked := status["pairing_token"]; leaked {
		t.Fatalf("polling status must not return pairing token: %#v", status)
	}
}

func TestRegisterDeviceWithPairingTokenMarksSessionDeviceRegistered(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restorePolicy()
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{
		result: BaiduProvisionResult{
			Provider:         "baidu-iot",
			Region:           "gz",
			MQTTDeviceKey:    "mqtt-pairing-registered",
			MQTTDeviceSecret: "mqtt-secret-pairing",
			MQTTSecretRef:    "secret://mqtt/pairing",
			BrokerHost:       "mqtt.pairing.example",
			BrokerPort:       8883,
			UseTLS:           true,
		},
	})
	defer restoreProvisioner()
	_, token := createAppUserForBindTest(t, ctx)

	session, err := New().CreatePairingSession(ctx, g.Map{}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	sessionID := g.NewVar(session["pairing_session_id"]).String()
	pairingToken := g.NewVar(session["pairing_token"]).String()
	t.Cleanup(func() { cleanupPairingSessionRows(ctx, sessionID) })

	deviceCode := "tdd-pairing-register-" + strings.ReplaceAll(sessionID, "-", "")
	registered, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          deviceCode,
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": "pairing-fingerprint-" + sessionID,
		"pairing_token":        pairingToken,
	})
	if err != nil {
		t.Fatalf("RegisterDevice: %v", err)
	}
	deviceID := g.NewVar(registered["device_id"]).String()
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })

	status, err := New().PairingSessionStatus(ctx, sessionID, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("PairingSessionStatus: %v", err)
	}
	if status["status"] != "device_registered" || status["device_id"] != deviceID {
		t.Fatalf("status = %#v, want device_registered for %s", status, deviceID)
	}
}

func TestPairingSessionRejectsCrossUserPollingAndReusedToken(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restorePolicy()
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{
		result: BaiduProvisionResult{
			Provider:         "baidu-iot",
			Region:           "gz",
			MQTTDeviceKey:    "mqtt-pairing-reused",
			MQTTDeviceSecret: "mqtt-secret-reused",
			MQTTSecretRef:    "secret://mqtt/reused",
			BrokerHost:       "mqtt.pairing.example",
			BrokerPort:       8883,
			UseTLS:           true,
		},
	})
	defer restoreProvisioner()
	_, ownerToken := createAppUserForBindTest(t, ctx)
	_, otherToken := createAppUserForBindTest(t, ctx)

	session, err := New().CreatePairingSession(ctx, g.Map{}, service.MojingRequestContext{Authorization: "Bearer " + ownerToken})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	sessionID := g.NewVar(session["pairing_session_id"]).String()
	pairingToken := g.NewVar(session["pairing_token"]).String()
	t.Cleanup(func() { cleanupPairingSessionRows(ctx, sessionID) })
	if _, err := New().PairingSessionStatus(ctx, sessionID, service.MojingRequestContext{Authorization: "Bearer " + otherToken}); err == nil || !strings.Contains(err.Error(), "PAIRING_SESSION_NOT_FOUND") {
		t.Fatalf("cross-user PairingSessionStatus error = %v, want PAIRING_SESSION_NOT_FOUND", err)
	}

	first, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          "tdd-pairing-reused-" + strings.ReplaceAll(sessionID, "-", ""),
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": "pairing-reused-fingerprint-" + sessionID,
		"pairing_token":        pairingToken,
	})
	if err != nil {
		t.Fatalf("first RegisterDevice: %v", err)
	}
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, g.NewVar(first["device_id"]).String()) })
	_, err = New().RegisterDevice(ctx, g.Map{
		"device_code":          "tdd-pairing-reused-second-" + strings.ReplaceAll(sessionID, "-", ""),
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": "pairing-reused-second-" + sessionID,
		"pairing_token":        pairingToken,
	})
	if err == nil || !strings.Contains(err.Error(), "PAIRING_TOKEN_USED") {
		t.Fatalf("second RegisterDevice error = %v, want PAIRING_TOKEN_USED", err)
	}
}

func TestPairingSessionCanConfirmWifiSentWithoutReturningSecrets(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	_, token := createAppUserForBindTest(t, ctx)

	session, err := New().CreatePairingSession(ctx, g.Map{}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	sessionID := g.NewVar(session["pairing_session_id"]).String()
	t.Cleanup(func() { cleanupPairingSessionRows(ctx, sessionID) })

	status, err := New().ConfirmPairingWiFiSent(ctx, sessionID, g.Map{
		"ssid":          "office-wifi",
		"wifi_password": "must-not-touch-hotgo",
	}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("ConfirmPairingWiFiSent: %v", err)
	}
	if status["status"] != "wifi_sent" {
		t.Fatalf("status = %#v, want wifi_sent", status)
	}
	for _, key := range []string{"ssid", "wifi_password"} {
		if _, leaked := status[key]; leaked {
			t.Fatalf("pairing status leaked %s: %#v", key, status)
		}
	}
}

func TestPairingSessionCanConfirmWifiSentAfterDeviceRegisters(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restorePolicy()
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{
		result: BaiduProvisionResult{
			Provider:         "baidu-iot",
			Region:           "gz",
			MQTTDeviceKey:    "mqtt-pairing-confirm-after-register",
			MQTTDeviceSecret: "mqtt-secret-pairing",
			MQTTSecretRef:    "secret://mqtt/pairing",
			BrokerHost:       "mqtt.pairing.example",
			BrokerPort:       8883,
			UseTLS:           true,
		},
	})
	defer restoreProvisioner()
	_, token := createAppUserForBindTest(t, ctx)

	session, err := New().CreatePairingSession(ctx, g.Map{}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	sessionID := g.NewVar(session["pairing_session_id"]).String()
	pairingToken := g.NewVar(session["pairing_token"]).String()
	t.Cleanup(func() { cleanupPairingSessionRows(ctx, sessionID) })

	registered, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          "tdd-pairing-confirm-after-register-" + strings.ReplaceAll(sessionID, "-", ""),
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": "pairing-confirm-after-register-" + sessionID,
		"pairing_token":        pairingToken,
	})
	if err != nil {
		t.Fatalf("RegisterDevice: %v", err)
	}
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, g.NewVar(registered["device_id"]).String()) })

	status, err := New().ConfirmPairingWiFiSent(ctx, sessionID, nil, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("ConfirmPairingWiFiSent after registration: %v", err)
	}
	if status["status"] != "device_registered" {
		t.Fatalf("status = %#v, want device_registered", status)
	}
	if g.NewVar(status["wifi_sent_at"]).String() == "" {
		t.Fatalf("wifi_sent_at was not recorded: %#v", status)
	}
}

func TestPairingSessionStatusMarksExpiredSessionTimeout(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	_, token := createAppUserForBindTest(t, ctx)

	session, err := New().CreatePairingSession(ctx, g.Map{}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	sessionID := g.NewVar(session["pairing_session_id"]).String()
	t.Cleanup(func() { cleanupPairingSessionRows(ctx, sessionID) })
	if _, err := mojingdb.DB().Exec(ctx, `update backend.device_pairing_sessions set expires_at = now() - interval '1 second' where id = $1`, sessionID); err != nil {
		t.Fatalf("expire pairing session: %v", err)
	}

	status, err := New().PairingSessionStatus(ctx, sessionID, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("PairingSessionStatus: %v", err)
	}
	if status["status"] != "timeout" {
		t.Fatalf("status = %#v, want timeout", status)
	}
}

func TestCancelPairingSessionPreventsTokenRegistration(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restorePolicy()
	_, token := createAppUserForBindTest(t, ctx)

	session, err := New().CreatePairingSession(ctx, g.Map{}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	sessionID := g.NewVar(session["pairing_session_id"]).String()
	pairingToken := g.NewVar(session["pairing_token"]).String()
	t.Cleanup(func() { cleanupPairingSessionRows(ctx, sessionID) })

	cancelled, err := New().CancelPairingSession(ctx, sessionID, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("CancelPairingSession: %v", err)
	}
	if cancelled["status"] != "cancelled" {
		t.Fatalf("status = %#v, want cancelled", cancelled)
	}

	_, err = New().RegisterDevice(ctx, g.Map{
		"device_code":          "tdd-pairing-cancel-" + strings.ReplaceAll(sessionID, "-", ""),
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": "pairing-cancel-fingerprint-" + sessionID,
		"pairing_token":        pairingToken,
	})
	if err == nil || !strings.Contains(err.Error(), "PAIRING_TOKEN_USED") {
		t.Fatalf("RegisterDevice after cancel error = %v, want PAIRING_TOKEN_USED", err)
	}
}

func TestPairingSessionReachesSuccessAfterMQTTActivationAndBinding(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restoreRegistrationPolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restoreRegistrationPolicy()
	restoreActivationPolicy := SetActivationPolicyForTest(ActivationPolicy{
		RequireMQTT:     true,
		RequireLicense:  true,
		LicenseProvider: "volc_rtc",
	})
	defer restoreActivationPolicy()
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{
		result: BaiduProvisionResult{
			Provider:         "baidu-iot",
			Region:           "gz",
			MQTTDeviceKey:    "mqtt-pairing-success",
			MQTTDeviceSecret: "mqtt-secret-pairing-success",
			MQTTSecretRef:    "secret://mqtt/pairing-success",
			BrokerHost:       "mqtt.pairing.example",
			BrokerPort:       8883,
			UseTLS:           true,
		},
	})
	defer restoreProvisioner()
	_, token := createAppUserForBindTest(t, ctx)

	session, err := New().CreatePairingSession(ctx, g.Map{}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	sessionID := g.NewVar(session["pairing_session_id"]).String()
	pairingToken := g.NewVar(session["pairing_token"]).String()
	t.Cleanup(func() { cleanupPairingSessionRows(ctx, sessionID) })

	registered, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          "tdd-pairing-success-" + strings.ReplaceAll(sessionID, "-", ""),
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": "pairing-success-fingerprint-" + sessionID,
		"pairing_token":        pairingToken,
	})
	if err != nil {
		t.Fatalf("RegisterDevice: %v", err)
	}
	deviceID := g.NewVar(registered["device_id"]).String()
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })

	if _, err := New().MQTTPresence(ctx, g.Map{
		"device_id":    deviceID,
		"online_state": "online",
		"mqtt_state":   "connected",
	}, service.MojingRequestContext{TraceID: "trace-pairing-mqtt"}); err != nil {
		t.Fatalf("MQTTPresence: %v", err)
	}
	insertLicenseForBindTest(t, ctx, deviceID, "activated")
	if _, err := New().ActivateDevice(ctx, deviceID); err != nil {
		t.Fatalf("ActivateDevice: %v", err)
	}
	if _, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "pairing-success"}, service.MojingRequestContext{Authorization: "Bearer " + token}); err != nil {
		t.Fatalf("BindDevice: %v", err)
	}

	status, err := New().PairingSessionStatus(ctx, sessionID, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("PairingSessionStatus: %v", err)
	}
	if status["status"] != "success" {
		t.Fatalf("status = %#v, want success", status)
	}
	for _, key := range []string{"device_registered_at", "mqtt_online_at", "activated_at", "bound_at", "completed_at"} {
		if status[key] == nil || g.NewVar(status[key]).String() == "" {
			t.Fatalf("%s was not recorded in successful pairing status: %#v", key, status)
		}
	}
}

func TestPairingSessionIgnoresMQTTHistoryBeforeRegistration(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restoreRegistrationPolicy := SetRegistrationPolicyForTest(RegistrationPolicy{
		Enabled:            true,
		RegistrationSecret: "valid-registration-secret",
		CodePrefix:         "TDD",
		CodeLength:         8,
	})
	defer restoreRegistrationPolicy()
	restoreProvisioner := SetBaiduProvisionerForTest(fakeBaiduProvisioner{
		result: BaiduProvisionResult{
			Provider:         "baidu-iot",
			Region:           "gz",
			MQTTDeviceKey:    "mqtt-pairing-history",
			MQTTDeviceSecret: "mqtt-secret-history",
			MQTTSecretRef:    "secret://mqtt/history",
			BrokerHost:       "mqtt.pairing.example",
			BrokerPort:       8883,
			UseTLS:           true,
		},
	})
	defer restoreProvisioner()
	_, token := createAppUserForBindTest(t, ctx)
	session, err := New().CreatePairingSession(ctx, g.Map{}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("CreatePairingSession: %v", err)
	}
	sessionID := g.NewVar(session["pairing_session_id"]).String()
	pairingToken := g.NewVar(session["pairing_token"]).String()
	t.Cleanup(func() { cleanupPairingSessionRows(ctx, sessionID) })

	registered, err := New().RegisterDevice(ctx, g.Map{
		"device_code":          "tdd-pairing-history-" + strings.ReplaceAll(sessionID, "-", ""),
		"registration_secret":  "valid-registration-secret",
		"hardware_fingerprint": "pairing-history-fingerprint-" + sessionID,
		"pairing_token":        pairingToken,
	})
	if err != nil {
		t.Fatalf("RegisterDevice: %v", err)
	}
	deviceID := g.NewVar(registered["device_id"]).String()
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.device_state_current
		set online_state = 'online', mqtt_state = 'connected', last_connected_at = started_at - interval '1 minute', last_message_at = started_at - interval '1 minute'
		from backend.device_pairing_sessions
		where backend.device_state_current.device_id = $1 and backend.device_pairing_sessions.id = $2
	`, deviceID, sessionID); err != nil {
		t.Fatalf("seed historical mqtt state: %v", err)
	}
	status, err := New().PairingSessionStatus(ctx, sessionID, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("PairingSessionStatus: %v", err)
	}
	if status["status"] != "device_registered" || status["mqtt_online_at"] != nil {
		t.Fatalf("status = %#v, want device_registered without mqtt evidence", status)
	}
}

func cleanupPairingSessionRows(ctx context.Context, sessionID string) {
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_pairing_sessions where id = $1`, sessionID)
}
