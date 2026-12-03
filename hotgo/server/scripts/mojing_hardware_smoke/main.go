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
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	_ "hotgo/internal/logic"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

type smokeFixture struct {
	DeviceID        string `json:"device_id"`
	DeviceCode      string `json:"device_code"`
	UserID          string `json:"user_id"`
	AppToken        string `json:"-"`
	DeviceToken     string `json:"-"`
	DeviceKey       string `json:"device_key"`
	DeviceSecret    string `json:"-"`
	HardwareModel   string `json:"hardware_model"`
	FirmwareChannel string `json:"firmware_channel"`
}

type smokeResult struct {
	Status       string                 `json:"status"`
	Mode         string                 `json:"mode"`
	StartedAt    string                 `json:"started_at"`
	FinishedAt   string                 `json:"finished_at"`
	Fixture      smokeFixture           `json:"fixture"`
	MQTT         map[string]interface{} `json:"mqtt,omitempty"`
	OTA          map[string]interface{} `json:"ota,omitempty"`
	RTC          map[string]interface{} `json:"rtc,omitempty"`
	Subscriber   map[string]interface{} `json:"subscriber,omitempty"`
	Errors       []string               `json:"errors,omitempty"`
	ConfigSource map[string]string      `json:"config_source"`
}

type baiduDevice struct {
	Name      string
	SecretKey string
}

type fakeHardware struct {
	config   mojingconfig.DeviceMQTTConfig
	client   mqtt.Client
	messages chan mqtt.Message
}

