package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const backendIdentityFilename = "backend-identity.json"

var publicBackendErrorCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

type deviceRegistrationRequest struct {
	DeviceSN            string `json:"device_sn"`
	HardwareFingerprint string `json:"hardware_fingerprint"`
	HardwarePublicKey   string `json:"hardware_public_key"`
	RegistrationSecret  string `json:"registration_secret"`
	PairingSessionID    string `json:"pairing_session_id"`
	PairingToken        string `json:"pairing_token"`
	DeviceType          string `json:"device_type"`
	FirmwareVersion     string `json:"firmware_version"`
}

type hotGoEnvelope struct {
	Code    any             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type deviceRegistrationResult struct {
	DeviceID       string         `json:"device_id"`
	DeviceCode     string         `json:"device_code"`
	DeviceSN       string         `json:"device_sn"`
	LifecycleState string         `json:"lifecycle_state"`
	MQTT           map[string]any `json:"mqtt"`
	DeviceAuth     map[string]any `json:"device_auth"`
}

type backendIdentityState struct {
	SchemaVersion int                      `json:"schema_version"`
	Stage         string                   `json:"stage"`
	RegisteredAt  time.Time                `json:"registered_at"`
	Registration  deviceRegistrationResult `json:"registration"`
}

type deviceRegistrationStatus struct {
	Stage          string `json:"stage"`
	DeviceID       string `json:"device_id"`
	DeviceCode     string `json:"device_code"`
	LifecycleState string `json:"lifecycle_state"`
	MQTTAssigned   bool   `json:"mqtt_assigned"`
	DeviceAuth     bool   `json:"device_auth_present"`
}

type registrationHTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

func registerSimulatedDevice(stateDir, factorySecretFile, backendBaseURL string, client registrationHTTPClient) (deviceRegistrationStatus, error) {
	if err := validateFactorySecretFile(factorySecretFile); err != nil {
		return deviceRegistrationStatus{}, err
	}
	factory, err := loadFactoryState(filepath.Join(stateDir, factoryStateFilename), filepath.Join(stateDir, privateKeyFilename))
	if err != nil {
		return deviceRegistrationStatus{}, err
	}
	provisioning, err := loadProvisioningState(filepath.Join(stateDir, provisioningStateFilename))
	if err != nil {
		return deviceRegistrationStatus{}, err
	}
	secretBytes, err := os.ReadFile(factorySecretFile)
	if err != nil {
		return deviceRegistrationStatus{}, fmt.Errorf("read factory registration secret: %w", err)
	}
	payload := deviceRegistrationRequest{
		DeviceSN:            factory.DeviceSN,
		HardwareFingerprint: factory.HardwareFingerprint,
		HardwarePublicKey:   factory.PublicKeyPEM,
		RegistrationSecret:  strings.TrimSpace(string(secretBytes)),
		PairingSessionID:    provisioning.PairingSessionID,
		PairingToken:        provisioning.PairingToken,
		DeviceType:          "mojing_mirror",
		FirmwareVersion:     "simulator-0.2.0",
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return deviceRegistrationStatus{}, fmt.Errorf("encode registration request: %w", err)
	}
	endpoint := strings.TrimRight(backendBaseURL, "/") + "/internal/devices/register"
	request, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return deviceRegistrationStatus{}, fmt.Errorf("create registration request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	response, err := client.Do(request)
	if err != nil {
		return deviceRegistrationStatus{}, fmt.Errorf("call HotGo registration: %w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return deviceRegistrationStatus{}, fmt.Errorf("read registration response: %w", err)
	}
	var envelope hotGoEnvelope
	if err := json.Unmarshal(responseBody, &envelope); err != nil {
		return deviceRegistrationStatus{}, errors.New("decode HotGo registration response")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 || !hotGoSuccessCode(envelope.Code) {
		return deviceRegistrationStatus{}, fmt.Errorf("HotGo registration rejected: %s", safeBackendError(envelope.Message))
	}
	resultPayload := envelope.Data
	var legacyWrapper struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(envelope.Data, &legacyWrapper); err == nil && len(legacyWrapper.Result) > 0 {
		resultPayload = legacyWrapper.Result
	}
	var result deviceRegistrationResult
	if err := json.Unmarshal(resultPayload, &result); err != nil {
		return deviceRegistrationStatus{}, errors.New("decode HotGo registration result")
	}
	if result.DeviceID == "" || result.DeviceCode == "" || result.LifecycleState != "registered" {
		return deviceRegistrationStatus{}, errors.New("HotGo registration result is incomplete")
	}
	if err := persistBackendIdentity(stateDir, result); err != nil {
		return deviceRegistrationStatus{}, err
	}
	return deviceRegistrationStatus{
		Stage:          "device_registered",
		DeviceID:       result.DeviceID,
		DeviceCode:     result.DeviceCode,
		LifecycleState: result.LifecycleState,
		MQTTAssigned:   stringMapField(result.MQTT, "device_key") != "",
		DeviceAuth:     stringMapField(result.DeviceAuth, "device_token") != "",
	}, nil
}

func hotGoSuccessCode(code any) bool {
	switch value := code.(type) {
	case float64:
		return value == 0
	case string:
		return value == "0" || strings.EqualFold(value, "OK")
	default:
		return false
	}
}

func loadProvisioningState(path string) (provisioningState, error) {
	encoded, err := os.ReadFile(path)
	if err != nil {
		return provisioningState{}, fmt.Errorf("read provisioning state: %w", err)
	}
	var state provisioningState
	if err := json.Unmarshal(encoded, &state); err != nil {
		return provisioningState{}, fmt.Errorf("decode provisioning state: %w", err)
	}
	if state.SchemaVersion != 1 || state.Stage != "wifi_sent" || state.PairingSessionID == "" || state.PairingToken == "" {
		return provisioningState{}, errors.New("local provisioning is incomplete")
	}
	return state, nil
}

func persistBackendIdentity(stateDir string, result deviceRegistrationResult) error {
	state := backendIdentityState{
		SchemaVersion: 1,
		Stage:         "device_registered",
		RegisteredAt:  time.Now().UTC(),
		Registration:  result,
	}
	encoded, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode backend identity: %w", err)
	}
	encoded = append(encoded, '\n')
	if err := writeFileAtomic(filepath.Join(stateDir, backendIdentityFilename), encoded, 0o600); err != nil {
		return fmt.Errorf("persist backend identity: %w", err)
	}
	return nil
}

func safeBackendError(message string) string {
	message = strings.TrimSpace(message)
	if publicBackendErrorCode.MatchString(message) {
		return message
	}
	return "BACKEND_ERROR"
}

func stringMapField(values map[string]any, key string) string {
	value, _ := values[key].(string)
	return value
}
