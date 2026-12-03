package main

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadMQTTDeviceIdentityUsesRegistrationContract(t *testing.T) {
	stateDir := writeMQTTIdentityForTest(t, map[string]any{
		"iotcore_id":     "core-001",
		"device_key":     "mqtt-device-001",
		"device_secret":  "mqtt-secret-001",
		"auth_algorithm": "SHA256",
		"broker_host":    "core-001.iot.gz.baidubce.com",
		"broker_port":    1884,
		"use_tls":        true,
		"topic_command":  "$iot/mqtt-device-001/user/command",
		"topic_status":   "$iot/mqtt-device-001/user/status",
		"qos":            1,
	})
	identity, err := loadMQTTDeviceIdentity(filepath.Join(stateDir, backendIdentityFilename))
	if err != nil {
		t.Fatalf("load MQTT identity: %v", err)
	}
	if identity.IoTCoreID != "core-001" || identity.AuthAlgorithm != "SHA256" || identity.StatusTopic != "$iot/mqtt-device-001/user/status" {
		t.Fatalf("identity = %#v", identity)
	}
}

func TestLoadMQTTDeviceIdentitySupportsStage03LegacyEnvelope(t *testing.T) {
	stateDir := writeMQTTIdentityForTest(t, map[string]any{
		"device_key":    "mqtt-device-legacy",
		"device_secret": "mqtt-secret-legacy",
		"broker_host":   "legacycore.iot.gz.baidubce.com",
		"broker_port":   1884,
		"use_tls":       true,
	})
	identity, err := loadMQTTDeviceIdentity(filepath.Join(stateDir, backendIdentityFilename))
	if err != nil {
		t.Fatalf("load legacy MQTT identity: %v", err)
	}
	if identity.IoTCoreID != "legacycore" || identity.AuthAlgorithm != "MD5" || identity.QOS != 1 {
		t.Fatalf("legacy identity = %#v", identity)
	}
}

func TestStartMQTTOnlineSubscribesAndPublishesWithoutLeakingCredentials(t *testing.T) {
	stateDir := writeMQTTIdentityForTest(t, map[string]any{
		"iotcore_id":     "core-001",
		"device_key":     "mqtt-device-001",
		"device_secret":  "mqtt-secret-001",
		"auth_algorithm": "MD5",
		"broker_host":    "core-001.iot.gz.baidubce.com",
		"broker_port":    1884,
		"use_tls":        true,
		"topic_command":  "$iot/mqtt-device-001/user/command",
		"qos":            1,
	})
	fake := &fakeMQTTSession{}
	previous := openMQTTDeviceSession
	openMQTTDeviceSession = func(identity mqttDeviceIdentity, timeout time.Duration) (mqttDeviceSession, error) {
		if identity.DeviceSecret != "mqtt-secret-001" || timeout != 2*time.Second {
			t.Fatalf("open identity=%#v timeout=%s", identity, timeout)
		}
		return fake, nil
	}
	t.Cleanup(func() { openMQTTDeviceSession = previous })

	status, disconnect, err := startMQTTOnline(stateDir, 2*time.Second)
	if err != nil {
		t.Fatalf("start MQTT online: %v", err)
	}
	disconnect()
	if !status.BrokerConnected || !status.CommandSubscribed || !status.StatusPublished || status.Stage != "mqtt_online" {
		t.Fatalf("status = %#v", status)
	}
	if fake.subscribeTopic != "$iot/mqtt-device-001/user/command" || fake.publishTopic != "$iot/mqtt-device-001/user/status" || !fake.disconnected {
		t.Fatalf("fake session = %#v", fake)
	}
	var payload map[string]any
	if err := json.Unmarshal(fake.payload, &payload); err != nil {
		t.Fatalf("decode status payload: %v", err)
	}
	if payload["status"] != "online" || payload["mqtt_state"] != "connected" {
		t.Fatalf("payload = %#v", payload)
	}
	encoded, _ := json.Marshal(status)
	if strings.Contains(string(encoded), "mqtt-secret") || strings.Contains(string(encoded), "mqtt-device-001") {
		t.Fatalf("public MQTT status leaks identity: %s", encoded)
	}
}

