package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFactoryStatePersistsIdentityAcrossRestart(t *testing.T) {
	root := t.TempDir()
	secretPath := writeTestFactorySecret(t, root, 0o600)
	stateDir := filepath.Join(root, "device-001")

	first, err := ensureFactoryState(stateDir, secretPath)
	if err != nil {
		t.Fatalf("first factory start: %v", err)
	}
	second, err := ensureFactoryState(stateDir, secretPath)
	if err != nil {
		t.Fatalf("second factory start: %v", err)
	}
	if !first.Created || second.Created {
		t.Fatalf("created flags = first:%v second:%v, want true/false", first.Created, second.Created)
	}
	if first.HardwareFingerprint != second.HardwareFingerprint {
		t.Fatalf("hardware fingerprint changed across restart: %q != %q", first.HardwareFingerprint, second.HardwareFingerprint)
	}
	if first.PublicKeyFingerprint != second.PublicKeyFingerprint {
		t.Fatalf("public key changed across restart: %q != %q", first.PublicKeyFingerprint, second.PublicKeyFingerprint)
	}
	if !isVirtualMAC(first.HardwareFingerprint) {
		t.Fatalf("hardware fingerprint %q is not a virtual MAC", first.HardwareFingerprint)
	}
	if first.FactoryRegistrationSecret != "loaded" || first.BackendIdentityPresent {
		t.Fatalf("unexpected public status: %#v", first)
	}
	if err := writeFileAtomic(filepath.Join(stateDir, backendIdentityFilename), []byte("{}\n"), 0o600); err != nil {
		t.Fatalf("seed backend identity: %v", err)
	}
	third, err := ensureFactoryState(stateDir, secretPath)
	if err != nil {
		t.Fatalf("third factory start: %v", err)
	}
	if !third.BackendIdentityPresent {
		t.Fatalf("backend identity presence was not reported: %#v", third)
	}

	stateBytes, err := os.ReadFile(filepath.Join(stateDir, factoryStateFilename))
	if err != nil {
		t.Fatalf("read factory state: %v", err)
	}
	stateText := strings.ToLower(string(stateBytes))
	for _, forbidden := range []string{
		"test-factory-registration-secret",
		"device_code",
		"device_token",
		"mqtt_device_key",
		"mqtt_device_secret",
		"license",
		"user_binding",
	} {
		if strings.Contains(stateText, forbidden) {
			t.Fatalf("factory state contains forbidden value %q: %s", forbidden, stateText)
		}
	}
	assertFileMode(t, filepath.Join(stateDir, factoryStateFilename), 0o600)
	assertFileMode(t, filepath.Join(stateDir, privateKeyFilename), 0o600)
}

func TestFactoryStateCreatesDistinctSimulatedDevices(t *testing.T) {
	root := t.TempDir()
	secretPath := writeTestFactorySecret(t, root, 0o600)
	first, err := ensureFactoryState(filepath.Join(root, "device-001"), secretPath)
	if err != nil {
		t.Fatalf("create first device: %v", err)
	}
	second, err := ensureFactoryState(filepath.Join(root, "device-002"), secretPath)
	if err != nil {
		t.Fatalf("create second device: %v", err)
	}
	if first.HardwareFingerprint == second.HardwareFingerprint {
		t.Fatalf("two simulated devices share hardware fingerprint %q", first.HardwareFingerprint)
	}
	if first.PublicKeyFingerprint == second.PublicKeyFingerprint {
		t.Fatalf("two simulated devices share public key fingerprint %q", first.PublicKeyFingerprint)
	}
}

func TestFactoryStateRejectsPermissiveSecretFile(t *testing.T) {
	root := t.TempDir()
	secretPath := writeTestFactorySecret(t, root, 0o644)
	_, err := ensureFactoryState(filepath.Join(root, "device-001"), secretPath)
	if err == nil || !strings.Contains(err.Error(), "permissions") {
		t.Fatalf("error = %v, want restrictive permission failure", err)
	}
}

func TestFactoryStateRejectsPartialIdentity(t *testing.T) {
	root := t.TempDir()
	secretPath := writeTestFactorySecret(t, root, 0o600)
	stateDir := filepath.Join(root, "device-001")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatalf("create state directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, factoryStateFilename), []byte("{}\n"), 0o600); err != nil {
		t.Fatalf("seed partial state: %v", err)
	}
	_, err := ensureFactoryState(stateDir, secretPath)
	if err == nil || !strings.Contains(err.Error(), "partial factory identity") {
		t.Fatalf("error = %v, want partial identity failure", err)
	}
}

func writeTestFactorySecret(t *testing.T, root string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(root, "factory-registration.secret")
	if err := os.WriteFile(path, []byte("test-factory-registration-secret\n"), mode); err != nil {
		t.Fatalf("write factory secret: %v", err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("chmod factory secret: %v", err)
	}
	return path
}

func assertFileMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if info.Mode().Perm() != want {
		t.Fatalf("mode for %s = %04o, want %04o", path, info.Mode().Perm(), want)
	}
}
