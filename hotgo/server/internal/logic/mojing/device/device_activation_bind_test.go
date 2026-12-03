package device

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func TestActivateDeviceRequiresMQTTAndLicense(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetActivationPolicyForTest(ActivationPolicy{
		RequireMQTT:      true,
		RequireLicense:   true,
		RequireReachable: true,
		LicenseProvider:  "volc_rtc",
	})
	defer restorePolicy()

	deviceID := insertDeviceForBindTest(t, ctx, "registered", false, "")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	_, err := New().ActivateDevice(ctx, deviceID)
	if err == nil || !strings.Contains(err.Error(), "DEVICE_MQTT_CREDENTIAL_NOT_FOUND") {
		t.Fatalf("ActivateDevice without MQTT error = %v", err)
	}

	insertMQTTCredentialForBindTest(t, ctx, deviceID)
	_, err = New().ActivateDevice(ctx, deviceID)
	if err == nil || !strings.Contains(err.Error(), "DEVICE_LICENSE_NOT_ACTIVATED") {
		t.Fatalf("ActivateDevice without activated license error = %v", err)
	}

	insertLicenseForBindTest(t, ctx, deviceID, "activated")
	_, err = New().ActivateDevice(ctx, deviceID)
	if err == nil || !strings.Contains(err.Error(), "DEVICE_OFFLINE") {
		t.Fatalf("ActivateDevice without reachability error = %v", err)
	}
	setDeviceOnlineForBindTest(t, ctx, deviceID)
	activated, err := New().ActivateDevice(ctx, deviceID)
	if err != nil {
		t.Fatalf("ActivateDevice with prerequisites: %v", err)
	}
	if activated["lifecycle_state"] != "activated" {
		t.Fatalf("lifecycle_state = %#v, want activated", activated["lifecycle_state"])
	}
}

