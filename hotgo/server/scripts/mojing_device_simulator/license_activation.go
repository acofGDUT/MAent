package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	licenseCredentialFilename = "volc-rtc.license"
	licenseStateFilename      = "license-state.json"
)

type licenseActivationStatus struct {
	Stage           string `json:"stage"`
	DeviceID        string `json:"device_id"`
	DeviceCode      string `json:"device_code"`
	LicenseProvider string `json:"license_provider"`
	LicenseStatus   string `json:"license_status"`
	CredentialSaved bool   `json:"credential_saved"`
	CredentialSize  int    `json:"credential_size"`
	LifecycleState  string `json:"lifecycle_state"`
}

type localLicenseState struct {
	SchemaVersion      int       `json:"schema_version"`
	Stage              string    `json:"stage"`
	DeviceID           string    `json:"device_id"`
	LicenseProvider    string    `json:"license_provider"`
	LicenseStatus      string    `json:"license_status"`
	CredentialFilename string    `json:"credential_filename"`
	CredentialSize     int       `json:"credential_size"`
	CredentialSHA256   string    `json:"credential_sha256"`
	ActivatedAt        time.Time `json:"activated_at"`
}

type licenseActivationResult struct {
	DeviceID        string `json:"device_id"`
	LicenseProvider string `json:"license_provider"`
	LicenseStatus   string `json:"license_status"`
}

type licenseCredentialResult struct {
	DeviceID         string `json:"device_id"`
	LicenseProvider  string `json:"license_provider"`
	CredentialSize   int    `json:"credential_size"`
	CredentialBase64 string `json:"credential_base64"`
	CredentialFormat string `json:"credential_delivery_format"`
}

type deviceActivationResult struct {
	DeviceID       string `json:"device_id"`
	LifecycleState string `json:"lifecycle_state"`
}

