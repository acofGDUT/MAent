package baiduiot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	mojingdevice "hotgo/internal/logic/mojing/device"
	"hotgo/internal/model/mojingconfig"
)

const maxResponseBytes = 1 << 20

var deviceNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

type Client struct {
	endpoint         *url.URL
	accessKey        string
	secretKey        string
	iotCoreID        string
	region           string
	deviceTemplateID string
	brokerHost       string
	brokerPort       int
	useTLS           bool
	authAlgorithm    string
	httpClient       *http.Client
	now              func() time.Time
}

type createDeviceRequest struct {
	Name       string `json:"name"`
	TemplateID string `json:"templateId"`
	AuthType   string `json:"authType"`
	Desc       string `json:"desc"`
}

type deviceSecretResponse struct {
	Name      string `json:"name"`
	AuthType  string `json:"authType"`
	SecretKey string `json:"secretKey"`
}

type errorResponse struct {
	RequestID string `json:"requestId"`
	Code      string `json:"code"`
}

type APIError struct {
	StatusCode int
	Code       string
	RequestID  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("BAIDU_IOT_API_ERROR status=%d code=%s request_id=%s", e.StatusCode, safeErrorField(e.Code), safeErrorField(e.RequestID))
}

func New(config mojingconfig.BaiduIotOpenAPIConfig, mqtt mojingconfig.DeviceMQTTConfig) (*Client, error) {
	endpoint, err := url.Parse(strings.TrimSpace(config.Endpoint))
	if err != nil || endpoint.Host == "" || (endpoint.Scheme != "https" && endpoint.Scheme != "http") {
		return nil, errors.New("baidu IoT endpoint is invalid")
	}
	accessKey, err := resolveSecretRef(config.AccessKeyRef)
	if err != nil {
		return nil, fmt.Errorf("resolve baidu IoT access key: %w", err)
	}
	secretKey, err := resolveSecretRef(config.SecretKeyRef)
	if err != nil {
		return nil, fmt.Errorf("resolve baidu IoT secret key: %w", err)
	}
	if strings.TrimSpace(config.IoTCoreID) == "" || strings.TrimSpace(config.Region) == "" || strings.TrimSpace(config.DeviceTemplateID) == "" {
		return nil, errors.New("baidu IoT core, region and device template are required")
	}
	timeout := time.Duration(config.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	brokerHost := strings.TrimSpace(mqtt.Broker)
	if brokerHost == "" {
		brokerHost = fmt.Sprintf("%s.iot.%s.baidubce.com", config.IoTCoreID, config.Region)
	}
	brokerPort := mqtt.Port
	if brokerPort == 0 {
		brokerPort = 1884
	}
	authAlgorithm := strings.ToUpper(strings.TrimSpace(mqtt.Algorithm))
	if authAlgorithm == "" {
		authAlgorithm = "MD5"
	}
	if authAlgorithm != "MD5" && authAlgorithm != "SHA256" {
		return nil, errors.New("baidu IoT MQTT auth algorithm is invalid")
	}
	return &Client{
		endpoint:         endpoint,
		accessKey:        accessKey,
		secretKey:        secretKey,
		iotCoreID:        strings.TrimSpace(config.IoTCoreID),
		region:           strings.TrimSpace(config.Region),
		deviceTemplateID: strings.TrimSpace(config.DeviceTemplateID),
		brokerHost:       brokerHost,
		brokerPort:       brokerPort,
		useTLS:           mqtt.UseTLS,
		authAlgorithm:    authAlgorithm,
		httpClient:       &http.Client{Timeout: timeout},
		now:              time.Now,
	}, nil
}

func (c *Client) ProvisionDevice(ctx context.Context, in mojingdevice.BaiduProvisionInput) (mojingdevice.BaiduProvisionResult, error) {
	deviceName := strings.TrimSpace(in.DeviceCode)
	if !deviceNamePattern.MatchString(deviceName) {
		return mojingdevice.BaiduProvisionResult{}, errors.New("BAIDU_IOT_DEVICE_NAME_INVALID")
	}
	body, err := json.Marshal(createDeviceRequest{
		Name:       deviceName,
		TemplateID: c.deviceTemplateID,
		AuthType:   "SIGNATURE",
		Desc:       "HotGo device " + deviceName,
	})
	if err != nil {
		return mojingdevice.BaiduProvisionResult{}, errors.New("BAIDU_IOT_REQUEST_ENCODE_FAILED")
	}
	path := fmt.Sprintf("/v1/iotcore/%s/device/new", url.PathEscape(c.iotCoreID))
	var created deviceSecretResponse
	if err := c.call(ctx, http.MethodPost, path, body, in.TraceID, &created); err != nil {
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Code != "DeviceNameOccupied" {
			return mojingdevice.BaiduProvisionResult{}, err
		}
		created, err = c.resetDeviceSecret(ctx, deviceName, in.TraceID)
		if err != nil {
			return mojingdevice.BaiduProvisionResult{}, err
		}
	}
	if created.Name == "" {
		created.Name = deviceName
	}
	if created.Name != deviceName || strings.TrimSpace(created.SecretKey) == "" {
		return mojingdevice.BaiduProvisionResult{}, errors.New("BAIDU_IOT_DEVICE_SECRET_MISSING")
	}
	return mojingdevice.BaiduProvisionResult{
		Provider:         "baidu-iot",
		IoTCoreID:        c.iotCoreID,
		Region:           c.region,
		MQTTDeviceKey:    created.Name,
		MQTTDeviceSecret: created.SecretKey,
		MQTTSecretRef:    "secret://baidu-iot/device/" + created.Name,
		AuthAlgorithm:    c.authAlgorithm,
		BrokerHost:       c.brokerHost,
		BrokerPort:       c.brokerPort,
		UseTLS:           c.useTLS,
	}, nil
}

func (c *Client) RevokeDevice(ctx context.Context, in mojingdevice.BaiduRevokeInput) error {
	deviceName := strings.TrimSpace(in.MQTTDeviceKey)
	if deviceName == "" {
		deviceName = strings.TrimSpace(in.DeviceCode)
	}
	if !deviceNamePattern.MatchString(deviceName) {
		return errors.New("BAIDU_IOT_DEVICE_NAME_INVALID")
	}
	path := fmt.Sprintf("/v1/iotcore/%s/device/%s", url.PathEscape(c.iotCoreID), url.PathEscape(deviceName))
	err := c.call(ctx, http.MethodDelete, path, nil, in.TraceID, nil)
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
		return nil
	}
	return err
}