func setDeviceOnlineForBindTest(t *testing.T, ctx context.Context, deviceID string) {
	t.Helper()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_state_current (id, device_id, online_state, mqtt_state, last_connected_at, last_message_at)
		values ($1,$2,'online','connected',now(),now())
		on conflict (device_id) where deleted = false
		do update set online_state='online', mqtt_state='connected', last_connected_at=now(), last_message_at=now(), updated_at=now()
	`, uuid.NewString(), deviceID)
	if err != nil {
		t.Fatalf("set device online: %v", err)
	}
}

func TestBindDeviceRequiresActivatedMQTTLicenseAndLifecycle(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetActivationPolicyForTest(ActivationPolicy{
		RequireMQTT:     true,
		RequireLicense:  true,
		LicenseProvider: "volc_rtc",
	})
	defer restorePolicy()
	_, token := createAppUserForBindTest(t, ctx)

	for _, tc := range []struct {
		name          string
		lifecycle     string
		withMQTT      bool
		licenseStatus string
		wantCode      string
	}{
		{name: "registered", lifecycle: "registered", withMQTT: true, licenseStatus: "activated", wantCode: "DEVICE_NOT_ACTIVATED"},
		{name: "missing_mqtt", lifecycle: "activated", withMQTT: false, licenseStatus: "activated", wantCode: "DEVICE_MQTT_CREDENTIAL_NOT_FOUND"},
		{name: "missing_license", lifecycle: "activated", withMQTT: true, licenseStatus: "", wantCode: "DEVICE_LICENSE_NOT_ACTIVATED"},
		{name: "disabled", lifecycle: "disabled", withMQTT: true, licenseStatus: "activated", wantCode: "DEVICE_DISABLED"},
		{name: "retired", lifecycle: "retired", withMQTT: true, licenseStatus: "activated", wantCode: "DEVICE_RETIRED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deviceID := insertDeviceForBindTest(t, ctx, tc.lifecycle, tc.withMQTT, tc.licenseStatus)
			t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
			_, err := New().BindDevice(ctx, deviceID, g.Map{"alias": tc.name}, service.MojingRequestContext{Authorization: "Bearer " + token})
			if err == nil || !strings.Contains(err.Error(), tc.wantCode) {
				t.Fatalf("BindDevice error = %v, want %s", err, tc.wantCode)
			}
		})
	}
}

func TestBindDeviceAllowsActivatedDeviceAndRejectsOwnerConflict(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetActivationPolicyForTest(ActivationPolicy{
		RequireMQTT:     true,
		RequireLicense:  true,
		LicenseProvider: "volc_rtc",
	})
	defer restorePolicy()
	userID, token := createAppUserForBindTest(t, ctx)
	_, otherToken := createAppUserForBindTest(t, ctx)

	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	result, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "primary"}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("BindDevice activated: %v", err)
	}
	if result["bound"] != true {
		t.Fatalf("bound = %#v, want true", result["bound"])
	}
	if result["is_primary"] != true || g.NewVar(result["binding_id"]).String() == "" {
		t.Fatalf("first binding = %#v, want primary binding with id", result)
	}
	repeated, err := New().BindDevice(ctx, deviceID, g.Map{"alias": "renamed-primary"}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("BindDevice repeated: %v", err)
	}
	if repeated["binding_id"] != result["binding_id"] || repeated["device_alias"] != "renamed-primary" {
		t.Fatalf("repeated binding = %#v, first = %#v", repeated, result)
	}
	activeCount, err := mojingdb.DB().GetValue(ctx, `
		select count(*) from backend.user_device_bindings
		where device_id = $1 and status = 'active' and deleted = false
	`, deviceID)
	if err != nil || activeCount.Int() != 1 {
		t.Fatalf("active binding count = %v, err = %v, want 1", activeCount, err)
	}
	owner, err := New().ActiveBindingOwner(ctx, deviceID)
	if err != nil {
		t.Fatalf("ActiveBindingOwner: %v", err)
	}
	if owner != userID {
		t.Fatalf("owner = %s, want %s", owner, userID)
	}

	_, err = New().BindDevice(ctx, deviceID, g.Map{"alias": "conflict"}, service.MojingRequestContext{Authorization: "Bearer " + otherToken})
	if err == nil || !strings.Contains(err.Error(), "DEVICE_BOUND_CONFLICT") {
		t.Fatalf("BindDevice conflict error = %v", err)
	}

	secondDeviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, secondDeviceID) })
	second, err := New().BindDevice(ctx, secondDeviceID, g.Map{"alias": "secondary"}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("BindDevice second device for same user: %v", err)
	}
	if second["is_primary"] != false {
		t.Fatalf("second binding = %#v, want non-primary", second)
	}
	counts, err := mojingdb.DB().GetOne(ctx, `
		select count(*) as active_count, count(*) filter (where is_primary) as primary_count
		from backend.user_device_bindings
		where user_id = $1 and status = 'active' and deleted = false
	`, userID)
	if err != nil || counts["active_count"].Int() != 2 || counts["primary_count"].Int() != 1 {
		t.Fatalf("binding counts = %#v, err = %v, want active=2 primary=1", counts, err)
	}
}

func TestBindDeviceRequiresPhoneIdentity(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetActivationPolicyForTest(ActivationPolicy{
		RequireMQTT:     true,
		RequireLicense:  true,
		LicenseProvider: "volc_rtc",
	})
	defer restorePolicy()
	username := "tdd-nophone-" + uuid.NewString()
	registered, err := service.MojingAuth().PasswordRegister(ctx, g.Map{
		"username":  username,
		"password":  "Password123!",
		"client_id": "tdd-nophone-" + uuid.NewString(),
	}, service.MojingRequestContext{RemoteIP: "127.0.0.1", UserAgent: "tdd-nophone"})
	if err != nil {
		t.Fatalf("PasswordRegister: %v", err)
	}
	token := g.NewVar(registered["access_token"]).String()
	userID := g.NewVar(g.NewVar(registered["user"]).Map()["user_id"]).String()
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_tokens where user_id = $1`, userID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_identities where user_id = $1`, userID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.users where id = $1`, userID)
	})
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
	_, err = New().BindDevice(ctx, deviceID, g.Map{"alias": "nophone"}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err == nil || !strings.Contains(err.Error(), "USER_PHONE_REQUIRED") {
		t.Fatalf("BindDevice without phone error = %v", err)
	}
	owner, ownerErr := New().ActiveBindingOwner(ctx, deviceID)
	if ownerErr != nil {
		t.Fatalf("ActiveBindingOwner: %v", ownerErr)
	}
	if owner != "" {
		t.Fatalf("owner was set without phone")
	}
}

