package license

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
)

type volcRTCLicenseDocument struct {
	AppID      string `json:"AppId"`
	Credential string `json:"Credential"`
	Signature  string `json:"Signature"`
}

type volcRTCLicenseCredentialDocument struct {
	DeviceID string `json:"DeviceId"`
}

// normalizeVolcRTCLicenseFile returns the bytes that VolcEngine RTC Lite expects
// in VolcEngineRTCLite.lic. ActivateLicenseV2 already returns those file bytes as
// Base64 text; the SDK performs that outer decode itself before parsing the JSON.
// The raw-JSON branch repairs credentials imported from the legacy backend.
func normalizeVolcRTCLicenseFile(content []byte) ([]byte, error) {
	trimmed := bytes.TrimSpace(content)
	if len(trimmed) == 0 {
		return nil, errors.New("Volc RTC License is empty")
	}

	decoded, err := base64.StdEncoding.DecodeString(string(trimmed))
	if err == nil && isVolcRTCLicenseDocument(decoded) {
		return append([]byte(nil), trimmed...), nil
	}
	if isVolcRTCLicenseDocument(trimmed) {
		encoded := base64.StdEncoding.EncodeToString(trimmed)
		return []byte(encoded), nil
	}
	return nil, errors.New("Volc RTC License must be provider Base64 containing AppId, Credential and Signature")
}

func isVolcRTCLicenseDocument(content []byte) bool {
	document := volcRTCLicenseDocument{}
	if err := json.Unmarshal(content, &document); err != nil {
		return false
	}
	return document.AppID != "" && document.Credential != "" && document.Signature != ""
}

func volcRTCLicenseDeviceID(content []byte) (string, error) {
	licenseJSON, err := base64.StdEncoding.DecodeString(string(bytes.TrimSpace(content)))
	if err != nil {
		return "", errors.New("Volc RTC License outer Base64 is invalid")
	}
	licenseDocument := volcRTCLicenseDocument{}
	if err := json.Unmarshal(licenseJSON, &licenseDocument); err != nil {
		return "", errors.New("Volc RTC License document is invalid")
	}
	credentialJSON, err := base64.StdEncoding.DecodeString(licenseDocument.Credential)
	if err != nil {
		return "", errors.New("Volc RTC License Credential Base64 is invalid")
	}
	credentialDocument := volcRTCLicenseCredentialDocument{}
	if err := json.Unmarshal(credentialJSON, &credentialDocument); err != nil {
		return "", errors.New("Volc RTC License Credential document is invalid")
	}
	if credentialDocument.DeviceID == "" {
		return "", errors.New("Volc RTC License Credential has no DeviceId")
	}
	return credentialDocument.DeviceID, nil
}
