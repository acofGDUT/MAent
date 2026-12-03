package main

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	factoryStateFilename = "factory-state.json"
	privateKeyFilename   = "device-private-key.pem"
)

type factoryState struct {
	SchemaVersion        int       `json:"schema_version"`
	Stage                string    `json:"stage"`
	DeviceSN             string    `json:"device_sn"`
	HardwareFingerprint  string    `json:"hardware_fingerprint"`
	PublicKeyPEM         string    `json:"public_key_pem"`
	PublicKeyFingerprint string    `json:"public_key_fingerprint"`
	CreatedAt            time.Time `json:"created_at"`
}

type factoryStatus struct {
	Stage                     string `json:"stage"`
	Created                   bool   `json:"created"`
	HardwareFingerprint       string `json:"hardware_fingerprint"`
	DeviceSN                  string `json:"device_sn"`
	APSSID                    string `json:"ap_ssid"`
	APIP                      string `json:"ap_ip"`
	TCPPort                   int    `json:"tcp_port"`
	SimulatorTCPListen        string `json:"simulator_tcp_listen,omitempty"`
	PublicKeyFingerprint      string `json:"public_key_fingerprint"`
	FactoryRegistrationSecret string `json:"factory_registration_secret"`
	BackendIdentityPresent    bool   `json:"backend_identity_present"`
}

func ensureFactoryState(stateDir, factorySecretFile string) (factoryStatus, error) {
	if err := validateFactorySecretFile(factorySecretFile); err != nil {
		return factoryStatus{}, err
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return factoryStatus{}, fmt.Errorf("create state directory: %w", err)
	}
	if err := os.Chmod(stateDir, 0o700); err != nil {
		return factoryStatus{}, fmt.Errorf("protect state directory: %w", err)
	}

	statePath := filepath.Join(stateDir, factoryStateFilename)
	keyPath := filepath.Join(stateDir, privateKeyFilename)
	stateExists, err := pathExists(statePath)
	if err != nil {
		return factoryStatus{}, err
	}
	keyExists, err := pathExists(keyPath)
	if err != nil {
		return factoryStatus{}, err
	}
	if stateExists != keyExists {
		return factoryStatus{}, errors.New("partial factory identity found; refusing to replace device identity")
	}

	created := false
	var state factoryState
	if stateExists {
		state, err = loadFactoryState(statePath, keyPath)
		if err != nil {
			return factoryStatus{}, err
		}
	} else {
		state, err = createFactoryState(statePath, keyPath)
		if err != nil {
			return factoryStatus{}, err
		}
		created = true
	}
	backendIdentityPresent, err := pathExists(filepath.Join(stateDir, backendIdentityFilename))
	if err != nil {
		return factoryStatus{}, err
	}

	return factoryStatus{
		Stage:                     state.Stage,
		Created:                   created,
		HardwareFingerprint:       state.HardwareFingerprint,
		DeviceSN:                  state.DeviceSN,
		APSSID:                    "MoJing_" + state.DeviceSN + "_AP",
		APIP:                      "192.168.4.1",
		TCPPort:                   9999,
		PublicKeyFingerprint:      state.PublicKeyFingerprint,
		FactoryRegistrationSecret: "loaded",
		BackendIdentityPresent:    backendIdentityPresent,
	}, nil
}

func validateFactorySecretFile(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("factory secret file path is required")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat factory secret file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("factory secret path must be a regular file")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("factory secret file permissions must be 0600 or stricter, got %04o", info.Mode().Perm())
	}
	secret, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read factory secret file: %w", err)
	}
	if len(bytes.TrimSpace(secret)) == 0 {
		return errors.New("factory secret file is empty")
	}
	return nil
}

