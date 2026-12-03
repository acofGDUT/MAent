package baiduiot

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	mojingdevice "hotgo/internal/logic/mojing/device"
	"hotgo/internal/model/mojingconfig"
)

func TestRealBaiduIotProviderSmoke(t *testing.T) {
	if os.Getenv("HOTGO_VALIDATE_REAL_BAIDU_IOT") != "1" {
		t.Skip("set HOTGO_VALIDATE_REAL_BAIDU_IOT=1 to call the configured Baidu IoT OpenAPI")
	}
	configPath := filepath.Join("..", "..", "..", "manifest", "config", "config.yaml")
	encoded, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	config, err := mojingconfig.ParseConfigYAML(encoded)
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	client, err := New(config.BaiduIotOpenAPI, config.DeviceMQTT)
	if err != nil {
		t.Fatalf("configure provider: %v", err)
	}
	deviceName := fmt.Sprintf("hg_provider_smoke_%d", time.Now().UnixMilli())
	result, err := client.ProvisionDevice(context.Background(), mojingdevice.BaiduProvisionInput{
		DeviceCode: deviceName,
		TraceID:    "hotgo-real-baidu-provider-smoke",
	})
	if err != nil {
		t.Fatalf("provision real device: %v", err)
	}
	if result.MQTTDeviceKey != deviceName || result.MQTTDeviceSecret == "" {
		t.Fatalf("real provider returned incomplete identity for %s", deviceName)
	}
	t.Cleanup(func() {
		path := fmt.Sprintf("/v1/iotcore/%s/device/%s", client.iotCoreID, deviceName)
		if err := client.call(context.Background(), http.MethodDelete, path, nil, "hotgo-real-baidu-provider-smoke-cleanup", nil); err != nil {
			t.Errorf("delete real smoke device %s: %v", deviceName, err)
		}
	})
}