func TestStartMQTTControlPublishesStatusAndRepliesToVolumeSet(t *testing.T) {
	stateDir := writeMQTTIdentityForTest(t, map[string]any{
		"iotcore_id":     "core-001",
		"device_key":     "mqtt-device-001",
		"device_secret":  "mqtt-secret-001",
		"auth_algorithm": "MD5",
		"broker_host":    "core-001.iot.gz.baidubce.com",
		"broker_port":    1884,
		"use_tls":        true,
		"topic_command":  "$iot/mqtt-device-001/user/command",
		"topic_response": "$iot/mqtt-device-001/user/response",
		"topic_status":   "$iot/mqtt-device-001/user/status",
		"qos":            1,
	})
	fake := &fakeMQTTSession{}
	previous := openMQTTDeviceSession
	openMQTTDeviceSession = func(identity mqttDeviceIdentity, timeout time.Duration) (mqttDeviceSession, error) {
		return fake, nil
	}
	t.Cleanup(func() { openMQTTDeviceSession = previous })

	status, disconnect, err := startMQTTControl(stateDir, 2*time.Second)
	if err != nil {
		t.Fatalf("start MQTT control: %v", err)
	}
	defer disconnect()
	if !status.BrokerConnected || !status.CommandSubscribed || !status.StatusPublished || status.Stage != "device_control_ready" {
		t.Fatalf("status = %#v", status)
	}

	fake.deliver([]byte(`{"cmd":"volume_set","command_id":"cmd-volume-35","data":{"percentage":35},"timestamp":1783670000000}`))
	if len(fake.published) != 2 {
		t.Fatalf("published messages = %#v, want initial status and one response", fake.published)
	}
	if fake.published[0].topic != "$iot/mqtt-device-001/user/status" || fake.published[1].topic != "$iot/mqtt-device-001/user/response" {
		t.Fatalf("publish topics = %q, %q", fake.published[0].topic, fake.published[1].topic)
	}
	var response map[string]any
	if err := json.Unmarshal(fake.published[1].payload, &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	result, _ := response["result"].(map[string]any)
	if response["command_id"] != "cmd-volume-35" || response["command"] != "volume_set" || response["status"] != "success" || result["current_volume"] != float64(35) {
		t.Fatalf("response = %#v", response)
	}
}

func TestStartMQTTControlDisconnectsAfterSuccessfulUserUnbindResponse(t *testing.T) {
	stateDir := writeMQTTIdentityForTest(t, map[string]any{
		"iotcore_id": "core-001", "device_key": "mqtt-device-001", "device_secret": "mqtt-secret-001",
		"broker_host": "core-001.iot.gz.baidubce.com", "broker_port": 1884,
		"topic_command": "$iot/mqtt-device-001/user/command", "topic_response": "$iot/mqtt-device-001/user/response",
		"topic_status": "$iot/mqtt-device-001/user/status", "qos": 1,
	})
	fake := &fakeMQTTSession{}
	previousOpen := openMQTTDeviceSession
	previousDelay := mqttUnbindDisconnectDelay
	openMQTTDeviceSession = func(mqttDeviceIdentity, time.Duration) (mqttDeviceSession, error) { return fake, nil }
	mqttUnbindDisconnectDelay = 5 * time.Millisecond
	t.Cleanup(func() {
		openMQTTDeviceSession = previousOpen
		mqttUnbindDisconnectDelay = previousDelay
	})

	_, disconnect, err := startMQTTControl(stateDir, time.Second)
	if err != nil {
		t.Fatalf("start control: %v", err)
	}
	defer disconnect()
	fake.deliver([]byte(`{"cmd":"user_unbind","command_id":"cmd-user-unbind","data":{"reason":"user_request"}}`))
	time.Sleep(20 * time.Millisecond)

	if len(fake.published) != 2 {
		t.Fatalf("published messages = %#v, want status and unbind response", fake.published)
	}
	var response map[string]any
	if err := json.Unmarshal(fake.published[1].payload, &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response["status"] != "success" || response["message"] != "user_unbind_completed" || !fake.disconnected {
		t.Fatalf("response=%#v disconnected=%v", response, fake.disconnected)
	}
	if _, err := os.Stat(filepath.Join(stateDir, backendIdentityFilename)); !os.IsNotExist(err) {
		t.Fatalf("backend identity remained after unbind: %v", err)
	}
}

func TestStartMQTTControlPublishesPeriodicHeartbeat(t *testing.T) {
	stateDir := writeMQTTIdentityForTest(t, map[string]any{
		"iotcore_id": "core-001", "device_key": "mqtt-device-001", "device_secret": "mqtt-secret-001",
		"broker_host": "core-001.iot.gz.baidubce.com", "broker_port": 1884,
		"topic_command": "$iot/mqtt-device-001/user/command", "topic_status": "$iot/mqtt-device-001/user/status", "qos": 1,
	})
	fake := &fakeMQTTSession{}
	previousOpen := openMQTTDeviceSession
	previousInterval := mqttStatusHeartbeatInterval
	openMQTTDeviceSession = func(mqttDeviceIdentity, time.Duration) (mqttDeviceSession, error) { return fake, nil }
	mqttStatusHeartbeatInterval = 10 * time.Millisecond
	t.Cleanup(func() {
		openMQTTDeviceSession = previousOpen
		mqttStatusHeartbeatInterval = previousInterval
	})
	_, disconnect, err := startMQTTControl(stateDir, time.Second)
	if err != nil {
		t.Fatalf("start control: %v", err)
	}
	time.Sleep(35 * time.Millisecond)
	disconnect()
	statusCount := 0
	for _, published := range fake.published {
		if published.topic == "$iot/mqtt-device-001/user/status" {
			statusCount++
		}
	}
	if statusCount < 2 {
		t.Fatalf("status heartbeat count=%d, want initial plus periodic", statusCount)
	}
}

func TestMQTTControlAppliesVolumeCommandsInOrder(t *testing.T) {
	device := newMQTTControlDevice()

	set := device.handleCommand([]byte(`{"cmd":"volume_set","command_id":"cmd-volume-set","data":{"percentage":35}}`))
	up := device.handleCommand([]byte(`{"cmd":"volume_up","command_id":"cmd-volume-up","data":{"step":5}}`))
	down := device.handleCommand([]byte(`{"cmd":"volume_down","command_id":"cmd-volume-down","data":{"step":10}}`))

	for _, check := range []struct {
		name     string
		response map[string]any
		want     int
	}{
		{name: "set", response: set, want: 35},
		{name: "up", response: up, want: 40},
		{name: "down", response: down, want: 30},
	} {
		result, _ := check.response["result"].(map[string]any)
		if check.response["status"] != "success" || result["current_volume"] != check.want {
			t.Fatalf("%s response = %#v", check.name, check.response)
		}
	}
}

func TestMQTTControlAppliesBrightnessCommandsInOrder(t *testing.T) {
	device := newMQTTControlDevice()

	set := device.handleCommand([]byte(`{"cmd":"light_brightness_set","command_id":"cmd-light-set","data":{"percentage":60}}`))
	up := device.handleCommand([]byte(`{"cmd":"light_brightness_up","command_id":"cmd-light-up","data":{"step":5}}`))
	down := device.handleCommand([]byte(`{"cmd":"light_brightness_down","command_id":"cmd-light-down","data":{"step":15}}`))

	for _, check := range []struct {
		name     string
		response map[string]any
		want     int
	}{
		{name: "set", response: set, want: 60},
		{name: "up", response: up, want: 65},
		{name: "down", response: down, want: 50},
	} {
		result, _ := check.response["result"].(map[string]any)
		if check.response["status"] != "success" || result["current_brightness"] != check.want {
			t.Fatalf("%s response = %#v", check.name, check.response)
		}
	}
}

func TestMQTTControlAppliesColorTemperatureAndPreset(t *testing.T) {
	device := newMQTTControlDevice()

	mode := device.handleCommand([]byte(`{"cmd":"light_color_temp","command_id":"cmd-color-mode","data":{"mode":"cool"}}`))
	percentage := device.handleCommand([]byte(`{"cmd":"light_color_temp","command_id":"cmd-color-percentage","data":{"percentage":40}}`))
	preset := device.handleCommand([]byte(`{"cmd":"light_preset_mode","command_id":"cmd-preset","data":{"mode":"reading"}}`))

	modeResult, _ := mode["result"].(map[string]any)
	if mode["status"] != "success" || modeResult["mode"] != "cool" || modeResult["color_temp_percentage"] != 100 {
		t.Fatalf("mode response = %#v", mode)
	}
	percentageResult, _ := percentage["result"].(map[string]any)
	if percentage["status"] != "success" || percentageResult["color_temp_percentage"] != 40 {
		t.Fatalf("percentage response = %#v", percentage)
	}
	presetResult, _ := preset["result"].(map[string]any)
	if preset["status"] != "success" || presetResult["mode"] != "reading" || presetResult["color_temp_kelvin"] != 4500 || presetResult["current_brightness"] != 75 {
		t.Fatalf("preset response = %#v", preset)
	}
}

func TestMQTTControlAcknowledgesOperationalCommands(t *testing.T) {
	device := newMQTTControlDevice()
	tests := []struct {
		name       string
		payload    string
		resultKey  string
		resultWant any
	}{
		{name: "idle timeout", payload: `{"cmd":"set_idle_timeout","command_id":"cmd-idle","data":{"minutes":30}}`, resultKey: "minutes", resultWant: 30},
		{name: "leave room", payload: `{"cmd":"leaveRoom","command_id":"cmd-leave","data":{"room_id":"room-001","reason":"silence_timeout"}}`, resultKey: "left_room", resultWant: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := device.handleCommand([]byte(test.payload))
			result, _ := response["result"].(map[string]any)
			if response["status"] != "success" || result[test.resultKey] != test.resultWant {
				t.Fatalf("response = %#v", response)
			}
		})
	}
}

func TestMQTTControlUserUnbindClearsRuntimeIdentityButRetainsFactoryLicenseAndFirmware(t *testing.T) {
	stateDir := t.TempDir()
	for filename, content := range map[string]string{
		backendIdentityFilename:   `{"schema_version":1,"stage":"device_registered"}`,
		provisioningStateFilename: `{"schema_version":1,"stage":"wifi_sent"}`,
		factoryStateFilename:      `{"schema_version":1,"stage":"factory"}`,
		privateKeyFilename:        "private-key",
		licenseCredentialFilename: "license",
		licenseStateFilename:      `{"schema_version":1}`,
		firmwareStateFilename:     `{"schema_version":1,"firmware_version":"1.0.0","version_code":1}`,
	} {
		if err := os.WriteFile(filepath.Join(stateDir, filename), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", filename, err)
		}
	}
	device := newMQTTControlDevice()
	device.stateDir = stateDir
	device.deviceID = "device-before-unbind"
	device.deviceToken = "dev-before-unbind"
	response := device.handleCommand([]byte(`{"cmd":"user_unbind","command_id":"cmd-user-unbind","data":{"reason":"user_request"}}`))
	if response["status"] != "success" || response["message"] != "user_unbind_completed" {
		t.Fatalf("response = %#v", response)
	}
	for _, filename := range []string{backendIdentityFilename, provisioningStateFilename} {
		if _, err := os.Stat(filepath.Join(stateDir, filename)); !os.IsNotExist(err) {
			t.Fatalf("runtime file %s still exists, err=%v", filename, err)
		}
	}
	for _, filename := range []string{factoryStateFilename, privateKeyFilename, licenseCredentialFilename, licenseStateFilename, firmwareStateFilename} {
		if _, err := os.Stat(filepath.Join(stateDir, filename)); err != nil {
			t.Fatalf("retained file %s missing: %v", filename, err)
		}
	}
}

func TestMQTTControlUploadsCaptureBeforeSuccess(t *testing.T) {
	uploaded := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.Header.Get("Content-Type") != "image/jpeg" {
			t.Fatalf("upload request method=%s content-type=%s", r.Method, r.Header.Get("Content-Type"))
		}
		if _, err := jpeg.Decode(r.Body); err != nil {
			t.Fatalf("uploaded image is not JPEG: %v", err)
		}
		uploaded = true
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	device := newMQTTControlDevice()
	responses := []map[string]any{}
	payload := fmt.Sprintf(`{"cmd":"capture_photo","command_id":"cmd-photo","data":{"upload_url":%q,"quality":"medium"}}`, server.URL)
	device.handleCommandFlow(context.Background(), []byte(payload), func(response map[string]any) { responses = append(responses, response) })
	if !uploaded || len(responses) != 1 || responses[0]["status"] != "success" || responses[0]["command_id"] != "cmd-photo" {
		t.Fatalf("uploaded=%v responses=%#v", uploaded, responses)
	}
}

func TestMQTTControlFirmwareUpdateHasAcceptedAndFinalResponses(t *testing.T) {
	firmware := []byte("real-simulator-firmware-v9")
	sum := md5.Sum(firmware)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(firmware)
	}))
	defer server.Close()
	stateDir := t.TempDir()
	device, err := newMQTTControlDeviceFromState(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	responses := []map[string]any{}
	payload := fmt.Sprintf(`{"cmd":"firmware_update","command_id":"cmd-ota","data":{"firmware_release_id":"release-001","version_name":"v9.9.9","version_code":999,"download_url":%q,"file_md5":"%x","file_size":%d}}`, server.URL, sum, len(firmware))
	device.handleCommandFlow(context.Background(), []byte(payload), func(response map[string]any) { responses = append(responses, response) })
	if len(responses) != 2 || responses[0]["status"] != "accepted" || responses[1]["status"] != "success" {
		t.Fatalf("responses=%#v", responses)
	}
	if device.firmwareVersion != "v9.9.9" {
		t.Fatalf("firmwareVersion=%q", device.firmwareVersion)
	}
	if device.firmwareVersionCode != 999 {
		t.Fatalf("firmwareVersionCode=%d", device.firmwareVersionCode)
	}
	restarted, err := newMQTTControlDeviceFromState(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if restarted.firmwareVersion != "v9.9.9" || restarted.firmwareVersionCode != 999 {
		t.Fatalf("restarted firmware=%q/%d", restarted.firmwareVersion, restarted.firmwareVersionCode)
	}
	info, err := os.Stat(filepath.Join(stateDir, firmwareStateFilename))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("firmware state mode=%o", info.Mode().Perm())
	}
}

