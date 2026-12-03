package baiduiot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	mojingdevice "hotgo/internal/logic/mojing/device"
	"hotgo/internal/model/mojingconfig"
)

func TestProvisionDeviceCreatesBaiduDevice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/v1/iotcore/core-001/device/new" {
			t.Fatalf("request = %s %s", request.Method, request.URL.Path)
		}
		if !strings.HasPrefix(request.Header.Get("Authorization"), "bce-auth-v1/test-ak/2026-07-10T04:00:00Z/1800/") {
			t.Fatalf("Authorization = %q", request.Header.Get("Authorization"))
		}
		if request.Header.Get("X-Bce-Request-Id") != "trace-001" {
			t.Fatalf("X-Bce-Request-Id = %q", request.Header.Get("X-Bce-Request-Id"))
		}
		var body createDeviceRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if body.Name != "MJABC12345" || body.TemplateID != "template-001" || body.AuthType != "SIGNATURE" {
			t.Fatalf("request body = %#v", body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"name":"MJABC12345","authType":"SIGNATURE","secretKey":"one-time-device-secret"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	result, err := client.ProvisionDevice(context.Background(), mojingdevice.BaiduProvisionInput{DeviceCode: "MJABC12345", TraceID: "trace-001"})
	if err != nil {
		t.Fatalf("ProvisionDevice: %v", err)
	}
	if result.MQTTDeviceKey != "MJABC12345" || result.MQTTDeviceSecret != "one-time-device-secret" {
		t.Fatalf("result = %#v", result)
	}
	if result.IoTCoreID != "core-001" || result.AuthAlgorithm != "MD5" {
		t.Fatalf("MQTT auth contract = %#v", result)
	}
	if result.BrokerHost != "core-001.iot.gz.baidubce.com" || result.BrokerPort != 1884 || !result.UseTLS {
		t.Fatalf("broker result = %#v", result)
	}
}

func TestProvisionDeviceResetsSecretWhenDeviceNameExists(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		requests++
		switch {
		case request.Method == http.MethodPost && request.URL.Path == "/v1/iotcore/core-001/device/new":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"requestId":"request-create","code":"DeviceNameOccupied","message":"not returned to caller"}`))
		case request.Method == http.MethodPut && request.URL.Path == "/v1/iotcore/core-001/device/MJABC12345/secret":
			_, _ = w.Write([]byte(`{"authType":"SIGNATURE","secretKey":"reset-device-secret"}`))
		default:
			t.Fatalf("unexpected request = %s %s", request.Method, request.URL.Path)
		}
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	result, err := client.ProvisionDevice(context.Background(), mojingdevice.BaiduProvisionInput{DeviceCode: "MJABC12345"})
	if err != nil {
		t.Fatalf("ProvisionDevice: %v", err)
	}
	if requests != 2 || result.MQTTDeviceSecret != "reset-device-secret" {
		t.Fatalf("requests = %d, result = %#v", requests, result)
	}
}

func TestProvisionDeviceMapsBaiduErrorWithoutRawMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"requestId":"request-403","code":"forbidden","message":"sensitive provider detail"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	_, err := client.ProvisionDevice(context.Background(), mojingdevice.BaiduProvisionInput{DeviceCode: "MJABC12345"})
	if err == nil || !strings.Contains(err.Error(), "code=forbidden") || strings.Contains(err.Error(), "sensitive provider detail") {
		t.Fatalf("error = %v", err)
	}
}

func TestRevokeDeviceDeletesBaiduIdentityAndTreatsNotFoundAsSuccess(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		requests++
		if request.Method != http.MethodDelete || request.URL.Path != "/v1/iotcore/core-001/device/MJABC12345" {
			t.Fatalf("request = %s %s", request.Method, request.URL.Path)
		}
		if request.Header.Get("X-Bce-Request-Id") != "trace-revoke" {
			t.Fatalf("X-Bce-Request-Id = %q", request.Header.Get("X-Bce-Request-Id"))
		}
		if requests == 1 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"requestId":"missing","code":"DeviceNotFound"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	input := mojingdevice.BaiduRevokeInput{DeviceCode: "ignored", MQTTDeviceKey: "MJABC12345", TraceID: "trace-revoke"}
	if err := client.RevokeDevice(context.Background(), input); err != nil {
		t.Fatalf("first RevokeDevice: %v", err)
	}
	if err := client.RevokeDevice(context.Background(), input); err != nil {
		t.Fatalf("idempotent RevokeDevice: %v", err)
	}
}

func TestNewRejectsUnresolvedSecretReference(t *testing.T) {
	_, err := New(mojingconfig.BaiduIotOpenAPIConfig{
		Endpoint:         "https://iot.baidubce.com",
		AccessKeyRef:     "secret://baidu/access-key",
		SecretKeyRef:     "literal://secret-key",
		IoTCoreID:        "core-001",
		Region:           "gz",
		DeviceTemplateID: "template-001",
	}, mojingconfig.DeviceMQTTConfig{})
	if err == nil || !strings.Contains(err.Error(), "not resolved") {
		t.Fatalf("New error = %v", err)
	}
}

func TestNewRejectsUnsupportedMQTTAuthAlgorithm(t *testing.T) {
	_, err := New(mojingconfig.BaiduIotOpenAPIConfig{
		Endpoint:         "https://iot.baidubce.com",
		AccessKeyRef:     "literal://access-key",
		SecretKeyRef:     "literal://secret-key",
		IoTCoreID:        "core-001",
		Region:           "gz",
		DeviceTemplateID: "template-001",
	}, mojingconfig.DeviceMQTTConfig{Algorithm: "plain"})
	if err == nil || !strings.Contains(err.Error(), "algorithm") {
		t.Fatalf("New error = %v", err)
	}
}

func newTestClient(t *testing.T, endpoint string) *Client {
	t.Helper()
	client, err := New(mojingconfig.BaiduIotOpenAPIConfig{
		Endpoint:         endpoint,
		AccessKeyRef:     "literal://test-ak",
		SecretKeyRef:     "literal://test-sk",
		IoTCoreID:        "core-001",
		Region:           "gz",
		DeviceTemplateID: "template-001",
		TimeoutSeconds:   2,
	}, mojingconfig.DeviceMQTTConfig{
		Port:   1884,
		UseTLS: true,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	client.now = func() time.Time { return time.Date(2026, 7, 10, 4, 0, 0, 0, time.UTC) }
	return client
}
