package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestActivateLicenseAndDevicePersistsProtectedCredential(t *testing.T) {
	stateDir := writeMQTTIdentityForTest(t, map[string]any{
		"device_key":    "mqtt-device-001",
		"device_secret": "mqtt-secret-001",
		"broker_host":   "core.iot.gz.baidubce.com",
	})
	credential := []byte("volc-license-credential")
	requests := make([]string, 0, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer device-token" {
			t.Fatalf("Authorization = %q", request.Header.Get("Authorization"))
		}
		requests = append(requests, request.Method+" "+request.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		switch request.Method + " " + request.URL.Path {
		case "POST /internal/devices/device-001/license/activate":
			_, _ = w.Write([]byte(`{"code":"OK","message":"ok","data":{"device_id":"device-001","license_provider":"volc_rtc","license_status":"activated"}}`))
		case "GET /internal/devices/device-001/license-credential":
			_, _ = w.Write([]byte(`{"code":"OK","message":"ok","data":{"device_id":"device-001","license_provider":"volc_rtc","credential_size":23,"credential_base64":"` + base64.StdEncoding.EncodeToString(credential) + `","credential_delivery_format":"base64"}}`))
		case "POST /internal/devices/device-001/activate":
			_, _ = w.Write([]byte(`{"code":"OK","message":"ok","data":{"device_id":"device-001","lifecycle_state":"activated"}}`))
		default:
			t.Fatalf("unexpected request: %s %s", request.Method, request.URL.RequestURI())
		}
	}))
	defer server.Close()

	status, err := activateLicenseAndDevice(stateDir, server.URL, server.Client())
	if err != nil {
		t.Fatalf("activate License and device: %v", err)
	}
	wantRequests := []string{
		"POST /internal/devices/device-001/license/activate",
		"GET /internal/devices/device-001/license-credential?provider=volc_rtc",
		"POST /internal/devices/device-001/activate",
	}
	if !reflect.DeepEqual(requests, wantRequests) {
		t.Fatalf("requests = %#v, want %#v", requests, wantRequests)
	}
	if status.Stage != "activated" || status.LicenseStatus != "activated" || status.LifecycleState != "activated" || !status.CredentialSaved || status.CredentialSize != len(credential) {
		t.Fatalf("status = %#v", status)
	}
	credentialPath := filepath.Join(stateDir, licenseCredentialFilename)
	saved, err := os.ReadFile(credentialPath)
	if err != nil {
		t.Fatalf("read saved credential: %v", err)
	}
	if string(saved) != string(credential) {
		t.Fatalf("saved credential = %q", saved)
	}
	assertFileMode(t, credentialPath, 0o600)
	statePath := filepath.Join(stateDir, licenseStateFilename)
	assertFileMode(t, statePath, 0o600)
	stateBytes, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatalf("read License state: %v", err)
	}
	for _, forbidden := range []string{"device-token", base64.StdEncoding.EncodeToString(credential), string(credential), "mqtt-secret"} {
		if strings.Contains(string(stateBytes), forbidden) {
			t.Fatalf("License state leaks protected material %q: %s", forbidden, stateBytes)
		}
	}
	publicStatus, _ := json.Marshal(status)
	if strings.Contains(string(publicStatus), "device-token") || strings.Contains(string(publicStatus), string(credential)) {
		t.Fatalf("public status leaks protected material: %s", publicStatus)
	}
}

func TestActivateLicenseAndDeviceDoesNotPersistOnProviderFailure(t *testing.T) {
	stateDir := writeMQTTIdentityForTest(t, map[string]any{
		"device_key":    "mqtt-device-001",
		"device_secret": "mqtt-secret-001",
		"broker_host":   "core.iot.gz.baidubce.com",
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":"Business Validation Failed","message":"DEVICE_LICENSE_PROVIDER_FAILED"}`))
	}))
	defer server.Close()

	_, err := activateLicenseAndDevice(stateDir, server.URL, server.Client())
	if err == nil || !strings.Contains(err.Error(), "DEVICE_LICENSE_PROVIDER_FAILED") {
		t.Fatalf("error = %v", err)
	}
	for _, filename := range []string{licenseCredentialFilename, licenseStateFilename} {
		if _, statErr := os.Stat(filepath.Join(stateDir, filename)); !os.IsNotExist(statErr) {
			t.Fatalf("%s exists after provider failure: %v", filename, statErr)
		}
	}
}