func activateLicenseAndDevice(stateDir, backendBaseURL string, client *http.Client) (licenseActivationStatus, error) {
	identity, deviceToken, err := loadRegisteredDeviceAuth(filepath.Join(stateDir, backendIdentityFilename))
	if err != nil {
		return licenseActivationStatus{}, err
	}
	if strings.TrimSpace(backendBaseURL) == "" {
		return licenseActivationStatus{}, errors.New("backend base URL is required for License activation")
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	baseURL := strings.TrimRight(backendBaseURL, "/")
	provider := "volc_rtc"
	traceID := "device-simulator-license-" + identity.DeviceCode

	var licenseResult licenseActivationResult
	if err := callDeviceJSON(client, http.MethodPost, baseURL+"/internal/devices/"+identity.DeviceID+"/license/activate", deviceToken, map[string]any{
		"provider": provider,
		"trace_id": traceID,
	}, &licenseResult); err != nil {
		return licenseActivationStatus{}, fmt.Errorf("activate device License: %w", err)
	}
	if licenseResult.DeviceID != identity.DeviceID || licenseResult.LicenseProvider != provider || licenseResult.LicenseStatus != "activated" {
		return licenseActivationStatus{}, errors.New("HotGo License activation result is incomplete")
	}

	var credentialResult licenseCredentialResult
	credentialURL := baseURL + "/internal/devices/" + identity.DeviceID + "/license-credential?provider=" + provider
	if err := callDeviceJSON(client, http.MethodGet, credentialURL, deviceToken, nil, &credentialResult); err != nil {
		return licenseActivationStatus{}, fmt.Errorf("download device License credential: %w", err)
	}
	credential, err := base64.StdEncoding.DecodeString(credentialResult.CredentialBase64)
	if err != nil || len(credential) == 0 || len(credential) > 1<<20 {
		return licenseActivationStatus{}, errors.New("HotGo License credential is invalid")
	}
	if credentialResult.DeviceID != identity.DeviceID || credentialResult.LicenseProvider != provider || credentialResult.CredentialSize != len(credential) || credentialResult.CredentialFormat != "base64" {
		return licenseActivationStatus{}, errors.New("HotGo License credential metadata is inconsistent")
	}
	credentialPath := filepath.Join(stateDir, licenseCredentialFilename)
	if err := writeFileAtomic(credentialPath, credential, 0o600); err != nil {
		return licenseActivationStatus{}, fmt.Errorf("persist License credential: %w", err)
	}

	var activationResult deviceActivationResult
	if err := callDeviceJSON(client, http.MethodPost, baseURL+"/internal/devices/"+identity.DeviceID+"/activate", deviceToken, map[string]any{}, &activationResult); err != nil {
		_ = os.Remove(credentialPath)
		return licenseActivationStatus{}, fmt.Errorf("activate HotGo device: %w", err)
	}
	if activationResult.DeviceID != identity.DeviceID || activationResult.LifecycleState != "activated" {
		_ = os.Remove(credentialPath)
		return licenseActivationStatus{}, errors.New("HotGo device activation result is incomplete")
	}

	digest := sha256.Sum256(credential)
	localState := localLicenseState{
		SchemaVersion:      1,
		Stage:              "activated",
		DeviceID:           identity.DeviceID,
		LicenseProvider:    provider,
		LicenseStatus:      licenseResult.LicenseStatus,
		CredentialFilename: licenseCredentialFilename,
		CredentialSize:     len(credential),
		CredentialSHA256:   hex.EncodeToString(digest[:]),
		ActivatedAt:        time.Now().UTC(),
	}
	encodedState, err := json.MarshalIndent(localState, "", "  ")
	if err != nil {
		_ = os.Remove(credentialPath)
		return licenseActivationStatus{}, errors.New("encode local License state")
	}
	encodedState = append(encodedState, '\n')
	if err := writeFileAtomic(filepath.Join(stateDir, licenseStateFilename), encodedState, 0o600); err != nil {
		_ = os.Remove(credentialPath)
		return licenseActivationStatus{}, fmt.Errorf("persist local License state: %w", err)
	}
	return licenseActivationStatus{
		Stage:           "activated",
		DeviceID:        identity.DeviceID,
		DeviceCode:      identity.DeviceCode,
		LicenseProvider: provider,
		LicenseStatus:   licenseResult.LicenseStatus,
		CredentialSaved: true,
		CredentialSize:  len(credential),
		LifecycleState:  activationResult.LifecycleState,
	}, nil
}

func loadRegisteredDeviceAuth(path string) (deviceRegistrationResult, string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return deviceRegistrationResult{}, "", fmt.Errorf("stat backend identity: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		return deviceRegistrationResult{}, "", errors.New("backend identity must be a protected regular file")
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		return deviceRegistrationResult{}, "", fmt.Errorf("read backend identity: %w", err)
	}
	var state backendIdentityState
	if err := json.Unmarshal(encoded, &state); err != nil {
		return deviceRegistrationResult{}, "", errors.New("decode backend identity")
	}
	deviceToken := stringMapField(state.Registration.DeviceAuth, "device_token")
	if state.SchemaVersion != 1 || state.Stage != "device_registered" || state.Registration.DeviceID == "" || state.Registration.DeviceCode == "" || deviceToken == "" {
		return deviceRegistrationResult{}, "", errors.New("registered device auth is incomplete")
	}
	return state.Registration, deviceToken, nil
}

func callDeviceJSON(client *http.Client, method, endpoint, deviceToken string, body any, output any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return errors.New("encode HotGo device request")
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequest(method, endpoint, reader)
	if err != nil {
		return errors.New("create HotGo device request")
	}
	request.Header.Set("Authorization", "Bearer "+deviceToken)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		return errors.New("call HotGo device API")
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return errors.New("read HotGo device response")
	}
	var envelope hotGoEnvelope
	if err := json.Unmarshal(responseBody, &envelope); err != nil {
		return errors.New("decode HotGo device response")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 || !hotGoSuccessCode(envelope.Code) {
		return fmt.Errorf("HotGo device API rejected: %s", safeBackendError(envelope.Message))
	}
	resultPayload := envelope.Data
	var legacyWrapper struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(envelope.Data, &legacyWrapper); err == nil && len(legacyWrapper.Result) > 0 {
		resultPayload = legacyWrapper.Result
	}
	if err := json.Unmarshal(resultPayload, output); err != nil {
		return errors.New("decode HotGo device result")
	}
	return nil
}
