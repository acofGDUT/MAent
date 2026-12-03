package license

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
)

func TestVolcRTCLicenseProviderBindsActivatesAndStoresSDKLicenseFile(t *testing.T) {
	ctx := context.Background()
	var actions []string
	const expectedDeviceID = "304A2678F9BE"
	licenseJSON, licenseFile := testVolcRTCLicenseFile(t, expectedDeviceID)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" || r.Header.Get("X-Date") == "" || r.Header.Get("X-Content-Sha256") == "" {
			t.Fatalf("missing volc signed headers: %#v", r.Header)
		}
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if body["AppId"] != "volc-app-id" {
			t.Fatalf("AppId = %#v", body["AppId"])
		}
		action := r.URL.Query().Get("Action")
		actions = append(actions, action)
		if action == "ActivateLicenseV2" && body["DeviceId"] != expectedDeviceID {
			t.Fatalf("ActivateLicenseV2 DeviceId = %#v, want %q", body["DeviceId"], expectedDeviceID)
		}
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "BatchBindProductNo":
			_ = json.NewEncoder(w).Encode(g.Map{"Result": g.Map{"Message": "Success"}, "ResponseMetadata": g.Map{"RequestId": "bind-request-id"}})
		case "ActivateLicenseV2":
			_ = json.NewEncoder(w).Encode(g.Map{"Result": g.Map{"License": licenseFile}, "ResponseMetadata": g.Map{"RequestId": "activate-request-id"}})
		default:
			t.Fatalf("unexpected action %q", action)
		}
	}))
	defer server.Close()
	store := &recordingCredentialStore{}
	provider := newVolcRTCLicenseProvider(volcRTCLicenseProviderConfig{
		AppID:              "volc-app-id",
		APIHost:            "rtc.volcengineapi.com",
		AccessKey:          "ak-test",
		SecretKey:          "sk-test",
		LicenseType:        "release",
		ProviderDeviceType: "aigcAdvanced",
		BaseURL:            server.URL,
		HTTPClient:         server.Client(),
		CredentialStore:    store,
	})

	result, err := provider.BindAndActivate(ctx, LicenseProviderInput{
		DeviceID:         "device-uuid",
		Provider:         "volc_rtc",
		ProductNo:        "MJTEST001",
		ProviderDeviceID: "304a2678f9be",
		TraceID:          "trace-volc-provider",
	})
	if err != nil {
		t.Fatalf("BindAndActivate: %v", err)
	}
	if len(actions) != 2 || actions[0] != "BatchBindProductNo" || actions[1] != "ActivateLicenseV2" {
		t.Fatalf("actions = %#v", actions)
	}
	if string(store.lastContent) != licenseFile {
		t.Fatalf("stored credential content = %q", string(store.lastContent))
	}
	decoded, err := base64.StdEncoding.DecodeString(string(store.lastContent))
	if err != nil || string(decoded) != string(licenseJSON) {
		t.Fatalf("stored SDK License file is not provider Base64: decoded=%q err=%v", string(decoded), err)
	}
	if result.CredentialObjectKey == "" || result.CredentialMediaAssetID != "media-asset-id" {
		t.Fatalf("credential refs = %#v", result)
	}
	if result.ProductNo != "MJTEST001" || result.ProviderDeviceID != expectedDeviceID || result.ProviderDeviceType != "aigcAdvanced" {
		t.Fatalf("provider result = %#v", result)
	}
	if g.NewVar(result.ProviderPayload["activate_request_id"]).String() != "activate-request-id" {
		t.Fatalf("provider payload = %#v", result.ProviderPayload)
	}
}

func TestVolcRTCLicenseProviderTreatsAlreadyBoundProductAsIdempotent(t *testing.T) {
	const expectedDeviceID = "304A2678F9BE"
	_, licenseFile := testVolcRTCLicenseFile(t, expectedDeviceID)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("Action") {
		case "BatchBindProductNo":
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(g.Map{
				"ResponseMetadata": g.Map{
					"RequestId": "already-bound-request-id",
					"Error":     g.Map{"Code": "Conflict.Bind", "Message": "product number is already bound"},
				},
			})
		case "ActivateLicenseV2":
			_ = json.NewEncoder(w).Encode(g.Map{
				"Result":           g.Map{"License": licenseFile},
				"ResponseMetadata": g.Map{"RequestId": "activate-request-id"},
			})
		default:
			t.Fatalf("unexpected action %q", r.URL.Query().Get("Action"))
		}
	}))
	defer server.Close()
	store := &recordingCredentialStore{}
	provider := newVolcRTCLicenseProvider(volcRTCLicenseProviderConfig{
		AppID:           "volc-app-id",
		APIHost:         "rtc.volcengineapi.com",
		AccessKey:       "ak-test",
		SecretKey:       "sk-test",
		BaseURL:         server.URL,
		HTTPClient:      server.Client(),
		CredentialStore: store,
	})

	result, err := provider.BindAndActivate(context.Background(), LicenseProviderInput{
		DeviceID:         "device-uuid",
		ProductNo:        "MJTEST001",
		ProviderDeviceID: expectedDeviceID,
	})
	if err != nil {
		t.Fatalf("BindAndActivate: %v", err)
	}
	if result.CredentialObjectKey == "" || string(store.lastContent) != licenseFile {
		t.Fatalf("result = %#v, stored content = %q", result, string(store.lastContent))
	}
}

