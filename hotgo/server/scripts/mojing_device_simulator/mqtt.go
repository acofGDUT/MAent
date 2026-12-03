package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type mqttDeviceIdentity struct {
	DeviceID      string
	DeviceCode    string
	IoTCoreID     string
	DeviceKey     string
	DeviceSecret  string
	AuthAlgorithm string
	BrokerHost    string
	BrokerPort    int
	UseTLS        bool
	CommandTopic  string
	ResponseTopic string
	StatusTopic   string
	QOS           byte
}

type mqttOnlineStatus struct {
	Stage             string `json:"stage"`
	DeviceID          string `json:"device_id"`
	DeviceCode        string `json:"device_code"`
	BrokerConnected   bool   `json:"broker_connected"`
	CommandSubscribed bool   `json:"command_subscribed"`
	StatusPublished   bool   `json:"status_published"`
}

type mqttAuthInfo struct {
	ClientID string
	Username string
	Password string
}

type mqttDeviceSession interface {
	Subscribe(context.Context, string, byte, mqttDeviceMessageHandler) error
	Publish(context.Context, string, byte, []byte) error
	Disconnect()
}

type mqttDeviceMessageHandler func(topic string, payload []byte)

type mqttControlDevice struct {
	mu                  sync.Mutex
	volumePercent       int
	brightnessPercent   int
	colorTempPercent    int
	firmwareVersion     string
	firmwareVersionCode int
	stateDir            string
	backendBaseURL      string
	deviceID            string
	deviceToken         string
	httpClient          *http.Client
}

