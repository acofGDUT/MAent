package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/model/mojingconfig"
)

type otaSmokeResult struct {
	Status         string `json:"status"`
	Broker         string `json:"broker"`
	DeviceKey      string `json:"device_key"`
	CommandTopic   string `json:"command_topic"`
	ResponseTopic  string `json:"response_topic,omitempty"`
	StatusTopic    string `json:"status_topic,omitempty"`
	CommandID      string `json:"command_id,omitempty"`
	VersionName    string `json:"version_name,omitempty"`
	VersionCode    int    `json:"version_code,omitempty"`
	DownloadURL    string `json:"download_url,omitempty"`
	DownloadStatus int    `json:"download_status,omitempty"`
	Error          string `json:"error,omitempty"`
}

func main() {
	var configDir string
	var configFile string
	var deviceKey string
	var deviceSecret string
	var timeoutSeconds int
	var skipDownload bool
	var publishStatusReport bool
	flag.StringVar(&configDir, "config-dir", "manifest/config", "directory containing HotGo config.yaml")
	flag.StringVar(&configFile, "config-file", "config.yaml", "HotGo config file name")
	flag.StringVar(&deviceKey, "device-key", "", "hardware MQTT DeviceKey")
	flag.StringVar(&deviceSecret, "device-secret", "", "hardware MQTT DeviceSecret")
	flag.IntVar(&timeoutSeconds, "timeout", 60, "seconds to wait for firmware_update command")
	flag.BoolVar(&skipDownload, "skip-download", false, "skip HTTP GET validation of firmware download_url")
	flag.BoolVar(&publishStatusReport, "status-report", true, "publish a completed status report after command response")
	flag.Parse()

	if strings.TrimSpace(deviceKey) == "" || strings.TrimSpace(deviceSecret) == "" {
		writeAndExit(otaSmokeResult{Status: "fail", Error: "device-key and device-secret are required"}, 1)
	}
	_ = os.Setenv("GF_GCFG_PATH", firstText(os.Getenv("GF_GCFG_PATH"), configDir))
	_ = os.Setenv("GF_GCFG_FILE", firstText(os.Getenv("GF_GCFG_FILE"), configFile))

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		writeAndExit(otaSmokeResult{Status: "fail", Error: err.Error(), DeviceKey: deviceKey}, 1)
	}
	mqttConfig := config.DeviceMQTT
	mqttConfig.DeviceKey = deviceKey
	mqttConfig.DeviceSecret = deviceSecret
	result := otaSmokeResult{
		Status:        "waiting",
		Broker:        brokerURL(mqttConfig),
		DeviceKey:     deviceKey,
		CommandTopic:  fmt.Sprintf("$iot/%s/user/command", deviceKey),
		ResponseTopic: fmt.Sprintf("$iot/%s/user/response", deviceKey),
		StatusTopic:   fmt.Sprintf("$iot/%s/user/status", deviceKey),
	}

	client, messages, err := connectAndSubscribe(ctx, mqttConfig, result.CommandTopic)
	if err != nil {
		result.Status = "fail"
		result.Error = err.Error()
		writeAndExit(result, 1)
	}
	defer client.Disconnect(250)

	select {
	case msg := <-messages:
		result.CommandTopic = msg.Topic()
		if err := handleFirmwareUpdate(ctx, client, mqttConfig, msg.Payload(), skipDownload, publishStatusReport, &result); err != nil {
			result.Status = "fail"
			result.Error = err.Error()
			writeAndExit(result, 1)
		}
		result.Status = "ok"
		writeAndExit(result, 0)
	case <-ctx.Done():
		result.Status = "fail"
		result.Error = ctx.Err().Error()
		writeAndExit(result, 1)
	}
}

func connectAndSubscribe(ctx context.Context, config mojingconfig.DeviceMQTTConfig, topic string) (mqtt.Client, <-chan mqtt.Message, error) {
	auth := devicemqtt.GenerateAuth(config.IoTCoreID, config.DeviceKey, config.DeviceSecret, firstText(config.Algorithm, "MD5"))
	options := mqtt.NewClientOptions()
	options.AddBroker(brokerURL(config))
	options.SetClientID(auth.ClientID)
	options.SetUsername(auth.Username)
	options.SetPassword(auth.Password)
	options.SetCleanSession(true)
	options.SetAutoReconnect(true)
	options.SetConnectTimeout(time.Duration(firstPositive(config.ConnectTimeoutSeconds, 8)) * time.Second)
	options.SetKeepAlive(time.Duration(firstPositive(config.KeepAliveSeconds, 60)) * time.Second)
	options.SetProtocolVersion(4)
	if config.UseTLS || config.Port == 1884 {
		options.SetTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12, ServerName: brokerHost(config)})
	}
	client := mqtt.NewClient(options)
	if err := waitToken(ctx, client.Connect(), time.Duration(firstPositive(config.ConnectTimeoutSeconds, 8)+2)*time.Second); err != nil {
		return nil, nil, err
	}
	messages := make(chan mqtt.Message, 1)
	token := client.Subscribe(topic, byte(firstPositive(config.SubscribeQOS, 1)), func(_ mqtt.Client, msg mqtt.Message) {
		messages <- msg
	})
	if err := waitToken(ctx, token, time.Duration(firstPositive(config.SubscribeTimeoutSeconds, 8))*time.Second); err != nil {
		client.Disconnect(250)
		return nil, nil, err
	}
	return client, messages, nil
}