func main() {
	var configDir string
	var configFile string
	var mode string
	var timeoutSeconds int
	var deviceKey string
	var deviceSecret string
	var createIotDevice bool
	var startSubscriber bool
	var skipAgentForward bool
	flag.StringVar(&configDir, "config-dir", "manifest/config", "directory containing HotGo config.yaml")
	flag.StringVar(&configFile, "config-file", "config.yaml", "HotGo config file name")
	flag.StringVar(&mode, "mode", "all", "smoke mode: mqtt, ota, rtc, all")
	flag.IntVar(&timeoutSeconds, "timeout", 90, "overall timeout in seconds")
	flag.StringVar(&deviceKey, "device-key", "", "existing hardware MQTT DeviceKey; when empty a Baidu IoT smoke device is created")
	flag.StringVar(&deviceSecret, "device-secret", "", "existing hardware MQTT DeviceSecret")
	flag.BoolVar(&createIotDevice, "create-iot-device", true, "create a Baidu IoT smoke device when device-key/device-secret are empty")
	flag.BoolVar(&startSubscriber, "start-subscriber", true, "start the HotGo production MQTT subscriber in this smoke process")
	flag.BoolVar(&skipAgentForward, "skip-agent-forward", false, "skip direct AgentForward backend smoke after Volc StartVoiceChat")
	flag.Parse()

	if os.Getenv("GF_GCFG_PATH") == "" {
		_ = os.Setenv("GF_GCFG_PATH", configDir)
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		_ = os.Setenv("GF_GCFG_FILE", configFile)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()
	started := time.Now()
	result := smokeResult{
		Status:    "running",
		Mode:      mode,
		StartedAt: started.Format(time.RFC3339Nano),
		ConfigSource: map[string]string{
			"GF_GCFG_PATH": os.Getenv("GF_GCFG_PATH"),
			"GF_GCFG_FILE": os.Getenv("GF_GCFG_FILE"),
		},
	}
	exitCode := 0
	defer func() {
		result.FinishedAt = time.Now().Format(time.RFC3339Nano)
		if len(result.Errors) > 0 {
			result.Status = "fail"
			exitCode = 1
		} else if result.Status == "running" {
			result.Status = "ok"
		}
		writeJSON(result)
		os.Exit(exitCode)
	}()

	config, err := mojingconfig.Load(ctx)
	if err != nil {
		result.Errors = append(result.Errors, "load config: "+err.Error())
		return
	}
	if err := mojingdb.Configure(ctx); err != nil {
		result.Errors = append(result.Errors, "configure db: "+err.Error())
		return
	}

	fixture, err := prepareSmokeFixture(ctx, config, deviceKey, deviceSecret, createIotDevice)
	if err != nil {
		result.Errors = append(result.Errors, "prepare fixture: "+err.Error())
		return
	}
	result.Fixture = fixture

	var subscriber *devicemqtt.BackendSubscriber
	if startSubscriber && needsSubscriber(mode) {
		subscriber = devicemqtt.NewBackendSubscriber(config.DeviceMQTT)
		if err := subscriber.Start(ctx, service.MojingMQTTInbound()); err != nil {
			result.Errors = append(result.Errors, "start backend subscriber: "+err.Error())
			return
		}
		defer subscriber.Stop()
		result.Subscriber = subscriber.Status()
	}

	hwConfig := config.DeviceMQTT
	hwConfig.DeviceKey = fixture.DeviceKey
	hwConfig.DeviceSecret = fixture.DeviceSecret

	if runMode(mode, "mqtt") {
		mqttResult, err := runMQTTStateAndResponse(ctx, hwConfig, fixture)
		result.MQTT = mqttResult
		if err != nil {
			result.Errors = append(result.Errors, "mqtt smoke: "+err.Error())
			return
		}
	}
	if runMode(mode, "ota") {
		otaResult, err := runOTAClosedLoop(ctx, hwConfig, fixture)
		result.OTA = otaResult
		if err != nil {
			result.Errors = append(result.Errors, "ota smoke: "+err.Error())
			return
		}
	}
	if runMode(mode, "rtc") {
		rtcResult, err := runRTCSmoke(ctx, fixture, skipAgentForward)
		result.RTC = rtcResult
		if err != nil {
			result.Errors = append(result.Errors, "rtc smoke: "+err.Error())
			return
		}
	}
}

func prepareSmokeFixture(ctx context.Context, config mojingconfig.Config, deviceKey, deviceSecret string, createIotDevice bool) (smokeFixture, error) {
	if strings.TrimSpace(deviceKey) == "" || strings.TrimSpace(deviceSecret) == "" {
		if !createIotDevice {
			return smokeFixture{}, errors.New("device-key and device-secret are required when create-iot-device=false")
		}
		created, err := createBaiduIoTDevice(ctx, config.BaiduIotOpenAPI)
		if err != nil {
			return smokeFixture{}, err
		}
		deviceKey = created.Name
		deviceSecret = created.SecretKey
	}
	appUser, err := service.MojingAuth().PasswordRegister(ctx, g.Map{
		"username":  "hotgo-smoke-" + strings.ReplaceAll(uuid.NewString(), "-", ""),
		"password":  "Password123!",
		"client_id": "hotgo-smoke-" + uuid.NewString(),
	}, service.MojingRequestContext{RemoteIP: "127.0.0.1", UserAgent: "hotgo-hardware-smoke"})
	if err != nil {
		return smokeFixture{}, err
	}
	user := g.NewVar(appUser["user"]).Map()
	userID := g.NewVar(user["user_id"]).String()
	if userID == "" {
		return smokeFixture{}, errors.New("created smoke app user without user_id")
	}

	deviceID := uuid.NewString()
	hardwareModel := "hotgo-smoke-mirror-" + shared.HashShort(deviceID)
	deviceCode := "hotgo-smoke-" + shared.HashShort(deviceID+time.Now().String())
	traceID := "hotgo-hardware-smoke-" + shared.HashShort(deviceID)
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, display_name, hardware_model, firmware_channel,
		   current_firmware_version, current_firmware_version_code, lifecycle_status, ota_status)
		values ($1,$2,'mojing_mirror','HotGo smoke mirror',$3,'stable','0.0.1',1,'activated','idle')
	`, deviceID, deviceCode, hardwareModel); err != nil {
		return smokeFixture{}, err
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, region, mqtt_device_key, mqtt_secret_ref, broker_host, broker_port, auth_type, credential_status)
		values ($1,$2,'baidu-iot',$3,$4,$5,$6,$7,'device_secret','active')
	`, uuid.NewString(), deviceID, shared.NullText(config.DeviceMQTT.Region), deviceKey,
		"smoke://sha256/"+shared.HashSecret(deviceSecret), shared.NullText(config.DeviceMQTT.Broker), config.DeviceMQTT.Port); err != nil {
		return smokeFixture{}, err
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_state_current (id, device_id, online_state, mqtt_state)
		values ($1,$2,'unknown','unknown')
	`, uuid.NewString(), deviceID); err != nil {
		return smokeFixture{}, err
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_licenses
		  (id, device_id, license_provider, product_no, license_type, provider_device_type,
		   license_status, bound_at, activated_at, trace_id, provider_payload)
		values ($1,$2,'volc_rtc','hotgo-smoke','rtc_interactive','mojing_mirror',
		        'activated',now(),now(),$3,'{"source":"hotgo_hardware_smoke"}'::jsonb)
	`, uuid.NewString(), deviceID, traceID); err != nil {
		return smokeFixture{}, err
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.user_device_bindings
		  (id, user_id, device_id, device_alias, is_primary, status, bind_source)
		values ($1,$2,$3,'HotGo smoke mirror',true,'active','hotgo_hardware_smoke')
	`, uuid.NewString(), userID, deviceID); err != nil {
		return smokeFixture{}, err
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.users
		set has_bound_device = true,
		    bound_device_count = greatest(bound_device_count, 1),
		    primary_device_id = $2,
		    primary_device_code = $3,
		    primary_device_name = 'HotGo smoke mirror',
		    primary_device_type = 'mojing_mirror',
		    primary_device_lifecycle_status = 'activated',
		    primary_device_firmware_version = '0.0.1',
		    primary_device_bound_at = now(),
		    updated_at = now()
		where id = $1
	`, userID, deviceID, deviceCode); err != nil {
		return smokeFixture{}, err
	}
	issued, err := service.MojingDevice().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		return smokeFixture{}, err
	}
	return smokeFixture{
		DeviceID:        deviceID,
		DeviceCode:      deviceCode,
		UserID:          userID,
		AppToken:        g.NewVar(appUser["access_token"]).String(),
		DeviceToken:     g.NewVar(issued["device_token"]).String(),
		DeviceKey:       deviceKey,
		DeviceSecret:    deviceSecret,
		HardwareModel:   hardwareModel,
		FirmwareChannel: "stable",
	}, nil
}

