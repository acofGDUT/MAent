package device

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func TestDeviceTokenAuthenticatesRegisteredDevice(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	deviceID, deviceCode := insertDeviceForAuthTest(t, ctx, "registered")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })

	issued, err := New().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		t.Fatalf("IssueDeviceToken: %v", err)
	}
	token := g.NewVar(issued["device_token"]).String()
	if token == "" {
		t.Fatalf("IssueDeviceToken returned empty token")
	}

	auth, err := New().AuthenticateDevice(ctx, g.Map{"device_code": deviceCode}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err != nil {
		t.Fatalf("AuthenticateDevice: %v", err)
	}
	if auth.DeviceID != deviceID || auth.DeviceCode != deviceCode {
		t.Fatalf("auth context = %#v, want device %s/%s", auth, deviceID, deviceCode)
	}

	_, err = New().AuthenticateDevice(ctx, g.Map{"device_code": "spoofed-" + uuid.NewString()}, service.MojingRequestContext{Authorization: "Bearer " + token})
	if err == nil || !strings.Contains(err.Error(), "DEVICE_AUTH_DEVICE_MISMATCH") {
		t.Fatalf("spoofed device_code error = %v, want DEVICE_AUTH_DEVICE_MISMATCH", err)
	}
}

func TestDeviceTokenIsLongLivedUntilExplicitlyRevoked(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	deviceID, deviceCode := insertDeviceForAuthTest(t, ctx, "registered")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })

	issued, err := New().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		t.Fatalf("IssueDeviceToken: %v", err)
	}
	if expiresAt := g.NewVar(issued["expires_at"]); !expiresAt.IsNil() {
		t.Fatalf("expires_at = %v, want nil for long-lived device token", expiresAt)
	}

	stored, err := mojingdb.DB().GetOne(ctx, `
		select expires_at, revoked_at
		from backend.device_tokens
		where device_id=$1 and deleted=false
		order by created_at desc
		limit 1
	`, deviceID)
	if err != nil {
		t.Fatalf("load stored device token: %v", err)
	}
	if !stored["expires_at"].IsNil() || !stored["revoked_at"].IsNil() {
		t.Fatalf("stored token expiry/revocation = %v/%v, want nil/nil", stored["expires_at"], stored["revoked_at"])
	}

	token := g.NewVar(issued["device_token"]).String()
	if _, err := New().AuthenticateDevice(ctx, g.Map{"device_code": deviceCode}, service.MojingRequestContext{Authorization: "Bearer " + token}); err != nil {
		t.Fatalf("AuthenticateDevice: %v", err)
	}

	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.device_tokens
		set revoked_at=now(), updated_at=now()
		where device_id=$1 and revoked_at is null and deleted=false
	`, deviceID); err != nil {
		t.Fatalf("revoke device token: %v", err)
	}
	if _, err := New().AuthenticateDevice(ctx, g.Map{"device_code": deviceCode}, service.MojingRequestContext{Authorization: "Bearer " + token}); err == nil || !strings.Contains(err.Error(), "DEVICE_TOKEN_INVALID") {
		t.Fatalf("revoked token error = %v, want DEVICE_TOKEN_INVALID", err)
	}
}

func TestDeviceTokenRejectsInvalidTokens(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	deviceID, deviceCode := insertDeviceForAuthTest(t, ctx, "registered")
	t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })

	_, err := New().AuthenticateDevice(ctx, g.Map{"device_code": deviceCode}, service.MojingRequestContext{Authorization: "Bearer wrong-token"})
	if err == nil || !strings.Contains(err.Error(), "DEVICE_TOKEN_INVALID") {
		t.Fatalf("invalid token error = %v, want DEVICE_TOKEN_INVALID", err)
	}
}

func TestDeviceTokenRejectsDisabledAndRetiredDevices(t *testing.T) {
	ctx := context.Background()
	configureDeviceTestDB(t, ctx)
	for _, tc := range []struct {
		state string
		code  string
	}{
		{state: "disabled", code: "DEVICE_DISABLED"},
		{state: "retired", code: "DEVICE_RETIRED"},
	} {
		t.Run(tc.state, func(t *testing.T) {
			deviceID, deviceCode := insertDeviceForAuthTest(t, ctx, tc.state)
			t.Cleanup(func() { cleanupDeviceRegistrationTestRows(ctx, deviceID) })
			issued, err := New().IssueDeviceToken(ctx, deviceID)
			if err != nil {
				t.Fatalf("IssueDeviceToken: %v", err)
			}
			_, err = New().AuthenticateDevice(ctx, g.Map{"device_code": deviceCode}, service.MojingRequestContext{Authorization: "Bearer " + g.NewVar(issued["device_token"]).String()})
			if err == nil || !strings.Contains(err.Error(), tc.code) {
				t.Fatalf("auth error = %v, want %s", err, tc.code)
			}
		})
	}
}

func insertDeviceForAuthTest(t *testing.T, ctx context.Context, lifecycle string) (string, string) {
	t.Helper()
	deviceID := uuid.NewString()
	deviceCode := "tdd-auth-" + uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status, hardware_public_key)
		values ($1,$2,'mojing_mirror','mirror-v1','stable',$3,$4)
	`, deviceID, deviceCode, lifecycle, "public-key-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_state_current (id, device_id, online_state, mqtt_state, reported_at)
		values ($1,$2,'unknown','unknown',$3)
	`, uuid.NewString(), deviceID, time.Now())
	if err != nil {
		t.Fatalf("insert device state: %v", err)
	}
	return deviceID, deviceCode
}
