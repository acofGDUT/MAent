package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLocalProvisioningTCPHandlesFragmentedAndCoalescedCommands(t *testing.T) {
	stateDir, address, stop := startTestProvisioningServer(t)
	defer stop()

	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatalf("dial provisioning server: %v", err)
	}
	defer conn.Close()
	reader := bufio.NewReader(conn)

	scan := `{"cmd":"scan_wifi","timestamp":1,"command_id":"cmd-scan"}`
	if _, err := conn.Write([]byte(scan[:17])); err != nil {
		t.Fatalf("write first scan fragment: %v", err)
	}
	if _, err := conn.Write([]byte(scan[17:])); err != nil {
		t.Fatalf("write second scan fragment: %v", err)
	}
	scanResponse := readLocalResponse(t, reader)
	if scanResponse.CommandID != "cmd-scan" || scanResponse.Status != "success" {
		t.Fatalf("scan response = %#v", scanResponse)
	}
	result, ok := scanResponse.Result.(map[string]any)
	if !ok || result["count"] != float64(2) {
		t.Fatalf("scan result = %#v", scanResponse.Result)
	}

	coalesced := `{"cmd":"heartbeat","timestamp":2,"command_id":"cmd-heartbeat"}` +
		`{"cmd":"scan_wifi","timestamp":3,"command_id":"cmd-scan-2"}`
	if _, err := conn.Write([]byte(coalesced)); err != nil {
		t.Fatalf("write coalesced commands: %v", err)
	}
	first := readLocalResponse(t, reader)
	second := readLocalResponse(t, reader)
	if first.CommandID != "cmd-heartbeat" || second.CommandID != "cmd-scan-2" {
		t.Fatalf("coalesced response ids = %q, %q", first.CommandID, second.CommandID)
	}

	setWifi := `{"cmd":"set_wifi","timestamp":4,"command_id":"cmd-set","data":` +
		`{"ssid":"Acceptance-WiFi","psk":"do-not-log","pairing_session_id":"session-001","pairing_token":"token-001"}}`
	if _, err := conn.Write([]byte(setWifi)); err != nil {
		t.Fatalf("write set_wifi: %v", err)
	}
	setResponse := readLocalResponse(t, reader)
	if setResponse.CommandID != "cmd-set" || setResponse.Status != "success" || setResponse.Message != "wifi_configuration_received" {
		t.Fatalf("set_wifi response = %#v", setResponse)
	}

	statePath := filepath.Join(stateDir, provisioningStateFilename)
	stateBytes, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatalf("read provisioning state: %v", err)
	}
	var state provisioningState
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		t.Fatalf("decode provisioning state: %v", err)
	}
	if state.Stage != "wifi_sent" || state.SSID != "Acceptance-WiFi" || state.PSK != "do-not-log" ||
		state.PairingSessionID != "session-001" || state.PairingToken != "token-001" {
		t.Fatalf("provisioning state = %#v", state)
	}
	assertFileMode(t, statePath, 0o600)
}

func TestLocalProvisioningTCPRejectsSetWifiWithoutPairingMaterial(t *testing.T) {
	_, address, stop := startTestProvisioningServer(t)
	defer stop()

	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatalf("dial provisioning server: %v", err)
	}
	defer conn.Close()
	reader := bufio.NewReader(conn)

	request := `{"cmd":"set_wifi","timestamp":1,"command_id":"cmd-set","data":{"ssid":"Acceptance-WiFi","psk":"secret"}}`
	if _, err := conn.Write([]byte(request)); err != nil {
		t.Fatalf("write set_wifi: %v", err)
	}
	response := readLocalResponse(t, reader)
	if response.Status != "error" || response.Message != "pairing_session_id_required" {
		t.Fatalf("response = %#v", response)
	}
}

func TestFactoryStatusExposesStableLocalProvisioningIdentity(t *testing.T) {
	root := t.TempDir()
	secretPath := writeTestFactorySecret(t, root, 0o600)
	status, err := ensureFactoryState(filepath.Join(root, "device-001"), secretPath)
	if err != nil {
		t.Fatalf("create factory state: %v", err)
	}
	if status.DeviceSN != status.HardwareFingerprint {
		t.Fatalf("device_sn = %q, hardware fingerprint = %q", status.DeviceSN, status.HardwareFingerprint)
	}
	wantSSID := "MoJing_" + status.DeviceSN + "_AP"
	if status.APSSID != wantSSID || status.APIP != "192.168.4.1" || status.TCPPort != 9999 {
		t.Fatalf("local provisioning identity = %#v", status)
	}
}

func startTestProvisioningServer(t *testing.T) (string, string, func()) {
	t.Helper()
	root := t.TempDir()
	stateDir := filepath.Join(root, "device-001")
	secretPath := writeTestFactorySecret(t, root, 0o600)
	if _, err := ensureFactoryState(stateDir, secretPath); err != nil {
		t.Fatalf("create factory state: %v", err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	server := newLocalProvisioningServer(stateDir)
	server.now = func() time.Time { return time.UnixMilli(1700000000000).UTC() }
	done := make(chan error, 1)
	go func() {
		done <- server.serve(listener)
	}()
	stop := func() {
		if err := listener.Close(); err != nil && !strings.Contains(err.Error(), "closed network connection") {
			t.Errorf("close listener: %v", err)
		}
		select {
		case err := <-done:
			if err != nil && !strings.Contains(err.Error(), "closed network connection") && !strings.Contains(err.Error(), "use of closed network connection") {
				t.Errorf("serve stopped: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("server did not stop")
		}
	}
	return stateDir, listener.Addr().String(), stop
}

func readLocalResponse(t *testing.T, reader *bufio.Reader) localResponse {
	t.Helper()
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read newline-delimited response: %v", err)
	}
	if !strings.HasSuffix(line, "\n") {
		t.Fatalf("response is not newline-delimited: %q", line)
	}
	var response localResponse
	if err := json.Unmarshal([]byte(line), &response); err != nil {
		t.Fatalf("decode response %s: %v", fmt.Sprintf("%q", line), err)
	}
	return response
}