func createBaiduIoTDevice(ctx context.Context, config mojingconfig.BaiduIotOpenAPIConfig) (baiduDevice, error) {
	if !config.Enabled {
		return baiduDevice{}, errors.New("mojing.baiduIotOpenApi is disabled")
	}
	if strings.TrimSpace(config.Endpoint) == "" || strings.TrimSpace(config.IoTCoreID) == "" || strings.TrimSpace(config.DeviceTemplateID) == "" {
		return baiduDevice{}, errors.New("mojing.baiduIotOpenApi endpoint/iotcoreId/deviceTemplateId is incomplete")
	}
	accessKey := resolveRef(config.AccessKeyRef)
	secretKey := resolveRef(config.SecretKeyRef)
	if accessKey == "" || secretKey == "" {
		return baiduDevice{}, errors.New("Baidu IoT OpenAPI access key or secret key is empty")
	}
	name := "hgsmoke" + time.Now().UTC().Format("0102150405") + shared.RandomToken()[:4]
	body := g.Map{
		"name":       name,
		"templateId": config.DeviceTemplateID,
		"desc":       "HotGo simulated hardware smoke",
	}
	rawBody, _ := json.Marshal(body)
	endpoint := strings.TrimRight(config.Endpoint, "/") + "/v1/iotcore/" + url.PathEscape(config.IoTCoreID) + "/device/new"
	req, err := newBaiduSignedRequest(ctx, http.MethodPost, endpoint, rawBody, accessKey, secretKey)
	if err != nil {
		return baiduDevice{}, err
	}
	timeout := time.Duration(config.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return baiduDevice{}, err
	}
	defer resp.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	decoded := g.Map{}
	if len(responseBody) > 0 {
		_ = json.Unmarshal(responseBody, &decoded)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return baiduDevice{}, fmt.Errorf("Baidu IoT create device returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	createdName := firstNestedString(decoded, "name")
	createdSecret := firstNestedString(decoded, "secretKey")
	if createdName == "" {
		createdName = name
	}
	if createdSecret == "" {
		return baiduDevice{}, fmt.Errorf("Baidu IoT create device did not return secretKey: %s", strings.TrimSpace(string(responseBody)))
	}
	return baiduDevice{Name: createdName, SecretKey: createdSecret}, nil
}

func newBaiduSignedRequest(ctx context.Context, method, rawURL string, body []byte, accessKey, secretKey string) (*http.Request, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	contentType := "application/json"
	auth := baiduAuthorization(method, parsed.EscapedPath(), parsed.RawQuery, parsed.Host, timestamp, contentType, accessKey, secretKey, 1800)
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Host", parsed.Host)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Bce-Date", timestamp)
	req.Header.Set("Authorization", auth)
	return req, nil
}

func baiduAuthorization(method, path, query, host, timestamp, contentType, accessKey, secretKey string, expiration int) string {
	prefix := fmt.Sprintf("bce-auth-v1/%s/%s/%d", accessKey, timestamp, expiration)
	signingKey := hmacSHA256Hex(secretKey, prefix)
	headers := map[string]string{
		"host":       host,
		"x-bce-date": timestamp,
	}
	if strings.TrimSpace(contentType) != "" {
		headers["content-type"] = contentType
	}
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	canonicalHeaders := make([]string, 0, len(keys))
	for _, key := range keys {
		canonicalHeaders = append(canonicalHeaders, baiduNormalize(key)+":"+baiduNormalize(headers[key]))
	}
	signedHeaders := strings.Join(keys, ";")
	canonicalRequest := strings.ToUpper(method) + "\n" +
		baiduNormalizePath(path) + "\n" +
		baiduCanonicalQuery(query) + "\n" +
		strings.Join(canonicalHeaders, "\n")
	signature := hmacSHA256Hex(signingKey, canonicalRequest)
	return prefix + "/" + signedHeaders + "/" + signature
}

func baiduNormalizePath(path string) string {
	if strings.TrimSpace(path) == "" {
		return "/"
	}
	return strings.ReplaceAll(baiduNormalize(path), "%2F", "/")
}

func baiduCanonicalQuery(query string) string {
	if strings.TrimSpace(query) == "" {
		return ""
	}
	parts := strings.Split(query, "&")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if strings.EqualFold(kv[0], "authorization") {
			continue
		}
		value := ""
		if len(kv) > 1 {
			value = kv[1]
		}
		out = append(out, baiduNormalize(kv[0])+"="+baiduNormalize(value))
	}
	sort.Strings(out)
	return strings.Join(out, "&")
}

