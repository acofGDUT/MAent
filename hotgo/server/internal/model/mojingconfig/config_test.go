package mojingconfig

import (
	"os"
	"strings"
	"testing"
)

func TestParseExampleConfigIncludesMojingRuntimeDependencies(t *testing.T) {
	data, err := os.ReadFile("../../../manifest/config/config.example.yaml")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	config, err := ParseConfigYAML(data)
	if err != nil {
		t.Fatalf("ParseConfigYAML() error = %v", err)
	}

	if config.MQ.Driver != "kafka" {
		t.Fatalf("MQ.Driver = %q, want kafka", config.MQ.Driver)
	}
	if !config.Runtime.Enabled {
		t.Fatalf("Runtime.Enabled = false, want true")
	}
	if config.Runtime.StableMediaBaseURL == "" {
		t.Fatalf("Runtime.StableMediaBaseURL is empty")
	}
	if config.Runtime.Postgres.Host == "" {
		t.Fatalf("Runtime.Postgres.Host is empty")
	}
	if config.Runtime.Postgres.Database != "Mojing" {
		t.Fatalf("Runtime.Postgres.Database = %q, want Mojing", config.Runtime.Postgres.Database)
	}
	if config.Runtime.Auth.AgentProjectionTokenRef != "env://MOJING_AGENT_PROJECTION_TOKEN" {
		t.Fatalf("Runtime.Auth.AgentProjectionTokenRef = %q", config.Runtime.Auth.AgentProjectionTokenRef)
	}
	if !config.Runtime.Redis.Enabled {
		t.Fatalf("Runtime.Redis.Enabled = false, want true")
	}
	if config.Runtime.Redis.Address == "" {
		t.Fatalf("Runtime.Redis.Address is empty")
	}
	if config.MQ.SkinAnalysis.Topic != "skin_analysis" {
		t.Fatalf("SkinAnalysis.Topic = %q, want skin_analysis", config.MQ.SkinAnalysis.Topic)
	}
	if len(config.MQ.SkinAnalysis.EventTypes()) != 5 {
		t.Fatalf("SkinAnalysis.EventTypes length = %d, want 5", len(config.MQ.SkinAnalysis.EventTypes()))
	}
	if config.MQ.SkinAnalysis.EventTypes()[0] != "skin_analysis.accepted" {
		t.Fatalf("first SkinAnalysis event = %q", config.MQ.SkinAnalysis.EventTypes()[0])
	}
	if config.MQ.SkinVault.Topic != "skincare_cabinet" {
		t.Fatalf("SkinVault.Topic = %q, want skincare_cabinet", config.MQ.SkinVault.Topic)
	}
	if len(config.MQ.SkinVault.EventTypesWithPrefix("skincare_cabinet.")) != 5 {
		t.Fatalf("SkinVault.EventTypes length = %d, want 5", len(config.MQ.SkinVault.EventTypesWithPrefix("skincare_cabinet.")))
	}
	if config.MQ.SkinVault.EventTypesWithPrefix("skincare_cabinet.")[0] != "skincare_cabinet.accepted" {
		t.Fatalf("first SkinVault event = %q", config.MQ.SkinVault.EventTypesWithPrefix("skincare_cabinet.")[0])
	}
	if config.MQ.DeepResearch.Topic != "deep_research" {
		t.Fatalf("DeepResearch.Topic = %q, want deep_research", config.MQ.DeepResearch.Topic)
	}
	if len(config.MQ.DeepResearch.EventTypesWithPrefix("deep_research.")) != 5 {
		t.Fatalf("DeepResearch.EventTypes length = %d, want 5", len(config.MQ.DeepResearch.EventTypesWithPrefix("deep_research.")))
	}
	if config.MQ.DeepResearch.EventTypesWithPrefix("deep_research.")[0] != "deep_research.accepted" {
		t.Fatalf("first DeepResearch event = %q", config.MQ.DeepResearch.EventTypesWithPrefix("deep_research.")[0])
	}
	if config.MQ.SkinDiary.Topic != "skin_diary" {
		t.Fatalf("SkinDiary.Topic = %q, want skin_diary", config.MQ.SkinDiary.Topic)
	}
	if len(config.MQ.SkinDiary.EventTypesWithPrefix("skin_diary.")) != 5 {
		t.Fatalf("SkinDiary.EventTypes length = %d, want 5", len(config.MQ.SkinDiary.EventTypesWithPrefix("skin_diary.")))
	}
	if config.MQ.SkinDiary.ConsumerGroup != "hotgo-skindiary-consumer-local" {
		t.Fatalf("SkinDiary.ConsumerGroup = %q, want hotgo-skindiary-consumer-local", config.MQ.SkinDiary.ConsumerGroup)
	}
	if config.MQ.HardwareDialogue.Topic != "hardware_dialogue" {
		t.Fatalf("HardwareDialogue.Topic = %q, want hardware_dialogue", config.MQ.HardwareDialogue.Topic)
	}
	if config.MQ.HardwareDialogue.ConsumerGroup != "hotgo-hardware-dialogue-consumer-local" {
		t.Fatalf("HardwareDialogue.ConsumerGroup = %q, want hotgo-hardware-dialogue-consumer-local", config.MQ.HardwareDialogue.ConsumerGroup)
	}
	if config.DeviceMQTT.Provider != "baidu-iot" {
		t.Fatalf("DeviceMQTT.Provider = %q, want baidu-iot", config.DeviceMQTT.Provider)
	}
	if config.DeviceMQTT.Port != 1884 || !config.DeviceMQTT.UseTLS {
		t.Fatalf("DeviceMQTT broker config = port %d tls %v, want 1884/tls", config.DeviceMQTT.Port, config.DeviceMQTT.UseTLS)
	}
	if config.DeviceMQTT.DeviceSecret != "" {
		t.Fatalf("DeviceMQTT.DeviceSecret in example should be empty")
	}
	if config.DeviceMQTT.BackendIdentityMode != "static" {
		t.Fatalf("DeviceMQTT.BackendIdentityMode = %q, want static", config.DeviceMQTT.BackendIdentityMode)
	}
	if config.DeviceMQTT.SubscribeTopicPattern != "$iot/+/user/+" {
		t.Fatalf("DeviceMQTT.SubscribeTopicPattern = %q, want $iot/+/user/+", config.DeviceMQTT.SubscribeTopicPattern)
	}
	if config.DeviceMQTT.RegistryLease.BaseURL == "" {
		t.Fatalf("DeviceMQTT.RegistryLease.BaseURL is empty")
	}
	if !config.BaiduIotOpenAPI.Enabled {
		t.Fatalf("BaiduIotOpenAPI.Enabled = false, want true")
	}
	if config.BaiduIotOpenAPI.Endpoint == "" || config.BaiduIotOpenAPI.AccessKeyRef == "" || config.BaiduIotOpenAPI.SecretKeyRef == "" {
		t.Fatalf("BaiduIotOpenAPI config is incomplete: %#v", config.BaiduIotOpenAPI)
	}
	if config.DeviceRegistration.RegistrationSecretRef == "" || config.DeviceRegistration.RegistrationSecretRef == "change-me-in-prod" {
		t.Fatalf("DeviceRegistration.RegistrationSecretRef must be a placeholder ref, got %q", config.DeviceRegistration.RegistrationSecretRef)
	}
	if config.DeviceRegistration.PairingSessionTTLSeconds != 1800 {
		t.Fatalf("DeviceRegistration.PairingSessionTTLSeconds = %d, want production default 1800", config.DeviceRegistration.PairingSessionTTLSeconds)
	}
	if !config.DeviceLicense.RequireForActivation {
		t.Fatalf("DeviceLicense.RequireForActivation = false, want true")
	}
	if config.VolcTOS.PublicEndpoint == "" || config.VolcTOS.FirmwareBucket == "" {
		t.Fatalf("VolcTOS public/firmware config is incomplete: %#v", config.VolcTOS)
	}
	if config.VolcRTC.AgentBackendURL == "" || config.VolcRTC.CallbackBaseURL == "" || config.VolcRTC.CallbackSignatureRef == "" {
		t.Fatalf("VolcRTC AgentBackendURL/CallbackBaseURL is incomplete: %#v", config.VolcRTC)
	}
	if !strings.HasPrefix(config.VolcRTC.AgentForwardPublicURL, "https://") {
		t.Fatalf("VolcRTC.AgentForwardPublicURL = %q, want https URL", config.VolcRTC.AgentForwardPublicURL)
	}
	if config.Public.AgentForwardPath == "" || config.Public.VolcCallbackPath == "" {
		t.Fatalf("Public paths are incomplete: %#v", config.Public)
	}
	if !config.HardwareAdmin.RequireReason {
		t.Fatalf("HardwareAdmin.RequireReason = false, want true")
	}
	if config.Centrifuge.APIURL == "" {
		t.Fatalf("Centrifuge.APIURL is empty")
	}
}