func handleFirmwareUpdate(ctx context.Context, client mqtt.Client, config mojingconfig.DeviceMQTTConfig, payload []byte, skipDownload, publishStatusReport bool, result *otaSmokeResult) error {
	var command g.Map
	if err := json.Unmarshal(payload, &command); err != nil {
		return err
	}
	if shared.StringField(command, "cmd") != "firmware_update" {
		return fmt.Errorf("received command %q, want firmware_update", shared.StringField(command, "cmd"))
	}
	data := shared.MapField(command, "data")
	commandID := shared.StringField(command, "command_id")
	versionName := shared.StringField(data, "version_name")
	versionCode := shared.IntField(data, "version_code")
	downloadURL := shared.StringField(data, "download_url")
	if commandID == "" || versionName == "" || versionCode <= 0 || downloadURL == "" ||
		shared.StringField(data, "firmware_release_id") == "" || shared.StringField(data, "file_md5") == "" || shared.IntField(data, "file_size") <= 0 {
		return errors.New("firmware_update payload is missing required fields")
	}
	result.CommandID = commandID
	result.VersionName = versionName
	result.VersionCode = versionCode
	result.DownloadURL = downloadURL
	if !skipDownload {
		status, err := validateDownloadURL(ctx, downloadURL)
		result.DownloadStatus = status
		if err != nil {
			return err
		}
	}
	responseTopic := fmt.Sprintf("$iot/%s/user/response", config.DeviceKey)
	responsePayload := g.Map{
		"command_id": commandID,
		"command":    "firmware_update",
		"status":     "success",
		"message":    "fake hardware ota installed",
		"timestamp":  time.Now().UnixMilli(),
		"result": g.Map{
			"firmware_release_id": shared.StringField(data, "firmware_release_id"),
			"version_name":        versionName,
			"version_code":        versionCode,
			"download_url":        downloadURL,
		},
	}
	if err := publishJSON(ctx, client, responseTopic, responsePayload); err != nil {
		return err
	}
	if publishStatusReport {
		statusTopic := fmt.Sprintf("$iot/%s/user/status", config.DeviceKey)
		statusPayload := g.Map{
			"status":           "online",
			"mqtt_state":       "connected",
			"firmware_version": versionName,
			"version_code":     versionCode,
			"ota_status":       "completed",
		}
		if err := publishJSON(ctx, client, statusTopic, statusPayload); err != nil {
			return err
		}
	}
	return nil
}

func validateDownloadURL(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("download_url returned HTTP %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

func publishJSON(ctx context.Context, client mqtt.Client, topic string, payload g.Map) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return waitToken(ctx, client.Publish(topic, 1, false, raw), 8*time.Second)
}

func waitToken(ctx context.Context, token mqtt.Token, timeout time.Duration) error {
	done := make(chan struct{})
	go func() {
		token.Wait()
		close(done)
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
	case <-time.After(timeout):
		return fmt.Errorf("mqtt token timeout after %s", timeout)
	}
	return token.Error()
}

func brokerURL(config mojingconfig.DeviceMQTTConfig) string {
	scheme := "tcp"
	if config.UseTLS || config.Port == 1884 {
		scheme = "ssl"
	}
	return fmt.Sprintf("%s://%s:%d", scheme, brokerHost(config), firstPositive(config.Port, 1884))
}

func brokerHost(config mojingconfig.DeviceMQTTConfig) string {
	if strings.TrimSpace(config.Broker) != "" {
		return strings.TrimSpace(config.Broker)
	}
	return fmt.Sprintf("%s.iot.%s.baidubce.com", config.IoTCoreID, config.Region)
}

func firstText(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func firstPositive(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}

func writeAndExit(result otaSmokeResult, code int) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal result: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(data))
	os.Exit(code)
}