func baiduNormalize(value string) string {
	var builder strings.Builder
	for _, b := range []byte(value) {
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '-' || b == '.' || b == '_' || b == '~' {
			builder.WriteByte(b)
			continue
		}
		builder.WriteString(fmt.Sprintf("%%%02X", b))
	}
	return builder.String()
}

func hmacSHA256Hex(key, data string) string {
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

func runMQTTStateAndResponse(ctx context.Context, config mojingconfig.DeviceMQTTConfig, fixture smokeFixture) (map[string]interface{}, error) {
	hardware, err := startFakeHardware(ctx, config)
	if err != nil {
		return nil, err
	}
	defer hardware.close()

	traceID := "hotgo-mqtt-smoke-" + shared.HashShort(fixture.DeviceID)
	if err := hardware.publishStatus(ctx, g.Map{
		"status":          "online",
		"mqtt_state":      "connected",
		"battery_percent": 88,
		"signal_percent":  91,
		"trace_id":        traceID,
	}); err != nil {
		return nil, err
	}
	if err := waitDeviceState(ctx, fixture.DeviceID, "online", "connected", 12*time.Second); err != nil {
		return nil, err
	}

	command, err := service.MojingDevice().CreateInternalCommand(ctx, service.MojingDeviceCommandInput{
		DeviceID: fixture.DeviceID,
		UserID:   fixture.UserID,
		Source:   "internal",
		Command:  "notification",
		Data:     g.Map{"source": "hotgo_hardware_smoke", "purpose": "mqtt_response"},
		TraceID:  traceID,
		MarkSent: true,
	})
	if err != nil {
		return nil, err
	}
	commandID := g.NewVar(command["command_id"]).String()
	message, err := hardware.nextCommand(ctx, 20*time.Second)
	if err != nil {
		return nil, err
	}
	commandName, receivedCommandID, err := parseCommand(message.Payload())
	if err != nil {
		return nil, err
	}
	if commandName != "notification" || receivedCommandID != commandID {
		return nil, fmt.Errorf("received command %s/%s, want notification/%s", commandName, receivedCommandID, commandID)
	}
	if err := hardware.publishResponse(ctx, commandID, "notification", g.Map{
		"accepted": true,
		"source":   "hotgo_hardware_smoke",
	}, "notification accepted"); err != nil {
		return nil, err
	}
	record, err := waitCommandStatus(ctx, commandID, "ack_success", 15*time.Second)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"status":       "ok",
		"device_key":   fixture.DeviceKey,
		"command_id":   commandID,
		"command_name": commandName,
		"db_status":    g.NewVar(record["status"]).String(),
		"mqtt_topic":   g.NewVar(record["mqtt_topic"]).String(),
	}, nil
}

