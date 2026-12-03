package license

import (
	"encoding/base64"
	"testing"
)

func TestNormalizeVolcRTCLicenseFile(t *testing.T) {
	licenseJSON := []byte(`{"AppId":"volc-app-id","Credential":"Y3JlZGVudGlhbA==","Signature":"c2lnbmF0dXJl"}`)
	licenseFile := []byte(base64.StdEncoding.EncodeToString(licenseJSON))

	t.Run("preserves provider SDK file", func(t *testing.T) {
		got, err := normalizeVolcRTCLicenseFile(licenseFile)
		if err != nil || string(got) != string(licenseFile) {
			t.Fatalf("normalize provider file: got=%q err=%v", string(got), err)
		}
	})

	t.Run("repairs legacy decoded JSON", func(t *testing.T) {
		got, err := normalizeVolcRTCLicenseFile(licenseJSON)
		if err != nil || string(got) != string(licenseFile) {
			t.Fatalf("normalize legacy JSON: got=%q err=%v", string(got), err)
		}
	})

	t.Run("rejects unrelated Base64", func(t *testing.T) {
		if _, err := normalizeVolcRTCLicenseFile([]byte(base64.StdEncoding.EncodeToString([]byte("not-a-license")))); err == nil {
			t.Fatal("normalize unrelated Base64 error = nil")
		}
	})
}
