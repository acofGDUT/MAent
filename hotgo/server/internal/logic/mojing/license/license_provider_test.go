package license

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

func TestDeviceLicenseProviderActivationStoresCredentialAndPayload(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	deviceID := insertLicenseProviderDevice(t, ctx)
	t.Cleanup(func() { cleanupLicenseProviderDevice(ctx, deviceID) })

	provider := &recordingLicenseProvider{
		result: LicenseProviderResult{
			ProductNo:              "product-provider-success",
			ProviderDeviceID:       "provider-device-secret",
			LicenseType:            "release",
			ProviderDeviceType:     "aigcBasic",
			CredentialObjectKey:    "licenses/tdd/provider-success.zip",
			CredentialMediaAssetID: uuid.NewString(),
			ProviderPayload:        g.Map{"request_id": "volc-success-request"},
		},
	}
	restore := SetLicenseProviderForTest(provider)
	defer restore()
	objectStore := &memoryLicenseCredentialObjectStore{objects: map[string][]byte{
		"licenses/tdd/provider-success.zip": []byte("license-credential"),
	}}
	restoreStore := SetLicenseCredentialObjectStoreForTest(objectStore)
	defer restoreStore()

	activated, err := New().ActivateLicense(ctx, deviceID, "volc_rtc", g.Map{
		"trace_id":           "trace-provider-success",
		"provider_device_id": "provider-device-secret",
	})
	if err != nil {
		t.Fatalf("ActivateLicense: %v", err)
	}
	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", provider.calls)
	}
	if activated["license_status"] != "activated" {
		t.Fatalf("license_status = %#v, want activated", activated["license_status"])
	}
	if activated["credential_object_key"] != "licenses/tdd/provider-success.zip" {
		t.Fatalf("credential_object_key = %#v", activated["credential_object_key"])
	}
	if activated["provider_device_id_hash"] == "provider-device-secret" {
		t.Fatalf("provider device id must be hashed, got raw value")
	}
	if !strings.Contains(g.NewVar(activated["provider_payload"]).String(), "volc-success-request") {
		t.Fatalf("provider_payload = %#v", activated["provider_payload"])
	}

	repeated, err := New().ActivateLicense(ctx, deviceID, "volc_rtc", g.Map{"trace_id": "trace-provider-repeat"})
	if err != nil {
		t.Fatalf("repeated ActivateLicense: %v", err)
	}
	if provider.calls != 1 {
		t.Fatalf("provider calls after repeated activation = %d, want 1", provider.calls)
	}
	if repeated["license_status"] != "activated" {
		t.Fatalf("repeated license_status = %#v, want activated", repeated["license_status"])
	}
}

func TestDeviceLicenseProviderFailureIsQueryableAndRetryable(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	deviceID := insertLicenseProviderDevice(t, ctx)
	t.Cleanup(func() { cleanupLicenseProviderDevice(ctx, deviceID) })

	restore := SetLicenseProviderForTest(fakeLicenseProvider{
		err: LicenseProviderError{
			Code:    "VOLC_LICENSE_TIMEOUT",
			Message: "volc license timeout",
			Payload: g.Map{"request_id": "volc-timeout-request"},
		},
	})
	_, err := New().ActivateLicense(ctx, deviceID, "volc_rtc", g.Map{"trace_id": "trace-provider-timeout"})
	restore()
	if err == nil || !strings.Contains(err.Error(), "DEVICE_LICENSE_PROVIDER_FAILED") {
		t.Fatalf("ActivateLicense error = %v, want DEVICE_LICENSE_PROVIDER_FAILED", err)
	}

	failed, err := New().LicenseStatus(ctx, deviceID, "volc_rtc")
	if err != nil {
		t.Fatalf("LicenseStatus after provider failure: %v", err)
	}
	if failed["license_status"] != "failed" || failed["last_error_code"] != "VOLC_LICENSE_TIMEOUT" {
		t.Fatalf("failed status = %#v", failed)
	}
	if !strings.Contains(g.NewVar(failed["provider_payload"]).String(), "volc-timeout-request") {
		t.Fatalf("provider_payload = %#v", failed["provider_payload"])
	}

	restore = SetLicenseProviderForTest(fakeLicenseProvider{
		result: LicenseProviderResult{
			ProductNo:           "product-provider-retry",
			LicenseType:         "release",
			ProviderDeviceType:  "aigcBasic",
			CredentialObjectKey: "licenses/tdd/provider-retry.zip",
			ProviderPayload:     g.Map{"request_id": "volc-retry-request"},
		},
	})
	defer restore()
	retry, err := New().RetryLicense(ctx, deviceID, "volc_rtc", g.Map{"trace_id": "trace-provider-retry"})
	if err != nil {
		t.Fatalf("RetryLicense: %v", err)
	}
	if retry["license_status"] != "activated" {
		t.Fatalf("retry license_status = %#v, want activated", retry["license_status"])
	}
	if g.NewVar(retry["retry_count"]).Int() != 1 {
		t.Fatalf("retry_count = %#v, want 1", retry["retry_count"])
	}
}

type recordingLicenseProvider struct {
	result LicenseProviderResult
	calls  int
	lastIn LicenseProviderInput
}

func (p *recordingLicenseProvider) BindAndActivate(ctx context.Context, in LicenseProviderInput) (LicenseProviderResult, error) {
	p.calls++
	p.lastIn = in
	return p.result, nil
}

type fakeLicenseProvider struct {
	result LicenseProviderResult
	err    error
}

func (p fakeLicenseProvider) BindAndActivate(ctx context.Context, in LicenseProviderInput) (LicenseProviderResult, error) {
	if p.err != nil {
		return LicenseProviderResult{}, p.err
	}
	return p.result, nil
}

func insertLicenseProviderDevice(t *testing.T, ctx context.Context) string {
	t.Helper()
	deviceID := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', 'registered')
	`, deviceID, "tdd-license-provider-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	return deviceID
}

func cleanupLicenseProviderDevice(ctx context.Context, deviceID string) {
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_licenses where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
}

var _ error = LicenseProviderError{}