func runOTAClosedLoop(ctx context.Context, config mojingconfig.DeviceMQTTConfig, fixture smokeFixture) (map[string]interface{}, error) {
	hardware, err := startFakeHardware(ctx, config)
	if err != nil {
		return nil, err
	}
	defer hardware.close()

	versionCode := int(time.Now().Unix() % 1000000000)
	if versionCode <= 1 {
		versionCode = 2
	}
	versionName := fmt.Sprintf("smoke-%s", time.Now().UTC().Format("20060102150405"))
	firmwareContent := []byte("hotgo smoke firmware " + versionName + "\n")
	fileMD5 := md5HexBytes(firmwareContent)
	downloadURL, shutdown, err := startFirmwareDownloadServer(firmwareContent)
	if err != nil {
		return nil, err
	}
	defer shutdown()

	release, err := service.MojingFirmware().PublishRelease(ctx, g.Map{
		"hardware_model":      fixture.HardwareModel,
		"firmware_channel":    fixture.FirmwareChannel,
		"version_code":        versionCode,
		"version_name":        versionName,
		"artifact_object_key": "hotgo-smoke/releases/" + fixture.HardwareModel + "/" + versionName + ".bin",
		"file_size":           len(firmwareContent),
		"file_md5":            fileMD5,
		"release_notes":       "HotGo simulated hardware OTA smoke",
		"set_latest":          true,
	})
	if err != nil {
		return nil, err
	}
	assetID := g.NewVar(release["artifact_media_asset_id"]).String()
	if assetID != "" {
		if _, err := mojingdb.DB().Exec(ctx, `update backend.media_assets set media_url = $2, updated_at = now() where id = $1`, assetID, downloadURL); err != nil {
			return nil, err
		}
	}
	ota, err := service.MojingFirmware().StartOTA(ctx, fixture.DeviceID, g.Map{
		"source":   "admin",
		"trace_id": "hotgo-ota-smoke-" + shared.HashShort(fixture.DeviceID),
	})
	if err != nil {
		return nil, err
	}
	commandID := g.NewVar(ota["command_id"]).String()
	message, err := hardware.nextCommand(ctx, 25*time.Second)
	if err != nil {
		return nil, err
	}
	commandPayload, err := parseCommandPayload(message.Payload())
	if err != nil {
		return nil, err
	}
	if shared.StringField(commandPayload, "cmd") != "firmware_update" || shared.StringField(commandPayload, "command_id") != commandID {
		return nil, fmt.Errorf("received OTA command %s/%s, want firmware_update/%s", shared.StringField(commandPayload, "cmd"), shared.StringField(commandPayload, "command_id"), commandID)
	}
	data := shared.MapField(commandPayload, "data")
	if err := validateFirmwareDownload(ctx, shared.StringField(data, "download_url")); err != nil {
		return nil, err
	}
	if err := hardware.publishResponse(ctx, commandID, "firmware_update", g.Map{
		"firmware_release_id": shared.StringField(data, "firmware_release_id"),
		"version_name":        shared.StringField(data, "version_name"),
		"version_code":        shared.IntField(data, "version_code"),
		"download_url":        shared.StringField(data, "download_url"),
	}, "fake hardware ota installed"); err != nil {
		return nil, err
	}
	if err := hardware.publishStatus(ctx, g.Map{
		"status":           "online",
		"mqtt_state":       "connected",
		"firmware_version": versionName,
		"version_code":     versionCode,
		"ota_status":       "completed",
	}); err != nil {
		return nil, err
	}
	record, err := waitCommandStatus(ctx, commandID, "ack_success", 15*time.Second)
	if err != nil {
		return nil, err
	}
	device, err := waitDeviceFirmware(ctx, fixture.DeviceID, versionName, versionCode, 15*time.Second)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"status":             "ok",
		"release_id":         release["release_id"],
		"artifact_asset_id":  assetID,
		"command_id":         commandID,
		"command_db_status":  g.NewVar(record["status"]).String(),
		"download_url":       shared.StringField(data, "download_url"),
		"version_name":       versionName,
		"version_code":       versionCode,
		"device_ota_status":  g.NewVar(device["ota_status"]).String(),
		"device_fw_version":  g.NewVar(device["current_firmware_version"]).String(),
		"device_fw_code":     g.NewVar(device["current_firmware_version_code"]).Int(),
		"last_ota_command":   g.NewVar(device["last_ota_command_id"]).String(),
		"download_validated": true,
	}, nil
}