func createFactoryState(statePath, keyPath string) (factoryState, error) {
	hardwareFingerprint, err := generateVirtualMAC()
	if err != nil {
		return factoryState{}, err
	}
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return factoryState{}, fmt.Errorf("generate device key pair: %w", err)
	}
	privateKeyDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return factoryState{}, fmt.Errorf("marshal device private key: %w", err)
	}
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateKeyDER})
	if err := writeFileAtomic(keyPath, privateKeyPEM, 0o600); err != nil {
		return factoryState{}, fmt.Errorf("persist device private key: %w", err)
	}

	publicKeyPEM, publicKeyFingerprint, err := publicIdentity(&privateKey.PublicKey)
	if err != nil {
		return factoryState{}, err
	}
	state := factoryState{
		SchemaVersion:        2,
		Stage:                "factory",
		DeviceSN:             hardwareFingerprint,
		HardwareFingerprint:  hardwareFingerprint,
		PublicKeyPEM:         publicKeyPEM,
		PublicKeyFingerprint: publicKeyFingerprint,
		CreatedAt:            time.Now().UTC(),
	}
	encoded, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return factoryState{}, fmt.Errorf("encode factory state: %w", err)
	}
	encoded = append(encoded, '\n')
	if err := writeFileAtomic(statePath, encoded, 0o600); err != nil {
		return factoryState{}, fmt.Errorf("persist factory state: %w", err)
	}
	return state, nil
}

func loadFactoryState(statePath, keyPath string) (factoryState, error) {
	encoded, err := os.ReadFile(statePath)
	if err != nil {
		return factoryState{}, fmt.Errorf("read factory state: %w", err)
	}
	var state factoryState
	if err := json.Unmarshal(encoded, &state); err != nil {
		return factoryState{}, fmt.Errorf("decode factory state: %w", err)
	}
	if (state.SchemaVersion != 1 && state.SchemaVersion != 2) || state.Stage != "factory" {
		return factoryState{}, errors.New("unsupported or non-factory simulator state")
	}
	if !isVirtualMAC(state.HardwareFingerprint) {
		return factoryState{}, errors.New("stored hardware fingerprint is not a locally administered unicast MAC")
	}
	legacyState := state.SchemaVersion == 1
	if state.DeviceSN == "" && legacyState {
		state.DeviceSN = state.HardwareFingerprint
	}
	if state.DeviceSN == "" {
		return factoryState{}, errors.New("stored device_sn is empty")
	}

	privateKeyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return factoryState{}, fmt.Errorf("read device private key: %w", err)
	}
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil || block.Type != "PRIVATE KEY" {
		return factoryState{}, errors.New("invalid device private key PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return factoryState{}, fmt.Errorf("parse device private key: %w", err)
	}
	privateKey, ok := parsed.(*rsa.PrivateKey)
	if !ok || privateKey.N.BitLen() != 2048 {
		return factoryState{}, errors.New("device private key must be RSA 2048")
	}
	publicKeyPEM, publicKeyFingerprint, err := publicIdentity(&privateKey.PublicKey)
	if err != nil {
		return factoryState{}, err
	}
	if state.PublicKeyPEM != publicKeyPEM || state.PublicKeyFingerprint != publicKeyFingerprint {
		return factoryState{}, errors.New("device private key does not match persisted public identity")
	}
	if legacyState {
		state.SchemaVersion = 2
		upgraded, err := json.MarshalIndent(state, "", "  ")
		if err != nil {
			return factoryState{}, fmt.Errorf("encode upgraded factory state: %w", err)
		}
		if err := writeFileAtomic(statePath, append(upgraded, '\n'), 0o600); err != nil {
			return factoryState{}, fmt.Errorf("persist upgraded factory state: %w", err)
		}
	}
	return state, nil
}

func generateVirtualMAC() (string, error) {
	mac := make([]byte, 6)
	if _, err := rand.Read(mac); err != nil {
		return "", fmt.Errorf("generate virtual MAC: %w", err)
	}
	mac[0] = (mac[0] | 0x02) & 0xfe
	return strings.ToUpper(hex.EncodeToString(mac)), nil
}

func isVirtualMAC(value string) bool {
	if len(value) != 12 || value != strings.ToUpper(value) {
		return false
	}
	decoded, err := hex.DecodeString(value)
	if err != nil || len(decoded) != 6 {
		return false
	}
	return decoded[0]&0x02 != 0 && decoded[0]&0x01 == 0
}

func publicIdentity(publicKey *rsa.PublicKey) (string, string, error) {
	der, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return "", "", fmt.Errorf("marshal device public key: %w", err)
	}
	publicKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	fingerprint := sha256.Sum256(der)
	return string(publicKeyPEM), hex.EncodeToString(fingerprint[:]), nil
}

func pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, fmt.Errorf("stat %s: %w", filepath.Base(path), err)
}

func writeFileAtomic(path string, content []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(mode); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(content); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}