func TestBindDeviceSerializesConcurrentOwners(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	restorePolicy := SetActivationPolicyForTest(ActivationPolicy{
		RequireMQTT:     true,
		RequireLicense:  true,
		LicenseProvider: "volc_rtc",
	})
	defer restorePolicy()
	_, firstToken := createAppUserForBindTest(t, ctx)
	_, secondToken := createAppUserForBindTest(t, ctx)
	deviceID := insertDeviceForBindTest(t, ctx, "activated", true, "activated")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })

	start := make(chan struct{})
	errorsByRequest := make(chan error, 2)
	var wg sync.WaitGroup
	for _, token := range []string{firstToken, secondToken} {
		wg.Add(1)
		go func(token string) {
			defer wg.Done()
			<-start
			_, err := New().BindDevice(ctx, deviceID, g.Map{}, service.MojingRequestContext{Authorization: "Bearer " + token})
			errorsByRequest <- err
		}(token)
	}
	close(start)
	wg.Wait()
	close(errorsByRequest)

	successes := 0
	conflicts := 0
	for err := range errorsByRequest {
		switch {
		case err == nil:
			successes++
		case strings.Contains(err.Error(), "DEVICE_BOUND_CONFLICT"):
			conflicts++
		default:
			t.Fatalf("concurrent BindDevice error = %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent results: successes=%d conflicts=%d, want 1/1", successes, conflicts)
	}
	activeCount, err := mojingdb.DB().GetValue(ctx, `
		select count(*) from backend.user_device_bindings
		where device_id = $1 and status = 'active' and deleted = false
	`, deviceID)
	if err != nil || activeCount.Int() != 1 {
		t.Fatalf("active binding count = %v, err = %v, want 1", activeCount, err)
	}
}

func insertDeviceForBindTest(t *testing.T, ctx context.Context, lifecycle string, withMQTT bool, licenseStatus string) string {
	t.Helper()
	deviceID := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1,$2,'mojing_mirror','mirror-v1','stable',$3)
	`, deviceID, "tdd-bind-"+deviceID, lifecycle)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	if withMQTT {
		insertMQTTCredentialForBindTest(t, ctx, deviceID)
	}
	if licenseStatus != "" {
		insertLicenseForBindTest(t, ctx, deviceID, licenseStatus)
	}
	return deviceID
}

func insertMQTTCredentialForBindTest(t *testing.T, ctx context.Context, deviceID string) {
	t.Helper()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, region, mqtt_device_key, mqtt_secret_ref, broker_host, broker_port, credential_status)
		values ($1,$2,'baidu-iot','gz',$3,'secret://mqtt/bind','mqtt.bind.example',1884,'active')
	`, uuid.NewString(), deviceID, "mqtt-bind-"+deviceID)
	if err != nil {
		t.Fatalf("insert mqtt credential: %v", err)
	}
}

func insertLicenseForBindTest(t *testing.T, ctx context.Context, deviceID, status string) {
	t.Helper()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_licenses
		  (id, device_id, license_provider, license_status, product_no)
		values ($1,$2,'volc_rtc',$3,'product-bind')
	`, uuid.NewString(), deviceID, status)
	if err != nil {
		t.Fatalf("insert device license: %v", err)
	}
}

func createAppUserForBindTest(t *testing.T, ctx context.Context) (string, string) {
	t.Helper()
	phone := "199" + strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	if _, err := service.MojingAuth().SendVerificationCode(ctx, g.Map{
		"target_type": "phone", "target": phone, "scene": "login", "code": "123456",
	}); err != nil {
		t.Fatalf("SendVerificationCode: %v", err)
	}
	result, err := service.MojingAuth().PhoneCodeLogin(ctx, g.Map{
		"phone": phone, "code": "123456", "client_id": "tdd-bind-" + uuid.NewString(),
	}, service.MojingRequestContext{RemoteIP: "127.0.0.1", UserAgent: "tdd-bind"})
	if err != nil {
		t.Fatalf("PhoneCodeLogin: %v", err)
	}
	token := g.NewVar(result["access_token"]).String()
	user := g.NewVar(result["user"]).Map()
	userID := g.NewVar(user["user_id"]).String()
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.user_device_bindings where user_id = $1`, userID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_tokens where user_id = $1`, userID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_identities where user_id = $1`, userID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.users where id = $1`, userID)
	})
	return userID, token
}
