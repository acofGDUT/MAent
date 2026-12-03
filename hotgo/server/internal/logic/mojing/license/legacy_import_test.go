package license

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

func TestImportExistingCredentialEnablesNewHotGoDeliveryWithoutProviderReactivation(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	deviceID := insertLicenseProviderDevice(t, ctx)
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(ctx, `delete from backend.media_assets where device_id=$1`, deviceID)
		cleanupLicenseProviderDevice(ctx, deviceID)
	})

	store := &memoryLicenseCredentialObjectStore{objects: map[string][]byte{}}
	restoreStore := SetLicenseCredentialObjectStoreForTest(store)
	defer restoreStore()
	providerLicenseJSON := []byte(`{"AppId":"volc-app-id","Credential":"Y3JlZGVudGlhbA==","Signature":"c2lnbmF0dXJl"}`)
	credential := providerLicenseJSON
	sdkLicenseFile := []byte(base64.StdEncoding.EncodeToString(providerLicenseJSON))

	digest := sha256.Sum256(credential)
	status, err := ImportExistingCredential(ctx, ExistingCredentialImportInput{
		DeviceID:           deviceID,
		Provider:           "volc_rtc",
		ProductNo:          "MJLEGACY001",
		ProviderDeviceID:   "68B9D3C71270",
		LicenseType:        "release",
		ProviderDeviceType: "aigcBasic",
		Source:             "legacy_backend",
		TraceID:            "legacy-import-test",
		Content:            credential,
		ExpectedSHA256:     hex.EncodeToString(digest[:]),
	})
	if err != nil {
		t.Fatalf("ImportExistingCredential: %v", err)
	}
	if status["license_status"] != "activated" {
		t.Fatalf("license_status = %#v, want activated", status["license_status"])
	}
	if g.NewVar(status["credential_object_key"]).String() == "" || g.NewVar(status["credential_media_asset_id"]).String() == "" {
		t.Fatalf("credential references are incomplete: %#v", status)
	}
	if g.NewVar(status["provider_payload"]).Map()["migration_source"] != "legacy_backend" {
		t.Fatalf("provider_payload = %#v", status["provider_payload"])
	}
	reimported, err := ImportExistingCredential(ctx, ExistingCredentialImportInput{
		DeviceID:           deviceID,
		Provider:           "volc_rtc",
		ProductNo:          "MJLEGACY001",
		ProviderDeviceID:   "68B9D3C71270",
		LicenseType:        "release",
		ProviderDeviceType: "aigcBasic",
		Source:             "legacy_backend",
		TraceID:            "legacy-import-test-repeat",
		Content:            credential,
		ExpectedSHA256:     hex.EncodeToString(digest[:]),
	})
	if err != nil {
		t.Fatalf("repeat ImportExistingCredential: %v", err)
	}
	if reimported["credential_object_key"] != status["credential_object_key"] {
		t.Fatalf("repeat import object key = %#v, want %#v", reimported["credential_object_key"], status["credential_object_key"])
	}
	mediaCount, err := mojingdb.DB().GetValue(ctx, `select count(*) from backend.media_assets where device_id=$1 and source_type='device_license' and deleted=false`, deviceID)
	if err != nil {
		t.Fatalf("count imported media assets: %v", err)
	}
	if mediaCount.Int() != 1 {
		t.Fatalf("imported media asset count = %d, want 1", mediaCount.Int())
	}

	delivered, err := New().LicenseCredential(ctx, deviceID, "volc_rtc")
	if err != nil {
		t.Fatalf("LicenseCredential: %v", err)
	}
	if delivered["credential_base64"] != base64.StdEncoding.EncodeToString(sdkLicenseFile) || g.NewVar(delivered["credential_size"]).Int() != len(sdkLicenseFile) {
		t.Fatalf("delivered credential = %#v", delivered)
	}

	if _, err := New().FailLicense(ctx, deviceID, "volc_rtc", g.Map{
		"error_code":    "InternalError.RepeatOpt",
		"error_message": "provider retry raced with credential migration",
	}); err != nil {
		t.Fatalf("FailLicense race fixture: %v", err)
	}
	provider := &recordingLicenseProvider{}
	restoreProvider := SetLicenseProviderForTest(provider)
	defer restoreProvider()
	recovered, err := New().ActivateLicense(ctx, deviceID, "volc_rtc", g.Map{})
	if err != nil {
		t.Fatalf("ActivateLicense after migration: %v", err)
	}
	if provider.calls != 0 {
		t.Fatalf("provider calls after migration = %d, want 0", provider.calls)
	}
	if recovered["license_status"] != "activated" || recovered["last_error_code"] != "" {
		t.Fatalf("recovered status = %#v", recovered)
	}
}
