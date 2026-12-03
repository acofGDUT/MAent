package mojinghealth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"hotgo/internal/model/mojingconfig"
)

func TestVolcRTCReadinessRejectsHTTPAgentForwardURL(t *testing.T) {
	checker := VolcRTCConfigChecker{Config: mojingconfig.VolcRTCConfig{
		AppID:                 "app-id",
		AppKeyRef:             "env://VOLC_RTC_APP_KEY",
		AccessKeyRef:          "env://VOLC_ACCESS_KEY",
		SecretKeyRef:          "env://VOLC_SECRET_KEY",
		AgentBackendURL:       "http://agent.internal/agent/ingress",
		AgentForwardPublicURL: "http://118.145.191.187/app-api/agent/forward/v1/chat/completions",
		CallbackBaseURL:       "http://118.145.191.187/app-api/volc/callback",
		CallbackSignatureRef:  "env://VOLC_RTC_CALLBACK_SIGNATURE",
	}}

	err := checker.Check(context.Background())
	if err == nil || !strings.Contains(err.Error(), "must use https") {
		t.Fatalf("Check() error = %v, want HTTPS validation error", err)
	}
}

func TestBaiduIotReadinessRequiresProductionProvider(t *testing.T) {
	checker := BaiduIotConfigChecker{
		Config: mojingconfig.BaiduIotOpenAPIConfig{
			Endpoint:         "https://iot.baidubce.com",
			AccessKeyRef:     "literal://ak",
			SecretKeyRef:     "literal://sk",
			IoTCoreID:        "core-001",
			Region:           "gz",
			DeviceTemplateID: "template-001",
		},
		ProviderConfigured: func() bool { return false },
	}
	err := checker.Check(context.Background())
	if err == nil || !strings.Contains(err.Error(), "production provider") {
		t.Fatalf("Check error = %v, want provider configuration failure", err)
	}
	checker.ProviderConfigured = func() bool { return true }
	if err := checker.Check(context.Background()); err != nil {
		t.Fatalf("Check with provider: %v", err)
	}
}

func TestCentrifugeReadinessRequiresMatchingTokenSecret(t *testing.T) {
	checker := CentrifugeConfigChecker{Config: mojingconfig.CentrifugeConfig{
		APIURL: "http://centrifuge-api/api",
		APIKey: "api-key",
	}}
	if err := checker.Check(context.Background()); err == nil || !strings.Contains(err.Error(), "tokenHmacSecretKey") {
		t.Fatalf("Check() error = %v, want token secret validation error", err)
	}
	checker.Config.TokenHMACSecretKey = "matching-secret"
	if err := checker.Check(context.Background()); err != nil {
		t.Fatalf("Check() with token secret: %v", err)
	}
}

func TestReadySkipsMqWhenConsumerDisabled(t *testing.T) {
	service := NewService(Config{
		ServiceName: "hotgo",
		MQ: DependencyConfig{
			Enabled: false,
		},
	}, Checkers{
		DB:    HealthyChecker{},
		Redis: HealthyChecker{},
		MQ:    FailingChecker{Err: errors.New("mq unavailable")},
	})

	status := service.Ready(context.Background())
	if !status.Ready {
		t.Fatalf("Ready = false, want true")
	}
	if status.Checks["mq"].Status != "skipped" {
		t.Fatalf("mq status = %q, want skipped", status.Checks["mq"].Status)
	}
	if status.Checks["device_mqtt"].Status != "skipped" {
		t.Fatalf("device_mqtt status = %q, want skipped", status.Checks["device_mqtt"].Status)
	}
}

func TestReadyFailsWhenEnabledDependencyFails(t *testing.T) {
	service := NewService(Config{
		ServiceName: "hotgo",
		MQ: DependencyConfig{
			Enabled: true,
		},
		DeviceMQTT:         DependencyConfig{Enabled: true},
		DeviceRegistration: DependencyConfig{Enabled: true},
		BaiduIot:           DependencyConfig{Enabled: true},
		DeviceLicense:      DependencyConfig{Enabled: true},
		VolcTOS:            DependencyConfig{Enabled: true},
		VolcRTC:            DependencyConfig{Enabled: true},
	}, Checkers{
		DB:                 HealthyChecker{},
		Redis:              HealthyChecker{},
		MQ:                 FailingChecker{Err: errors.New("mq unavailable")},
		DeviceMQTT:         FailingChecker{Err: errors.New("device mqtt unavailable")},
		DeviceRegistration: FailingChecker{Err: errors.New("device registration missing secret ref")},
		BaiduIot:           FailingChecker{Err: errors.New("baidu iot missing endpoint")},
		DeviceLicense:      FailingChecker{Err: errors.New("device license missing provider")},
		VolcTOS:            FailingChecker{Err: errors.New("volc tos missing bucket")},
		VolcRTC:            FailingChecker{Err: errors.New("volc rtc missing app id")},
	})

	status := service.Ready(context.Background())
	if status.Ready {
		t.Fatalf("Ready = true, want false")
	}
	if status.Checks["mq"].Status != "fail" {
		t.Fatalf("mq status = %q, want fail", status.Checks["mq"].Status)
	}
	if status.Checks["device_mqtt"].Status != "fail" {
		t.Fatalf("device_mqtt status = %q, want fail", status.Checks["device_mqtt"].Status)
	}
	for _, name := range []string{"device_registration", "baidu_iot", "device_license", "volc_tos", "volc_rtc"} {
		if status.Checks[name].Status != "fail" {
			t.Fatalf("%s status = %q, want fail", name, status.Checks[name].Status)
		}
	}
}

func TestReadyReportsDeviceMQTTSubcomponents(t *testing.T) {
	service := NewService(Config{
		ServiceName:          "hotgo",
		DeviceMQTT:           DependencyConfig{Enabled: true},
		DeviceMQTTPublisher:  DependencyConfig{Enabled: true},
		DeviceMQTTSubscriber: DependencyConfig{Enabled: true},
		DeviceMQTTLease:      DependencyConfig{Enabled: true},
	}, Checkers{
		DB:                   HealthyChecker{},
		Redis:                HealthyChecker{},
		DeviceMQTT:           HealthyChecker{},
		DeviceMQTTPublisher:  HealthyChecker{},
		DeviceMQTTSubscriber: FailingChecker{Err: errors.New("subscribe failed")},
		DeviceMQTTLease:      HealthyChecker{},
	})

	status := service.Ready(context.Background())
	if status.Ready {
		t.Fatalf("Ready = true, want false")
	}
	if status.Checks["device_mqtt_publisher"].Status != "ok" {
		t.Fatalf("device_mqtt_publisher = %#v", status.Checks["device_mqtt_publisher"])
	}
	if status.Checks["device_mqtt_subscriber"].Status != "fail" {
		t.Fatalf("device_mqtt_subscriber = %#v", status.Checks["device_mqtt_subscriber"])
	}
	if status.Checks["device_mqtt_lease"].Status != "ok" {
		t.Fatalf("device_mqtt_lease = %#v", status.Checks["device_mqtt_lease"])
	}
}
