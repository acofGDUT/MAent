package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegisterSimulatedDeviceUsesDeviceOwnedMaterialsOnly(t *testing.T) {
	stateDir, secretPath := prepareProvisionedDevice(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/internal/devices/register" || r.Method != http.MethodPost {
			t.Fatalf("registration request = %s %s", r.Method, r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode registration request: %v", err)
		}
		for _, required := range []string{"device_sn", "hardware_fingerprint", "hardware_public_key", "registration_secret", "pairing_session_id", "pairing_token"} {
			if strings.TrimSpace(stringMapField(payload, required)) == "" {
				t.Fatalf("registration request missing %s: %#v", required, payload)
			}
		}
		for _, forbidden := range []string{"ssid", "psk", "user_id", "app_token", "access_token"} {
			if _, exists := payload[forbidden]; exists {
				t.Fatalf("registration request contains forbidden field %s", forbidden)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"OK","message":"ok","data":{"device_id":"device-001","device_code":"MJABC12345","device_sn":"021122334455","lifecycle_state":"registered","mqtt":{"device_key":"mqtt-device","device_secret":"mqtt-secret","broker_host":"broker.example","broker_port":1884},"device_auth":{"device_token":"device-token"}}}`))
	}))
	defer server.Close()

	status, err := registerSimulatedDevice(stateDir, secretPath, server.URL+"/api", nil)
	if err != nil {
		t.Fatalf("register simulated device: %v", err)
	}
	if status.Stage != "device_registered" || status.DeviceID != "device-001" || !status.MQTTAssigned || !status.DeviceAuth {
		t.Fatalf("registration status = %#v", status)
	}
	if encoded, _ := json.Marshal(status); strings.Contains(string(encoded), "mqtt-secret") || strings.Contains(string(encoded), "device-token") {
		t.Fatalf("public status leaks credential: %s", encoded)
	}
	identityPath := filepath.Join(stateDir, backendIdentityFilename)
	identityBytes, err := os.ReadFile(identityPath)
	if err != nil {
		t.Fatalf("read backend identity: %v", err)
	}
	if !strings.Contains(string(identityBytes), "mqtt-secret") || !strings.Contains(string(identityBytes), "device-token") {
		t.Fatalf("protected backend identity is incomplete: %s", identityBytes)
	}
	assertFileMode(t, identityPath, 0o600)
}

func TestRegisterSimulatedDeviceAcceptsLegacyWrappedSuccessEnvelope(t *testing.T) {
	stateDir, secretPath := prepareProvisionedDevice(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"操作成功","data":{"result":{"device_id":"device-legacy","device_code":"MJLEGACY01","lifecycle_state":"registered","mqtt":{"device_key":"mqtt-device"},"device_auth":{"device_token":"device-token"}}}}`))
	}))
	defer server.Close()

	status, err := registerSimulatedDevice(stateDir, secretPath, server.URL, nil)
	if err != nil {
		t.Fatalf("register simulated device: %v", err)
	}
	if status.DeviceID != "device-legacy" || status.DeviceCode != "MJLEGACY01" {
		t.Fatalf("registration status = %#v", status)
	}
}

func TestRegisterSimulatedDeviceDoesNotPersistIdentityOnBackendFailure(t *testing.T) {
	stateDir, secretPath := prepareProvisionedDevice(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":"Business Validation Failed","message":"BAIDU_IOT_PROVISION_FAILED","data":null}`))
	}))
	defer server.Close()

	_, err := registerSimulatedDevice(stateDir, secretPath, server.URL, nil)
	if err == nil || !strings.Contains(err.Error(), "BAIDU_IOT_PROVISION_FAILED") {
		t.Fatalf("error = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(stateDir, backendIdentityFilename)); !os.IsNotExist(statErr) {
		t.Fatalf("backend identity exists after failed registration: %v", statErr)
	}
}

func TestSafeBackendErrorDoesNotExposeInternalDetails(t *testing.T) {
	if got := safeBackendError("insert into backend.auth_tokens values (...)"); got != "BACKEND_ERROR" {
		t.Fatalf("safe error = %q", got)
	}
}

func prepareProvisionedDevice(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	secretPath := writeTestFactorySecret(t, root, 0o600)
	stateDir := filepath.Join(root, "device-001")
	if _, err := ensureFactoryState(stateDir, secretPath); err != nil {
		t.Fatalf("create factory identity: %v", err)
	}
	server := newLocalProvisioningServer(stateDir)
	response := server.handleCommand(localCommand{
		CommandID: "cmd-set",
		Command:   "set_wifi",
		Data: json.RawMessage(`{
			"ssid":"Acceptance-WiFi",
			"psk":"acceptance-password",
			"pairing_session_id":"session-001",
			"pairing_token":"pair-token-001"
		}`),
	})
	if response.Status != "success" {
		t.Fatalf("set_wifi response = %#v", response)
	}
	return stateDir, secretPath
}