func TestVolcRTCLicenseProviderRejectsMismatchedCredentialDeviceIDBeforeStore(t *testing.T) {
	const expectedDeviceID = "304A2678F9BE"
	_, licenseFile := testVolcRTCLicenseFile(t, "304A2678F9BF")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("Action") {
		case "BatchBindProductNo":
			_ = json.NewEncoder(w).Encode(g.Map{"Result": g.Map{"Message": "Success"}})
		case "ActivateLicenseV2":
			_ = json.NewEncoder(w).Encode(g.Map{"Result": g.Map{"License": licenseFile}})
		default:
			t.Fatalf("unexpected action %q", r.URL.Query().Get("Action"))
		}
	}))
	defer server.Close()
	store := &recordingCredentialStore{}
	provider := newVolcRTCLicenseProvider(volcRTCLicenseProviderConfig{
		AppID:           "volc-app-id",
		AccessKey:       "ak-test",
		SecretKey:       "sk-test",
		BaseURL:         server.URL,
		HTTPClient:      server.Client(),
		CredentialStore: store,
	})

	_, err := provider.BindAndActivate(context.Background(), LicenseProviderInput{
		DeviceID:         "device-uuid",
		ProductNo:        "MJTEST001",
		ProviderDeviceID: expectedDeviceID,
	})
	var providerErr LicenseProviderError
	if !errors.As(err, &providerErr) || providerErr.Code != "VOLC_LICENSE_DEVICE_ID_MISMATCH" {
		t.Fatalf("BindAndActivate error = %#v, want VOLC_LICENSE_DEVICE_ID_MISMATCH", err)
	}
	if len(store.lastContent) != 0 {
		t.Fatalf("mismatched License was stored: %q", store.lastContent)
	}
}

func TestVolcRTCLicenseProviderUsesDeviceSNInsteadOfLookupFingerprint(t *testing.T) {
	ctx := context.Background()
	configureTestDB(t, ctx)
	deviceID := uuid.NewString()
	deviceSN := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:12])
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_sn, hardware_fingerprint_hint, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1, $2, $3, $4, 'mojing_mirror', 'mirror-v1', 'stable', 'registered')
	`, deviceID, "tdd-volc-device-id-"+deviceID, deviceSN, strings.ToLower(deviceSN))
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	t.Cleanup(func() { cleanupLicenseProviderDevice(ctx, deviceID) })

	provider := newVolcRTCLicenseProvider(volcRTCLicenseProviderConfig{})
	productNo, providerDeviceID, err := provider.resolveDeviceFields(ctx, LicenseProviderInput{DeviceID: deviceID})
	if err != nil {
		t.Fatalf("resolveDeviceFields: %v", err)
	}
	if productNo != "tdd-volc-device-id-"+deviceID {
		t.Fatalf("ProductNo = %q", productNo)
	}
	if providerDeviceID != deviceSN {
		t.Fatalf("ProviderDeviceID = %q, want device_sn %q", providerDeviceID, deviceSN)
	}
}

func testVolcRTCLicenseFile(t *testing.T, deviceID string) ([]byte, string) {
	t.Helper()
	credential, err := json.Marshal(g.Map{"DeviceId": deviceID})
	if err != nil {
		t.Fatalf("marshal credential: %v", err)
	}
	licenseJSON, err := json.Marshal(g.Map{
		"AppId":      "volc-app-id",
		"Credential": base64.StdEncoding.EncodeToString(credential),
		"Signature":  base64.StdEncoding.EncodeToString([]byte("signature")),
	})
	if err != nil {
		t.Fatalf("marshal License: %v", err)
	}
	return licenseJSON, base64.StdEncoding.EncodeToString(licenseJSON)
}

type recordingCredentialStore struct {
	lastContent []byte
}

func (s *recordingCredentialStore) StoreLicenseCredential(ctx context.Context, in volcRTCLicenseCredentialInput) (volcRTCLicenseCredentialResult, error) {
	s.lastContent = append([]byte(nil), in.Content...)
	return volcRTCLicenseCredentialResult{ObjectKey: "licenses/volc/MJTEST001.license", MediaAssetID: "media-asset-id"}, nil
}

func TestVolcRTCProviderConfigFromMojingConfigResolvesLiteralSecrets(t *testing.T) {
	config := mojingconfig.Config{}
	config.DeviceLicense.Enabled = true
	config.DeviceLicense.Provider = "volc_rtc"
	config.DeviceLicense.ProviderType = "volc_rtc"
	config.DeviceLicense.LicenseType = "release"
	config.DeviceLicense.ProviderDeviceType = "aigcAdvanced"
	config.VolcRTC.Enabled = true
	config.VolcRTC.AppID = "volc-app-id"
	config.VolcRTC.APIHost = "rtc.volcengineapi.com"
	config.VolcRTC.AccessKeyRef = "literal://ak-literal"
	config.VolcRTC.SecretKeyRef = "literal://sk-literal"

	providerConfig, ok := volcRTCProviderConfigFromMojingConfig(config)
	if !ok {
		t.Fatalf("provider config was not enabled")
	}
	if providerConfig.AccessKey != "ak-literal" || providerConfig.SecretKey != "sk-literal" {
		t.Fatalf("resolved secrets = %#v", providerConfig)
	}
}