func runRTCSmoke(ctx context.Context, fixture smokeFixture, skipAgentForward bool) (map[string]interface{}, error) {
	traceID := "hotgo-rtc-smoke-" + shared.HashShort(fixture.DeviceID)
	credential, err := service.MojingRTC().GetCredential(ctx, g.Map{
		"device_id":   fixture.DeviceID,
		"audio_codec": "OPUS",
	}, service.MojingRequestContext{
		Authorization: "Bearer " + fixture.DeviceToken,
		TraceID:       traceID,
		RemoteIP:      "127.0.0.1",
		UserAgent:     "hotgo-hardware-smoke",
	})
	if err != nil {
		room := latestRoomForDevice(ctx, fixture.DeviceID)
		return map[string]interface{}{
			"status": "failed",
			"room":   room,
		}, err
	}
	roomID := g.NewVar(credential["room_id"]).String()
	out := map[string]interface{}{
		"status":               "ok",
		"room_id":              roomID,
		"task_id":              credential["task_id"],
		"rtc_user_id":          credential["rtc_user_id"],
		"bot_user_id":          credential["bot_user_id"],
		"expires_at":           credential["expires_at"],
		"start_voice_chat":     credential["start_voice_chat"],
		"agent_forward_status": "skipped",
	}
	if !skipAgentForward {
		body, _ := json.Marshal(g.Map{
			"model": "gpt-4",
			"messages": []g.Map{{
				"role":    "user",
				"content": "HotGo RTC smoke ping",
			}},
			"stream": false,
			"custom": mustJSON(g.Map{
				"device_id": fixture.DeviceID,
				"user_id":   fixture.UserID,
			}),
		})
		var forwarded bytes.Buffer
		err := service.MojingRTC().AgentForward(ctx, body, map[string]string{"X-Trace-Id": traceID}, func(chunk []byte) error {
			if forwarded.Len() < 4096 {
				_, _ = forwarded.Write(chunk)
			}
			return nil
		})
		if err != nil {
			out["agent_forward_status"] = "failed"
			out["agent_forward_error"] = err.Error()
			return out, err
		}
		out["agent_forward_status"] = "ok"
		out["agent_forward_preview_bytes"] = forwarded.Len()
	}
	room, err := service.MojingRTC().RoomStatus(ctx, roomID)
	if err == nil {
		out["room_status"] = room
	}
	return out, nil
}