type firmwareState struct {
	SchemaVersion   int       `json:"schema_version"`
	FirmwareVersion string    `json:"firmware_version"`
	VersionCode     int       `json:"version_code"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type mqttControlCommand struct {
	CommandID string         `json:"command_id"`
	Command   string         `json:"cmd"`
	Data      map[string]any `json:"data"`
}

var mqttStatusHeartbeatInterval = 5 * time.Minute
var mqttFirmwareInstallDelay = 500 * time.Millisecond
var mqttUnbindDisconnectDelay = time.Second
var mqttFailureCommandID string
var mqttDelayedCommandID string
var mqttDelayedResponseDelay time.Duration

const firmwareStateFilename = "firmware-state.json"

type mqttLightPreset struct {
	colorTempKelvin int
	brightness      int
}

var mqttLightPresets = map[string]mqttLightPreset{
	"commute":        {colorTempKelvin: 4000, brightness: 80},
	"energetic":      {colorTempKelvin: 5000, brightness: 90},
	"dating":         {colorTempKelvin: 3000, brightness: 60},
	"streaming":      {colorTempKelvin: 5600, brightness: 95},
	"skincare":       {colorTempKelvin: 3500, brightness: 70},
	"banquet":        {colorTempKelvin: 2700, brightness: 50},
	"makeup_removal": {colorTempKelvin: 4000, brightness: 85},
	"reading":        {colorTempKelvin: 4500, brightness: 75},
}

var openMQTTDeviceSession = newPahoMQTTDeviceSession

func startMQTTOnline(stateDir string, timeout time.Duration) (mqttOnlineStatus, func(), error) {
	identity, err := loadMQTTDeviceIdentity(filepath.Join(stateDir, backendIdentityFilename))
	if err != nil {
		return mqttOnlineStatus{}, nil, err
	}
	session, err := openMQTTDeviceSession(identity, timeout)
	if err != nil {
		return mqttOnlineStatus{}, nil, fmt.Errorf("connect Baidu MQTT broker: %w", err)
	}
	disconnect := session.Disconnect
	if err := session.Subscribe(context.Background(), identity.CommandTopic, identity.QOS, nil); err != nil {
		disconnect()
		return mqttOnlineStatus{}, nil, fmt.Errorf("subscribe device command topic: %w", err)
	}
	payload, err := json.Marshal(map[string]any{
		"status":           "online",
		"mqtt_state":       "connected",
		"battery_level":    88,
		"signal_strength":  92,
		"firmware_version": "simulator-0.3.0",
		"timestamp":        time.Now().UnixMilli(),
		"trace_id":         "device-simulator-mqtt-online-" + identity.DeviceCode,
	})
	if err != nil {
		disconnect()
		return mqttOnlineStatus{}, nil, errors.New("encode MQTT status payload")
	}
	if err := session.Publish(context.Background(), identity.StatusTopic, identity.QOS, payload); err != nil {
		disconnect()
		return mqttOnlineStatus{}, nil, fmt.Errorf("publish device status: %w", err)
	}
	return mqttOnlineStatus{
		Stage:             "mqtt_online",
		DeviceID:          identity.DeviceID,
		DeviceCode:        identity.DeviceCode,
		BrokerConnected:   true,
		CommandSubscribed: true,
		StatusPublished:   true,
	}, disconnect, nil
}

func startMQTTControl(stateDir string, timeout time.Duration) (mqttOnlineStatus, func(), error) {
	return startMQTTControlWithBackend(stateDir, "", timeout)
}

func startMQTTControlWithBackend(stateDir, backendBaseURL string, timeout time.Duration) (mqttOnlineStatus, func(), error) {
	identity, err := loadMQTTDeviceIdentity(filepath.Join(stateDir, backendIdentityFilename))
	if err != nil {
		return mqttOnlineStatus{}, nil, err
	}
	session, err := openMQTTDeviceSession(identity, timeout)
	if err != nil {
		return mqttOnlineStatus{}, nil, fmt.Errorf("connect Baidu MQTT broker: %w", err)
	}
	heartbeatCtx, stopHeartbeat := context.WithCancel(context.Background())
	var disconnectOnce sync.Once
	disconnect := func() {
		disconnectOnce.Do(func() {
			stopHeartbeat()
			session.Disconnect()
		})
	}
	device, err := newMQTTControlDeviceFromState(stateDir)
	if err != nil {
		disconnect()
		return mqttOnlineStatus{}, nil, err
	}
	if strings.TrimSpace(backendBaseURL) != "" {
		registration, token, authErr := loadRegisteredDeviceAuth(filepath.Join(stateDir, backendIdentityFilename))
		if authErr != nil {
			disconnect()
			return mqttOnlineStatus{}, nil, authErr
		}
		device.backendBaseURL = strings.TrimRight(strings.TrimSpace(backendBaseURL), "/")
		device.deviceID = registration.DeviceID
		device.deviceToken = token
	}
	handler := func(_ string, payload []byte) {
		device.handleCommandFlow(context.Background(), payload, func(response map[string]any) {
			encoded, encodeErr := json.Marshal(response)
			if encodeErr == nil {
				if publishErr := session.Publish(context.Background(), identity.ResponseTopic, identity.QOS, encoded); publishErr == nil &&
					gMapText(response, "command") == "user_unbind" && gMapText(response, "status") == "success" {
					go func() {
						time.Sleep(mqttUnbindDisconnectDelay)
						disconnect()
					}()
				}
			}
		})
	}
	if err := session.Subscribe(context.Background(), identity.CommandTopic, identity.QOS, handler); err != nil {
		disconnect()
		return mqttOnlineStatus{}, nil, fmt.Errorf("subscribe device command topic: %w", err)
	}
	if err := publishMQTTControlStatus(session, identity, device); err != nil {
		disconnect()
		return mqttOnlineStatus{}, nil, fmt.Errorf("publish initial device status: %w", err)
	}
	go func() {
		ticker := time.NewTicker(mqttStatusHeartbeatInterval)
		defer ticker.Stop()
		for {
			select {
			case <-heartbeatCtx.Done():
				return
			case <-ticker.C:
				_ = publishMQTTControlStatus(session, identity, device)
			}
		}
	}()
	return mqttOnlineStatus{
		Stage:             "device_control_ready",
		DeviceID:          identity.DeviceID,
		DeviceCode:        identity.DeviceCode,
		BrokerConnected:   true,
		CommandSubscribed: true,
		StatusPublished:   true,
	}, disconnect, nil
}

func gMapText(values map[string]any, key string) string {
	value, _ := values[key].(string)
	return strings.TrimSpace(value)
}

func publishMQTTControlStatus(session mqttDeviceSession, identity mqttDeviceIdentity, device *mqttControlDevice) error {
	device.mu.Lock()
	payload := map[string]any{
		"status": "online", "mqtt_state": "connected", "battery_level": 88, "signal_strength": 92,
		"firmware_version": device.firmwareVersion, "version_code": device.firmwareVersionCode,
		"current_volume":     device.volumePercent,
		"current_brightness": device.brightnessPercent, "color_temp_percentage": device.colorTempPercent,
		"timestamp": time.Now().UnixMilli(),
	}
	device.mu.Unlock()
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return session.Publish(context.Background(), identity.StatusTopic, identity.QOS, encoded)
}

func buildMQTTControlResponse(payload []byte) map[string]any {
	return newMQTTControlDevice().handleCommand(payload)
}

func newMQTTControlDevice() *mqttControlDevice {
	return &mqttControlDevice{
		volumePercent: 50, brightnessPercent: 50, colorTempPercent: 50,
		firmwareVersion: "simulator-0.5.0", firmwareVersionCode: 5,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func newMQTTControlDeviceFromState(stateDir string) (*mqttControlDevice, error) {
	device := newMQTTControlDevice()
	device.stateDir = stateDir
	path := filepath.Join(stateDir, firmwareStateFilename)
	encoded, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return device, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read firmware state: %w", err)
	}
	var state firmwareState
	if err := json.Unmarshal(encoded, &state); err != nil {
		return nil, errors.New("decode firmware state")
	}
	if state.SchemaVersion != 1 || strings.TrimSpace(state.FirmwareVersion) == "" || state.VersionCode <= 0 {
		return nil, errors.New("firmware state is invalid")
	}
	device.firmwareVersion = strings.TrimSpace(state.FirmwareVersion)
	device.firmwareVersionCode = state.VersionCode
	return device, nil
}

func (d *mqttControlDevice) persistFirmwareState(versionName string, versionCode int) error {
	if strings.TrimSpace(d.stateDir) == "" {
		return nil
	}
	encoded, err := json.MarshalIndent(firmwareState{
		SchemaVersion: 1, FirmwareVersion: versionName, VersionCode: versionCode, UpdatedAt: time.Now().UTC(),
	}, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	if err := writeFileAtomic(filepath.Join(d.stateDir, firmwareStateFilename), encoded, 0o600); err != nil {
		return fmt.Errorf("write firmware state: %w", err)
	}
	return nil
}

func (d *mqttControlDevice) handleCommand(payload []byte) map[string]any {
	d.mu.Lock()
	defer d.mu.Unlock()
	command, ok := decodeMQTTControlCommand(payload)
	if !ok {
		return nil
	}
	response := map[string]any{
		"command_id": command.CommandID,
		"command":    command.Command,
		"status":     "failed",
		"message":    "unsupported_command",
		"result":     map[string]any{},
		"timestamp":  time.Now().UnixMilli(),
	}
	switch command.Command {
	case "volume_set":
		percentage, ok := commandInt(command.Data, "percentage", 0, 100)
		if !ok {
			response["message"] = "invalid_percentage"
			return response
		}
		d.volumePercent = percentage
	case "volume_up", "volume_down":
		step, ok := commandInt(command.Data, "step", 1, 100)
		if !ok {
			response["message"] = "invalid_step"
			return response
		}
		if command.Command == "volume_up" {
			d.volumePercent = clampPercent(d.volumePercent + step)
		} else {
			d.volumePercent = clampPercent(d.volumePercent - step)
		}
	case "light_brightness_set":
		percentage, ok := commandInt(command.Data, "percentage", 0, 100)
		if !ok {
			response["message"] = "invalid_percentage"
			return response
		}
		d.brightnessPercent = percentage
		response["status"] = "success"
		response["message"] = command.Command + "_completed"
		response["result"] = map[string]any{"current_brightness": d.brightnessPercent}
		return response
	case "light_brightness_up", "light_brightness_down":
		step, ok := commandInt(command.Data, "step", 1, 100)
		if !ok {
			response["message"] = "invalid_step"
			return response
		}
		if command.Command == "light_brightness_up" {
			d.brightnessPercent = clampPercent(d.brightnessPercent + step)
		} else {
			d.brightnessPercent = clampPercent(d.brightnessPercent - step)
		}
		response["status"] = "success"
		response["message"] = command.Command + "_completed"
		response["result"] = map[string]any{"current_brightness": d.brightnessPercent}
		return response
	case "light_color_temp":
		mode, _ := command.Data["mode"].(string)
		_, hasPercentage := command.Data["percentage"]
		if (mode != "") == hasPercentage {
			response["message"] = "invalid_color_temperature"
			return response
		}
		result := map[string]any{}
		if mode != "" {
			percentages := map[string]int{"warm": 0, "mixed": 50, "cool": 100}
			percentage, ok := percentages[mode]
			if !ok {
				response["message"] = "invalid_color_temperature_mode"
				return response
			}
			d.colorTempPercent = percentage
			result["mode"] = mode
		} else {
			percentage, ok := commandInt(command.Data, "percentage", 0, 100)
			if !ok {
				response["message"] = "invalid_color_temperature_percentage"
				return response
			}
			d.colorTempPercent = percentage
		}
		result["color_temp_percentage"] = d.colorTempPercent
		response["status"] = "success"
		response["message"] = command.Command + "_completed"
		response["result"] = result
		return response
	case "light_preset_mode":
		mode, _ := command.Data["mode"].(string)
		preset, ok := mqttLightPresets[mode]
		if !ok {
			response["message"] = "invalid_preset_mode"
			return response
		}
		d.brightnessPercent = preset.brightness
		response["status"] = "success"
		response["message"] = command.Command + "_completed"
		response["result"] = map[string]any{
			"mode":               mode,
			"color_temp_kelvin":  preset.colorTempKelvin,
			"current_brightness": d.brightnessPercent,
		}
		return response
	case "set_idle_timeout":
		minutes, ok := commandInt(command.Data, "minutes", 1, 1440)
		if !ok {
			response["message"] = "invalid_idle_timeout"
			return response
		}
		response["status"] = "success"
		response["message"] = command.Command + "_completed"
		response["result"] = map[string]any{"minutes": minutes}
		return response
	case "user_unbind":
		if err := d.clearUserRuntimeState(); err != nil {
			response["message"] = "local_unbind_cleanup_failed"
			return response
		}
		response["status"] = "success"
		response["message"] = "user_unbind_completed"
		response["result"] = map[string]any{
			"backend_identity_cleared":  true,
			"network_pairing_cleared":   true,
			"factory_identity_retained": true,
			"license_retained":          true,
		}
		return response
	case "leaveRoom":
		response["status"] = "success"
		response["message"] = "leave_room_completed"
		response["result"] = map[string]any{"left_room": true, "reason": commandString(command.Data, "reason")}
		return response
	case "capture_photo":
		response["message"] = "capture_photo_requires_upload_flow"
		return response
	case "firmware_update":
		response["message"] = "firmware_update_requires_two_phase_flow"
		response["result"] = map[string]any{
			"firmware_release_id": commandString(command.Data, "firmware_release_id"),
			"version_name":        commandString(command.Data, "version_name"),
		}
		return response
	default:
		return response
	}
	response["status"] = "success"
	response["message"] = command.Command + "_completed"
	response["result"] = map[string]any{"current_volume": d.volumePercent}
	return response
}

func (d *mqttControlDevice) clearUserRuntimeState() error {
	if strings.TrimSpace(d.stateDir) == "" {
		return nil
	}
	for _, filename := range []string{backendIdentityFilename, provisioningStateFilename} {
		if err := os.Remove(filepath.Join(d.stateDir, filename)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	d.deviceID = ""
	d.deviceToken = ""
	return nil
}

func decodeMQTTControlCommand(payload []byte) (mqttControlCommand, bool) {
	var command mqttControlCommand
	if json.Unmarshal(payload, &command) != nil || strings.TrimSpace(command.CommandID) == "" || strings.TrimSpace(command.Command) == "" {
		return mqttControlCommand{}, false
	}
	if command.Data == nil {
		command.Data = map[string]any{}
	}
	return command, true
}

func (d *mqttControlDevice) handleCommandFlow(ctx context.Context, payload []byte, publish func(map[string]any)) {
	command, ok := decodeMQTTControlCommand(payload)
	if !ok {
		return
	}
	if command.CommandID == mqttDelayedCommandID && mqttDelayedResponseDelay > 0 {
		time.Sleep(mqttDelayedResponseDelay)
	}
	if command.CommandID == mqttFailureCommandID {
		publish(commandResponse(command, "failed", "simulated_device_failure", map[string]any{"current_volume": 99}))
		return
	}
	switch command.Command {
	case "capture_photo":
		publish(d.executeCapturePhoto(ctx, command))
	case "firmware_update":
		publish(commandResponse(command, "accepted", "firmware_update_accepted", map[string]any{"version_name": commandString(command.Data, "version_name")}))
		if mqttFirmwareInstallDelay > 0 {
			time.Sleep(mqttFirmwareInstallDelay)
		}
		publish(d.executeFirmwareUpdate(ctx, command))
	default:
		if response := d.handleCommand(payload); response != nil {
			publish(response)
		}
	}
}

func commandResponse(command mqttControlCommand, status, message string, result map[string]any) map[string]any {
	return map[string]any{
		"command_id": command.CommandID, "command": command.Command, "status": status,
		"message": message, "result": result, "timestamp": time.Now().UnixMilli(),
	}
}

func (d *mqttControlDevice) executeCapturePhoto(ctx context.Context, command mqttControlCommand) map[string]any {
	uploadURL := commandString(command.Data, "upload_url")
	if uploadURL == "" {
		return commandResponse(command, "failed", "upload_url_required", map[string]any{})
	}
	var encoded bytes.Buffer
	frame := image.NewRGBA(image.Rect(0, 0, 2, 2))
	frame.Set(0, 0, color.RGBA{R: 220, G: 180, B: 160, A: 255})
	frame.Set(1, 0, color.RGBA{R: 100, G: 140, B: 210, A: 255})
	frame.Set(0, 1, color.RGBA{R: 240, G: 220, B: 200, A: 255})
	frame.Set(1, 1, color.RGBA{R: 70, G: 80, B: 90, A: 255})
	if err := jpeg.Encode(&encoded, frame, &jpeg.Options{Quality: 85}); err != nil {
		return commandResponse(command, "failed", "camera_encode_failed", map[string]any{})
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(encoded.Bytes()))
	if err != nil {
		return commandResponse(command, "failed", "upload_request_invalid", map[string]any{})
	}
	request.Header.Set("Content-Type", "image/jpeg")
	response, err := d.httpClient.Do(request)
	if err != nil {
		return commandResponse(command, "failed", "photo_upload_failed", map[string]any{})
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return commandResponse(command, "failed", "photo_upload_rejected", map[string]any{})
	}
	return commandResponse(command, "success", "capture_photo_uploaded", map[string]any{})
}

func (d *mqttControlDevice) executeFirmwareUpdate(ctx context.Context, command mqttControlCommand) map[string]any {
	downloadURL := commandString(command.Data, "download_url")
	expectedMD5 := strings.ToLower(commandString(command.Data, "file_md5"))
	expectedSize, sizeOK := commandInt(command.Data, "file_size", 1, 64<<20)
	if downloadURL == "" || expectedMD5 == "" || !sizeOK {
		return commandResponse(command, "failed", "firmware_metadata_invalid", map[string]any{})
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return commandResponse(command, "failed", "firmware_download_url_invalid", map[string]any{})
	}
	response, err := d.httpClient.Do(request)
	if err != nil {
		return commandResponse(command, "failed", "firmware_download_failed", map[string]any{})
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return commandResponse(command, "failed", "firmware_download_rejected", map[string]any{})
	}
	firmware, err := io.ReadAll(io.LimitReader(response.Body, int64(expectedSize)+1))
	if err != nil || len(firmware) != expectedSize {
		return commandResponse(command, "failed", "firmware_size_mismatch", map[string]any{})
	}
	sum := md5.Sum(firmware)
	if hex.EncodeToString(sum[:]) != expectedMD5 {
		return commandResponse(command, "failed", "firmware_md5_mismatch", map[string]any{})
	}
	versionName := commandString(command.Data, "version_name")
	versionCode, versionCodeOK := commandInt(command.Data, "version_code", 1, 1<<30)
	if versionName == "" || !versionCodeOK {
		return commandResponse(command, "failed", "firmware_version_invalid", map[string]any{})
	}
	if err := d.persistFirmwareState(versionName, versionCode); err != nil {
		return commandResponse(command, "failed", "firmware_state_persist_failed", map[string]any{})
	}
	d.mu.Lock()
	d.firmwareVersion = versionName
	d.firmwareVersionCode = versionCode
	d.mu.Unlock()
	return commandResponse(command, "success", "firmware_update_completed", map[string]any{"version_name": versionName, "version_code": versionCode})
}

func commandInt(data map[string]any, key string, min, max int) (int, bool) {
	value, ok := data[key].(float64)
	if !ok || value != float64(int(value)) || value < float64(min) || value > float64(max) {
		return 0, false
	}
	return int(value), true
}

func commandString(data map[string]any, key string) string {
	value, _ := data[key].(string)
	return strings.TrimSpace(value)
}

func clampPercent(value int) int {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func loadMQTTDeviceIdentity(path string) (mqttDeviceIdentity, error) {
	info, err := os.Stat(path)
	if err != nil {
		return mqttDeviceIdentity{}, fmt.Errorf("stat backend identity: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		return mqttDeviceIdentity{}, errors.New("backend identity must be a protected regular file")
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		return mqttDeviceIdentity{}, fmt.Errorf("read backend identity: %w", err)
	}
	var state backendIdentityState
	if err := json.Unmarshal(encoded, &state); err != nil {
		return mqttDeviceIdentity{}, errors.New("decode backend identity")
	}
	if state.SchemaVersion != 1 || state.Stage != "device_registered" || state.Registration.LifecycleState != "registered" {
		return mqttDeviceIdentity{}, errors.New("device registration is incomplete")
	}
	mqttFields := state.Registration.MQTT
	identity := mqttDeviceIdentity{
		DeviceID:      strings.TrimSpace(state.Registration.DeviceID),
		DeviceCode:    strings.TrimSpace(state.Registration.DeviceCode),
		IoTCoreID:     stringMapField(mqttFields, "iotcore_id"),
		DeviceKey:     stringMapField(mqttFields, "device_key"),
		DeviceSecret:  stringMapField(mqttFields, "device_secret"),
		AuthAlgorithm: strings.ToUpper(stringMapField(mqttFields, "auth_algorithm")),
		BrokerHost:    stringMapField(mqttFields, "broker_host"),
		BrokerPort:    intMapField(mqttFields, "broker_port"),
		UseTLS:        boolMapField(mqttFields, "use_tls"),
		CommandTopic:  stringMapField(mqttFields, "topic_command"),
		ResponseTopic: stringMapField(mqttFields, "topic_response"),
		StatusTopic:   stringMapField(mqttFields, "topic_status"),
		QOS:           byte(intMapField(mqttFields, "qos")),
	}
	if identity.IoTCoreID == "" {
		identity.IoTCoreID = inferIoTCoreID(identity.BrokerHost)
	}
	if identity.AuthAlgorithm == "" {
		identity.AuthAlgorithm = "MD5"
	}
	if identity.BrokerPort == 0 {
		identity.BrokerPort = 1884
	}
	if identity.CommandTopic == "" && identity.DeviceKey != "" {
		identity.CommandTopic = fmt.Sprintf("$iot/%s/user/command", identity.DeviceKey)
	}
	if identity.ResponseTopic == "" && identity.DeviceKey != "" {
		identity.ResponseTopic = fmt.Sprintf("$iot/%s/user/response", identity.DeviceKey)
	}
	if identity.StatusTopic == "" && identity.DeviceKey != "" {
		identity.StatusTopic = fmt.Sprintf("$iot/%s/user/status", identity.DeviceKey)
	}
	if identity.QOS == 0 {
		identity.QOS = 1
	}
	if identity.DeviceID == "" || identity.DeviceCode == "" || identity.IoTCoreID == "" || identity.DeviceKey == "" || identity.DeviceSecret == "" || identity.BrokerHost == "" {
		return mqttDeviceIdentity{}, errors.New("backend MQTT identity is incomplete")
	}
	if identity.AuthAlgorithm != "MD5" && identity.AuthAlgorithm != "SHA256" {
		return mqttDeviceIdentity{}, errors.New("backend MQTT auth algorithm is unsupported")
	}
	return identity, nil
}

func inferIoTCoreID(brokerHost string) string {
	brokerHost = strings.TrimSpace(brokerHost)
	if !strings.Contains(brokerHost, ".iot.") {
		return ""
	}
	core, _, _ := strings.Cut(brokerHost, ".")
	return core
}

func intMapField(values map[string]any, key string) int {
	switch value := values[key].(type) {
	case float64:
		return int(value)
	case int:
		return value
	case json.Number:
		parsed, _ := value.Int64()
		return int(parsed)
	default:
		return 0
	}
}

func boolMapField(values map[string]any, key string) bool {
	value, _ := values[key].(bool)
	return value
}

func baiduMQTTAuth(iotCoreID, deviceKey, deviceSecret, algorithm string) mqttAuthInfo {
	algorithm = strings.ToUpper(strings.TrimSpace(algorithm))
	if algorithm == "" {
		algorithm = "MD5"
	}
	clientID := deviceKey
	if len(clientID) > 23 {
		clientID = clientID[:23]
	}
	username := fmt.Sprintf("thingidp@%s|%s|0|%s", iotCoreID, deviceKey, algorithm)
	signContent := fmt.Sprintf("%s&0&%s%s", deviceKey, algorithm, deviceSecret)
	password := md5String(signContent)
	if algorithm == "SHA256" {
		mac := hmac.New(sha256.New, []byte(deviceSecret))
		_, _ = mac.Write([]byte(signContent))
		password = hex.EncodeToString(mac.Sum(nil))
	}
	return mqttAuthInfo{ClientID: clientID, Username: username, Password: password}
}

func md5String(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

type pahoMQTTDeviceSession struct {
	client  mqtt.Client
	timeout time.Duration
}

func newPahoMQTTDeviceSession(identity mqttDeviceIdentity, timeout time.Duration) (mqttDeviceSession, error) {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	auth := baiduMQTTAuth(identity.IoTCoreID, identity.DeviceKey, identity.DeviceSecret, identity.AuthAlgorithm)
	scheme := "tcp"
	if identity.UseTLS || identity.BrokerPort == 1884 {
		scheme = "ssl"
	}
	options := mqtt.NewClientOptions()
	options.AddBroker(fmt.Sprintf("%s://%s:%d", scheme, identity.BrokerHost, identity.BrokerPort))
	options.SetClientID(auth.ClientID)
	options.SetUsername(auth.Username)
	options.SetPassword(auth.Password)
	options.SetCleanSession(false)
	options.SetAutoReconnect(true)
	options.SetConnectTimeout(timeout)
	options.SetKeepAlive(60 * time.Second)
	options.SetProtocolVersion(4)
	if scheme == "ssl" {
		options.SetTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12, ServerName: identity.BrokerHost})
	}
	client := mqtt.NewClient(options)
	if err := waitMQTTToken(context.Background(), client.Connect(), timeout); err != nil {
		return nil, err
	}
	return &pahoMQTTDeviceSession{client: client, timeout: timeout}, nil
}

func (s *pahoMQTTDeviceSession) Subscribe(ctx context.Context, topic string, qos byte, handler mqttDeviceMessageHandler) error {
	return waitMQTTToken(ctx, s.client.Subscribe(topic, qos, func(_ mqtt.Client, message mqtt.Message) {
		if handler != nil {
			handler(message.Topic(), append([]byte(nil), message.Payload()...))
		}
	}), s.timeout)
}

func (s *pahoMQTTDeviceSession) Publish(ctx context.Context, topic string, qos byte, payload []byte) error {
	return waitMQTTToken(ctx, s.client.Publish(topic, qos, false, payload), s.timeout)
}

func (s *pahoMQTTDeviceSession) Disconnect() {
	if s.client != nil && s.client.IsConnected() {
		s.client.Disconnect(250)
	}
}

func waitMQTTToken(ctx context.Context, token mqtt.Token, timeout time.Duration) error {
	done := make(chan struct{})
	go func() {
		token.Wait()
		close(done)
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return token.Error()
	case <-time.After(timeout):
		return fmt.Errorf("MQTT operation timed out after %s", timeout)
	}
}