func TestMQTTControlRejectsInvalidPersistedFirmwareState(t *testing.T) {
	stateDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(stateDir, firmwareStateFilename), []byte(`{"schema_version":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newMQTTControlDeviceFromState(stateDir); err == nil {
		t.Fatal("expected invalid firmware state error")
	}
}

func TestMQTTControlFailureInjectionReturnsFailureWithBogusCurrentValue(t *testing.T) {
	previous := mqttFailureCommandID
	mqttFailureCommandID = "cmd-failure-injection"
	t.Cleanup(func() { mqttFailureCommandID = previous })
	device := newMQTTControlDevice()
	responses := []map[string]any{}
	device.handleCommandFlow(context.Background(), []byte(`{"cmd":"volume_set","command_id":"cmd-failure-injection","data":{"percentage":35}}`), func(response map[string]any) {
		responses = append(responses, response)
	})
	result := responses[0]["result"].(map[string]any)
	if responses[0]["status"] != "failed" || result["current_volume"] != 99 {
		t.Fatalf("responses=%#v", responses)
	}
}

func TestBaiduMQTTAuthMatchesLegacyDeviceContract(t *testing.T) {
	auth := baiduMQTTAuth("anfekax", "xz_server01", "secret", "MD5")
	if auth.ClientID != "xz_server01" || auth.Username != "thingidp@anfekax|xz_server01|0|MD5" {
		t.Fatalf("auth = %#v", auth)
	}
	if auth.Password != md5String("xz_server01&0&MD5secret") {
		t.Fatalf("password did not match legacy MD5 contract")
	}
}

func writeMQTTIdentityForTest(t *testing.T, mqttFields map[string]any) string {
	t.Helper()
	stateDir := t.TempDir()
	state := backendIdentityState{
		SchemaVersion: 1,
		Stage:         "device_registered",
		RegisteredAt:  time.Now().UTC(),
		Registration: deviceRegistrationResult{
			DeviceID:       "device-001",
			DeviceCode:     "MJABC12345",
			LifecycleState: "registered",
			MQTT:           mqttFields,
			DeviceAuth:     map[string]any{"device_token": "device-token"},
		},
	}
	encoded, err := json.Marshal(state)
	if err != nil {
		t.Fatalf("encode identity: %v", err)
	}
	path := filepath.Join(stateDir, backendIdentityFilename)
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		t.Fatalf("write identity: %v", err)
	}
	return stateDir
}

type fakeMQTTSession struct {
	subscribeTopic string
	publishTopic   string
	payload        []byte
	handler        mqttDeviceMessageHandler
	published      []fakeMQTTPublish
	disconnected   bool
}

type fakeMQTTPublish struct {
	topic   string
	payload []byte
}

func (s *fakeMQTTSession) Subscribe(_ context.Context, topic string, _ byte, handler mqttDeviceMessageHandler) error {
	s.subscribeTopic = topic
	s.handler = handler
	return nil
}

func (s *fakeMQTTSession) Publish(_ context.Context, topic string, _ byte, payload []byte) error {
	s.publishTopic = topic
	s.payload = append([]byte(nil), payload...)
	s.published = append(s.published, fakeMQTTPublish{topic: topic, payload: append([]byte(nil), payload...)})
	return nil
}

func (s *fakeMQTTSession) deliver(payload []byte) {
	if s.handler != nil {
		s.handler(s.subscribeTopic, payload)
	}
}

func (s *fakeMQTTSession) Disconnect() {
	s.disconnected = true
}
