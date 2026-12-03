package mojinghealth

import (
	"context"
	"errors"
)

type Config struct {
	ServiceName          string
	Version              string
	MQ                   DependencyConfig
	DeviceMQTT           DependencyConfig
	DeviceMQTTPublisher  DependencyConfig
	DeviceMQTTSubscriber DependencyConfig
	DeviceMQTTLease      DependencyConfig
	DeviceRegistration   DependencyConfig
	BaiduIot             DependencyConfig
	DeviceLicense        DependencyConfig
	VolcTOS              DependencyConfig
	VolcRTC              DependencyConfig
	Centrifuge           DependencyConfig
}

type DependencyConfig struct {
	Enabled bool
}

type CheckStatus struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type HealthStatus struct {
	Service string `json:"service"`
	Status  string `json:"status"`
	Version string `json:"version,omitempty"`
}

type ReadyStatus struct {
	Service string                 `json:"service"`
	Ready   bool                   `json:"ready"`
	Checks  map[string]CheckStatus `json:"checks"`
}

type Checker interface {
	Check(ctx context.Context) error
}

type Checkers struct {
	DB                   Checker
	Redis                Checker
	MQ                   Checker
	DeviceMQTT           Checker
	DeviceMQTTPublisher  Checker
	DeviceMQTTSubscriber Checker
	DeviceMQTTLease      Checker
	DeviceRegistration   Checker
	BaiduIot             Checker
	DeviceLicense        Checker
	VolcTOS              Checker
	VolcRTC              Checker
	Centrifuge           Checker
}

type HealthyChecker struct{}

func (HealthyChecker) Check(context.Context) error {
	return nil
}

type FailingChecker struct {
	Err error
}

func (c FailingChecker) Check(context.Context) error {
	if c.Err != nil {
		return c.Err
	}
	return errors.New("dependency check failed")
}

type Service struct {
	config   Config
	checkers Checkers
}

func NewService(config Config, checkers Checkers) *Service {
	if config.ServiceName == "" {
		config.ServiceName = "hotgo"
	}
	return &Service{
		config:   config,
		checkers: checkers,
	}
}

func (s *Service) Health(context.Context) HealthStatus {
	return HealthStatus{
		Service: s.config.ServiceName,
		Status:  "ok",
		Version: s.config.Version,
	}
}

func (s *Service) Ready(ctx context.Context) ReadyStatus {
	checks := map[string]CheckStatus{}
	ready := true

	for name, checker := range map[string]Checker{
		"db":    s.checkers.DB,
		"redis": s.checkers.Redis,
	} {
		status := runCheck(ctx, checker)
		checks[name] = status
		if status.Status == "fail" {
			ready = false
		}
	}

	for name, dependency := range map[string]struct {
		enabled bool
		checker Checker
	}{
		"mq":                     {enabled: s.config.MQ.Enabled, checker: s.checkers.MQ},
		"device_mqtt":            {enabled: s.config.DeviceMQTT.Enabled, checker: s.checkers.DeviceMQTT},
		"device_mqtt_publisher":  {enabled: s.config.DeviceMQTTPublisher.Enabled, checker: s.checkers.DeviceMQTTPublisher},
		"device_mqtt_subscriber": {enabled: s.config.DeviceMQTTSubscriber.Enabled, checker: s.checkers.DeviceMQTTSubscriber},
		"device_mqtt_lease":      {enabled: s.config.DeviceMQTTLease.Enabled, checker: s.checkers.DeviceMQTTLease},
		"device_registration":    {enabled: s.config.DeviceRegistration.Enabled, checker: s.checkers.DeviceRegistration},
		"baidu_iot":              {enabled: s.config.BaiduIot.Enabled, checker: s.checkers.BaiduIot},
		"device_license":         {enabled: s.config.DeviceLicense.Enabled, checker: s.checkers.DeviceLicense},
		"volc_tos":               {enabled: s.config.VolcTOS.Enabled, checker: s.checkers.VolcTOS},
		"volc_rtc":               {enabled: s.config.VolcRTC.Enabled, checker: s.checkers.VolcRTC},
		"centrifuge":             {enabled: s.config.Centrifuge.Enabled, checker: s.checkers.Centrifuge},
	} {
		if !dependency.enabled {
			checks[name] = CheckStatus{Status: "skipped"}
			continue
		}
		status := runCheck(ctx, dependency.checker)
		checks[name] = status
		if status.Status == "fail" {
			ready = false
		}
	}

	return ReadyStatus{
		Service: s.config.ServiceName,
		Ready:   ready,
		Checks:  checks,
	}
}

func runCheck(ctx context.Context, checker Checker) CheckStatus {
	if checker == nil {
		return CheckStatus{Status: "skipped"}
	}
	if err := checker.Check(ctx); err != nil {
		return CheckStatus{Status: "fail", Error: err.Error()}
	}
	return CheckStatus{Status: "ok"}
}
