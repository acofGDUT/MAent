package mojingconfig

import (
	"os"
	"strings"
	"testing"
)

func TestRealConfigHardwareDependencies(t *testing.T) {
	if os.Getenv("HOTGO_VALIDATE_REAL_CONFIG") != "1" {
		t.Skip("set HOTGO_VALIDATE_REAL_CONFIG=1 to validate local manifest/config/config.yaml")
	}
	config, err := LoadFromEnvFile()
	if err != nil {
		t.Fatalf("LoadFromEnvFile: %v", err)
	}
	if !config.DeviceMQTT.Enabled {
		t.Fatalf("DeviceMQTT.Enabled = false, want true")
	}
	if strings.TrimSpace(config.DeviceMQTT.DeviceKey) == "" {
		t.Fatalf("DeviceMQTT.DeviceKey is empty")
	}
	if strings.TrimSpace(config.DeviceMQTT.DeviceSecret) == "" {
		t.Fatalf("DeviceMQTT.DeviceSecret is empty")
	}
	if config.DeviceMQTT.SubscribeTopicPattern != "$iot/+/user/+" {
		t.Fatalf("DeviceMQTT.SubscribeTopicPattern = %q, want $iot/+/user/+", config.DeviceMQTT.SubscribeTopicPattern)
	}
	if strings.TrimSpace(config.DeviceLicense.Provider) == "" {
		t.Fatalf("DeviceLicense.Provider is empty")
	}
	if strings.TrimSpace(config.VolcRTC.AppID) == "" {
		t.Fatalf("VolcRTC.AppID is empty")
	}
	if strings.TrimSpace(config.VolcRTC.AgentBackendURL) == "" {
		t.Fatalf("VolcRTC.AgentBackendURL is empty")
	}
	if !strings.HasPrefix(strings.TrimSpace(config.VolcRTC.AgentForwardPublicURL), "https://") {
		t.Fatalf("VolcRTC.AgentForwardPublicURL = %q, want https URL", config.VolcRTC.AgentForwardPublicURL)
	}
	if strings.TrimSpace(config.VolcRTC.CallbackSignatureRef) == "" {
		t.Fatalf("VolcRTC.CallbackSignatureRef is empty")
	}
	if strings.TrimSpace(config.Public.AgentForwardPath) == "" {
		t.Fatalf("Public.AgentForwardPath is empty")
	}
}