func (c *Client) resetDeviceSecret(ctx context.Context, deviceName, traceID string) (deviceSecretResponse, error) {
	path := fmt.Sprintf("/v1/iotcore/%s/device/%s/secret", url.PathEscape(c.iotCoreID), url.PathEscape(deviceName))
	var response deviceSecretResponse
	err := c.call(ctx, http.MethodPut, path, nil, traceID, &response)
	response.Name = deviceName
	return response, err
}

func (c *Client) call(ctx context.Context, method, path string, body []byte, traceID string, output any) error {
	endpoint := *c.endpoint
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + path
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bodyReader)
	if err != nil {
		return errors.New("BAIDU_IOT_REQUEST_CREATE_FAILED")
	}
	if len(body) > 0 {
		request.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	if traceID = strings.TrimSpace(traceID); traceID != "" {
		request.Header.Set("X-Bce-Request-Id", traceID)
	}
	signBCERequest(request, c.accessKey, c.secretKey, c.now())
	response, err := c.httpClient.Do(request)
	if err != nil {
		return errors.New("BAIDU_IOT_REQUEST_FAILED")
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return errors.New("BAIDU_IOT_RESPONSE_READ_FAILED")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var decoded errorResponse
		_ = json.Unmarshal(responseBody, &decoded)
		return &APIError{StatusCode: response.StatusCode, Code: decoded.Code, RequestID: decoded.RequestID}
	}
	if output == nil || len(bytes.TrimSpace(responseBody)) == 0 {
		return nil
	}
	if err := json.Unmarshal(responseBody, output); err != nil {
		return errors.New("BAIDU_IOT_RESPONSE_INVALID")
	}
	return nil
}

func resolveSecretRef(reference string) (string, error) {
	reference = strings.Trim(strings.TrimSpace(reference), `"`)
	switch {
	case strings.HasPrefix(reference, "literal://"):
		value := strings.TrimSpace(strings.TrimPrefix(reference, "literal://"))
		if value == "" {
			return "", errors.New("literal secret is empty")
		}
		return value, nil
	case strings.Contains(reference, "://"):
		return "", errors.New("secret reference scheme is not resolved")
	case reference == "":
		return "", errors.New("secret reference is empty")
	default:
		return reference, nil
	}
}

func safeErrorField(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 128 {
		value = value[:128]
	}
	var builder strings.Builder
	for _, char := range value {
		if char == '-' || char == '_' || char == '.' || char >= '0' && char <= '9' || char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z' {
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

var _ mojingdevice.BaiduProvisioner = (*Client)(nil)
var _ mojingdevice.BaiduDeviceRevoker = (*Client)(nil)