func startFakeHardware(ctx context.Context, config mojingconfig.DeviceMQTTConfig) (*fakeHardware, error) {
	commandTopic := fmt.Sprintf("$iot/%s/user/command", config.DeviceKey)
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
		return nil, err
	}
	messages := make(chan mqtt.Message, 4)
	token := client.Subscribe(commandTopic, byte(firstPositive(config.SubscribeQOS, 1)), func(_ mqtt.Client, msg mqtt.Message) {
		messages <- msg
	})
	if err := waitToken(ctx, token, time.Duration(firstPositive(config.SubscribeTimeoutSeconds, 8))*time.Second); err != nil {
		client.Disconnect(250)
		return nil, err
	}
	return &fakeHardware{config: config, client: client, messages: messages}, nil
}

func (h *fakeHardware) close() {
	if h != nil && h.client != nil && h.client.IsConnected() {
		h.client.Disconnect(250)
	}
}

func (h *fakeHardware) nextCommand(ctx context.Context, timeout time.Duration) (mqtt.Message, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case msg := <-h.messages:
		return msg, nil
	case <-timer.C:
		return nil, fmt.Errorf("timed out waiting for hardware command after %s", timeout)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (h *fakeHardware) publishStatus(ctx context.Context, payload g.Map) error {
	return publishJSON(ctx, h.client, fmt.Sprintf("$iot/%s/user/status", h.config.DeviceKey), payload)
}

func (h *fakeHardware) publishResponse(ctx context.Context, commandID, command string, result g.Map, message string) error {
	return publishJSON(ctx, h.client, fmt.Sprintf("$iot/%s/user/response", h.config.DeviceKey), g.Map{
		"command_id": commandID,
		"command":    command,
		"status":     "success",
		"message":    message,
		"timestamp":  time.Now().UnixMilli(),
		"result":     result,
	})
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
		return token.Error()
	case <-time.After(timeout):
		return fmt.Errorf("mqtt token timeout after %s", timeout)
	}
}

func parseCommand(payload []byte) (string, string, error) {
	command, err := parseCommandPayload(payload)
	if err != nil {
		return "", "", err
	}
	return shared.StringField(command, "cmd"), shared.StringField(command, "command_id"), nil
}

func parseCommandPayload(payload []byte) (g.Map, error) {
	command := g.Map{}
	if err := json.Unmarshal(payload, &command); err != nil {
		return nil, err
	}
	return command, nil
}

func waitDeviceState(ctx context.Context, deviceID, online, mqttState string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		record, err := mojingdb.DB().GetOne(ctx, `
			select online_state, mqtt_state
			from backend.device_state_current
			where device_id = $1 and deleted = false
			order by updated_at desc
			limit 1
		`, deviceID)
		if err != nil {
			return err
		}
		if !record.IsEmpty() && record["online_state"].String() == online && record["mqtt_state"].String() == mqttState {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("device state did not reach %s/%s", online, mqttState)
		}
		if err := sleepOrDone(ctx, 500*time.Millisecond); err != nil {
			return err
		}
	}
}

func waitCommandStatus(ctx context.Context, commandID, status string, timeout time.Duration) (g.Map, error) {
	deadline := time.Now().Add(timeout)
	for {
		record, err := mojingdb.DB().GetOne(ctx, `
			select status, command_name, coalesce(mqtt_topic,'') as mqtt_topic, error_code, error_message, response_payload::text as response_payload
			from backend.device_commands
			where command_id = $1 and deleted = false
			limit 1
		`, commandID)
		if err != nil {
			return nil, err
		}
		if !record.IsEmpty() && record["status"].String() == status {
			return record.Map(), nil
		}
		if !record.IsEmpty() && strings.HasPrefix(record["status"].String(), "ack_") && record["status"].String() != status {
			return nil, fmt.Errorf("command %s reached status %s, want %s: %s", commandID, record["status"].String(), status, record["error_message"].String())
		}
		if time.Now().After(deadline) {
			if record.IsEmpty() {
				return nil, fmt.Errorf("command %s not found", commandID)
			}
			return nil, fmt.Errorf("command %s status=%s, want %s", commandID, record["status"].String(), status)
		}
		if err := sleepOrDone(ctx, 500*time.Millisecond); err != nil {
			return nil, err
		}
	}
}

