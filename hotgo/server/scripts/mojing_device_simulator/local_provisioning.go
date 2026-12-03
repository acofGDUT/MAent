package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const provisioningStateFilename = "provisioning-state.json"

type localProvisioningServer struct {
	stateDir string
	now      func() time.Time
	mu       sync.Mutex
}

type localCommand struct {
	CommandID string          `json:"command_id"`
	Command   string          `json:"cmd"`
	Timestamp int64           `json:"timestamp"`
	Data      json.RawMessage `json:"data,omitempty"`
}

type localResponse struct {
	CommandID string `json:"command_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Result    any    `json:"result,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

type setWifiData struct {
	SSID             string `json:"ssid"`
	PSK              string `json:"psk"`
	PairingSessionID string `json:"pairing_session_id"`
	PairingToken     string `json:"pairing_token"`
}

type provisioningState struct {
	SchemaVersion    int       `json:"schema_version"`
	Stage            string    `json:"stage"`
	SSID             string    `json:"ssid"`
	PSK              string    `json:"psk"`
	PairingSessionID string    `json:"pairing_session_id"`
	PairingToken     string    `json:"pairing_token"`
	ReceivedAt       time.Time `json:"received_at"`
}

type wifiScanResult struct {
	Completed   bool          `json:"completed"`
	Count       int           `json:"count"`
	Interface   string        `json:"interface"`
	WifiHotList []wifiNetwork `json:"wifi_hot_list"`
}

type wifiNetwork struct {
	BSSID       string   `json:"bssid"`
	Flags       []string `json:"flags"`
	Frequency   int      `json:"frequency"`
	SignalLevel int      `json:"signal_level"`
	SSID        string   `json:"ssid"`
}

func newLocalProvisioningServer(stateDir string) *localProvisioningServer {
	return &localProvisioningServer{
		stateDir: stateDir,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func (s *localProvisioningServer) serve(listener net.Listener) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer conn.Close()
			_ = s.handleConnection(conn)
		}()
	}
}

func (s *localProvisioningServer) handleConnection(conn net.Conn) error {
	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)
	for {
		var command localCommand
		if err := decoder.Decode(&command); err != nil {
			return err
		}

		response := s.handleCommand(command)
		if err := encoder.Encode(response); err != nil {
			return err
		}
	}
}

func (s *localProvisioningServer) handleCommand(command localCommand) localResponse {
	response := localResponse{
		CommandID: command.CommandID,
		Status:    "success",
		Message:   "command_completed",
		Timestamp: s.now().UnixMilli(),
	}
	if strings.TrimSpace(command.CommandID) == "" {
		response.Status = "error"
		response.Message = "command_id_required"
		return response
	}

	switch command.Command {
	case "heartbeat":
		response.Message = "heartbeat_ack"
	case "scan_wifi":
		response.Message = "wifi_scan_completed"
		response.Result = simulatedWifiScanResult()
	case "set_wifi":
		var data setWifiData
		if len(command.Data) == 0 {
			response.Status = "error"
			response.Message = "set_wifi_data_required"
			return response
		}
		if err := json.Unmarshal(command.Data, &data); err != nil {
			response.Status = "error"
			response.Message = "invalid_set_wifi_data"
			return response
		}
		if err := validateSetWifiData(data); err != nil {
			response.Status = "error"
			response.Message = err.Error()
			return response
		}
		if err := s.persistProvisioningState(data); err != nil {
			response.Status = "error"
			response.Message = "persist_wifi_configuration_failed"
			return response
		}
		response.Message = "wifi_configuration_received"
	default:
		response.Status = "error"
		response.Message = "unknown_command"
	}
	return response
}

func validateSetWifiData(data setWifiData) error {
	if strings.TrimSpace(data.SSID) == "" {
		return errors.New("ssid_required")
	}
	if strings.TrimSpace(data.PairingSessionID) == "" {
		return errors.New("pairing_session_id_required")
	}
	if strings.TrimSpace(data.PairingToken) == "" {
		return errors.New("pairing_token_required")
	}
	return nil
}

func (s *localProvisioningServer) persistProvisioningState(data setWifiData) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := provisioningState{
		SchemaVersion:    1,
		Stage:            "wifi_sent",
		SSID:             data.SSID,
		PSK:              data.PSK,
		PairingSessionID: data.PairingSessionID,
		PairingToken:     data.PairingToken,
		ReceivedAt:       s.now(),
	}
	encoded, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode provisioning state: %w", err)
	}
	encoded = append(encoded, '\n')
	if err := writeFileAtomic(filepath.Join(s.stateDir, provisioningStateFilename), encoded, 0o600); err != nil {
		return fmt.Errorf("persist provisioning state: %w", err)
	}
	return nil
}

func simulatedWifiScanResult() wifiScanResult {
	networks := []wifiNetwork{
		{
			BSSID:       "02:00:00:00:00:01",
			Flags:       []string{"WPA2-PSK-CCMP"},
			Frequency:   2412,
			SignalLevel: -42,
			SSID:        "Acceptance-WiFi",
		},
		{
			BSSID:       "02:00:00:00:00:02",
			Flags:       []string{},
			Frequency:   2437,
			SignalLevel: -68,
			SSID:        "Acceptance-Open",
		},
	}
	return wifiScanResult{
		Completed:   true,
		Count:       len(networks),
		Interface:   "wlan0",
		WifiHotList: networks,
	}
}
