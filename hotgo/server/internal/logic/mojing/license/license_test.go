package license

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

func TestDeviceLicenseBindActivateFailAndRetry(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	restoreProvider := SetLicenseProviderForTest(nil)
	defer restoreProvider()

	deviceID := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', 'activated')
	`, deviceID, "tdd-license-device-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_licenses where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})

	service := New()
	bound, err := service.BindLicense(ctx, deviceID, g.Map{
		"license_provider":          "volc_rtc",
		"product_no":                "product-tdd",
		"provider_device_id":        "provider-device-secret",
		"license_type":              "release",
		"provider_device_type":      "aigcBasic",
		"credential_object_key":     "licenses/tdd/license.zip",
		"credential_media_asset_id": uuid.NewString(),
		"trace_id":                  "trace-license-bind",
	})
	if err != nil {
		t.Fatalf("BindLicense: %v", err)
	}
	if bound["license_status"] != "bound" {
		t.Fatalf("license_status = %#v, want bound", bound["license_status"])
	}

	activated, err := service.ActivateLicense(ctx, deviceID, "volc_rtc", g.Map{"trace_id": "trace-license-activate"})
	if err != nil {
		t.Fatalf("ActivateLicense: %v", err)
	}
	if activated["license_status"] != "activated" {
		t.Fatalf("license_status = %#v, want activated", activated["license_status"])
	}

	failed, err := service.FailLicense(ctx, deviceID, "volc_rtc", g.Map{
		"error_code":    "PROVIDER_TIMEOUT",
		"error_message": "provider timeout",
		"trace_id":      "trace-license-fail",
	})
	if err != nil {
		t.Fatalf("FailLicense: %v", err)
	}
	if failed["license_status"] != "failed" {
		t.Fatalf("license_status = %#v, want failed", failed["license_status"])
	}

	retry, err := service.RetryLicense(ctx, deviceID, "volc_rtc", g.Map{"trace_id": "trace-license-retry"})
	if err != nil {
		t.Fatalf("RetryLicense: %v", err)
	}
	if retry["license_status"] != "bound" {
		t.Fatalf("retry license_status = %#v, want bound", retry["license_status"])
	}
	if g.NewVar(retry["retry_count"]).Int() != 1 {
		t.Fatalf("retry_count = %#v, want 1", retry["retry_count"])
	}

	status, err := service.LicenseStatus(ctx, deviceID, "volc_rtc")
	if err != nil {
		t.Fatalf("LicenseStatus: %v", err)
	}
	if status["credential_object_key"] != "licenses/tdd/license.zip" {
		t.Fatalf("credential_object_key = %#v", status["credential_object_key"])
	}
	if status["provider_device_id_hash"] == "provider-device-secret" {
		t.Fatalf("provider device id must be hashed, got raw value")
	}
}

func TestLicenseCredentialReturnsStoredCredentialForActivatedLicense(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	restoreProvider := SetLicenseProviderForTest(nil)
	defer restoreProvider()
	store := &memoryLicenseCredentialObjectStore{objects: map[string][]byte{}}
	restoreStore := SetLicenseCredentialObjectStoreForTest(store)
	defer restoreStore()

	deviceID := uuid.NewString()
	objectKey := "licenses/tdd/" + deviceID + ".license"
	if err := store.Put(ctx, objectKey, []byte("license-credential")); err != nil {
		t.Fatalf("write credential fixture: %v", err)
	}
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', 'activated')
	`, deviceID, "tdd-license-credential-"+deviceID)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_licenses where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	})
	if _, err := New().BindLicense(ctx, deviceID, g.Map{
		"license_provider":      "volc_rtc",
		"credential_object_key": objectKey,
	}); err != nil {
		t.Fatalf("BindLicense: %v", err)
	}
	if _, err := New().ActivateLicense(ctx, deviceID, "volc_rtc", g.Map{}); err != nil {
		t.Fatalf("ActivateLicense: %v", err)
	}

	credential, err := New().LicenseCredential(ctx, deviceID, "volc_rtc")
	if err != nil {
		t.Fatalf("LicenseCredential: %v", err)
	}
	if credential["credential_base64"] != base64.StdEncoding.EncodeToString([]byte("license-credential")) {
		t.Fatalf("credential = %#v", credential)
	}
}

type memoryLicenseCredentialObjectStore struct {
	objects map[string][]byte
}

func (s *memoryLicenseCredentialObjectStore) Put(_ context.Context, objectKey string, content []byte) error {
	s.objects[objectKey] = append([]byte(nil), content...)
	return nil
}

func (s *memoryLicenseCredentialObjectStore) Get(_ context.Context, objectKey string) ([]byte, error) {
	content, ok := s.objects[objectKey]
	if !ok {
		return nil, os.ErrNotExist
	}
	return append([]byte(nil), content...), nil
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