func waitDeviceFirmware(ctx context.Context, deviceID, versionName string, versionCode int, timeout time.Duration) (g.Map, error) {
	deadline := time.Now().Add(timeout)
	for {
		record, err := mojingdb.DB().GetOne(ctx, `
			select current_firmware_version, current_firmware_version_code, ota_status, coalesce(last_ota_command_id,'') as last_ota_command_id
			from backend.devices
			where id = $1 and deleted = false
		`, deviceID)
		if err != nil {
			return nil, err
		}
		if !record.IsEmpty() && record["current_firmware_version"].String() == versionName &&
			record["current_firmware_version_code"].Int() == versionCode && record["ota_status"].String() == "completed" {
			return record.Map(), nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("device firmware did not reach %s/%d completed", versionName, versionCode)
		}
		if err := sleepOrDone(ctx, 500*time.Millisecond); err != nil {
			return nil, err
		}
	}
}

func startFirmwareDownloadServer(content []byte) (string, func(), error) {
	server := &http.Server{}
	mux := http.NewServeMux()
	mux.HandleFunc("/firmware.bin", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(content)))
		_, _ = w.Write(content)
	})
	server.Handler = mux
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	go func() {
		_ = server.Serve(listener)
	}()
	shutdown := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	}
	return "http://" + listener.Addr().String() + "/firmware.bin", shutdown, nil
}

func validateFirmwareDownload(ctx context.Context, downloadURL string) error {
	if strings.TrimSpace(downloadURL) == "" {
		return errors.New("firmware download_url is empty")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("firmware download_url returned HTTP %d", resp.StatusCode)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func latestRoomForDevice(ctx context.Context, deviceID string) g.Map {
	record, err := mojingdb.DB().GetOne(ctx, `
		select room_id, task_id, start_status, last_error_message
		from backend.device_rtc_rooms
		where device_id = $1 and deleted = false
		order by created_at desc
		limit 1
	`, deviceID)
	if err != nil || record.IsEmpty() {
		return g.Map{}
	}
	return record.Map()
}

func sleepOrDone(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func resolveRef(value string) string {
	value = strings.Trim(strings.TrimSpace(value), `"`)
	switch {
	case strings.HasPrefix(value, "literal://"):
		return strings.TrimPrefix(value, "literal://")
	case strings.HasPrefix(value, "env://"):
		return os.Getenv(strings.TrimPrefix(value, "env://"))
	default:
		return value
	}
}

func firstNestedString(value interface{}, key string) string {
	switch typed := value.(type) {
	case map[string]interface{}:
		if v, ok := typed[key]; ok {
			if text := strings.TrimSpace(g.NewVar(v).String()); text != "" {
				return text
			}
		}
		for _, v := range typed {
			if text := firstNestedString(v, key); text != "" {
				return text
			}
		}
	case []interface{}:
		for _, v := range typed {
			if text := firstNestedString(v, key); text != "" {
				return text
			}
		}
	}
	return ""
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

func md5HexBytes(value []byte) string {
	sum := md5.Sum(value)
	return hex.EncodeToString(sum[:])
}

func firstPositive(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}

func firstText(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func needsSubscriber(mode string) bool {
	return runMode(mode, "mqtt") || runMode(mode, "ota")
}

func runMode(mode, target string) bool {
	mode = strings.ToLower(strings.TrimSpace(mode))
	return mode == "all" || mode == target
}

func mustJSON(value g.Map) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}

func writeJSON(value interface{}) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(value)
}
