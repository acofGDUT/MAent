package device

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/errors/gcode"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
)

type ActivationPolicy struct {
	RequireMQTT      bool
	RequireLicense   bool
	RequireReachable bool
	LicenseProvider  string
}

var activationPolicyMu sync.RWMutex
var activationPolicyOverride *ActivationPolicy

func SetActivationPolicyForTest(policy ActivationPolicy) func() {
	activationPolicyMu.Lock()
	previous := activationPolicyOverride
	copy := policy
	activationPolicyOverride = &copy
	activationPolicyMu.Unlock()
	return func() {
		activationPolicyMu.Lock()
		activationPolicyOverride = previous
		activationPolicyMu.Unlock()
	}
}

func activationPolicy(ctx context.Context) ActivationPolicy {
	activationPolicyMu.RLock()
	if activationPolicyOverride != nil {
		policy := *activationPolicyOverride
		activationPolicyMu.RUnlock()
		return normalizeActivationPolicy(policy)
	}
	activationPolicyMu.RUnlock()
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return ActivationPolicy{RequireMQTT: true, RequireReachable: true, LicenseProvider: "volc_rtc"}
	}
	return normalizeActivationPolicy(ActivationPolicy{
		RequireMQTT:      true,
		RequireLicense:   config.DeviceLicense.Enabled && config.DeviceLicense.RequireForActivation,
		RequireReachable: true,
		LicenseProvider:  config.DeviceLicense.Provider,
	})
}

func normalizeActivationPolicy(policy ActivationPolicy) ActivationPolicy {
	if policy.LicenseProvider == "" {
		policy.LicenseProvider = "volc_rtc"
	}
	return policy
}

func (s *sMojingDevice) ensureDeviceActivationReady(ctx context.Context, deviceID string) error {
	state, err := s.deviceLifecycleState(ctx, deviceID)
	if err != nil {
		return err
	}
	if err := rejectTerminalLifecycle(state); err != nil {
		return err
	}
	if err := s.ensureActivationPrerequisites(ctx, deviceID); err != nil {
		return err
	}
	if activationPolicy(ctx).RequireReachable {
		return s.ensureDeviceReachable(ctx, deviceID)
	}
	return nil
}

func (s *sMojingDevice) ensureDeviceBindable(ctx context.Context, deviceID string) error {
	state, err := s.deviceLifecycleState(ctx, deviceID)
	if err != nil {
		return err
	}
	if err := rejectTerminalLifecycle(state); err != nil {
		return err
	}
	if state != "activated" {
		return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_NOT_ACTIVATED")
	}
	return s.ensureActivationPrerequisites(ctx, deviceID)
}

func (s *sMojingDevice) ensureActivationPrerequisites(ctx context.Context, deviceID string) error {
	policy := activationPolicy(ctx)
	if policy.RequireMQTT {
		ok, err := mojingdb.DB().GetValue(ctx, `
			select exists(
			  select 1 from backend.device_mqtt_credentials
			  where device_id = $1 and credential_status = 'active' and deleted = false
			)
		`, deviceID)
		if err != nil {
			return err
		}
		if !ok.Bool() {
			return shared.Fail(gcode.CodeNotFound, "DEVICE_MQTT_CREDENTIAL_NOT_FOUND")
		}
	}
	if policy.RequireLicense {
		ok, err := mojingdb.DB().GetValue(ctx, `
			select exists(
			  select 1 from backend.device_licenses
			  where device_id = $1 and license_provider = $2 and license_status = 'activated' and deleted = false
			)
		`, deviceID, policy.LicenseProvider)
		if err != nil {
			return err
		}
		if !ok.Bool() {
			return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_LICENSE_NOT_ACTIVATED")
		}
	}
	return nil
}

func (s *sMojingDevice) ensureDeviceReachable(ctx context.Context, deviceID string) error {
	ok, err := mojingdb.DB().GetValue(ctx, `
		select exists(
		  select 1 from backend.device_state_current
		  where device_id = $1 and online_state = 'online' and mqtt_state = 'connected' and deleted = false
		)
	`, deviceID)
	if err != nil {
		return err
	}
	if !ok.Bool() {
		return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_OFFLINE")
	}
	return nil
}

func (s *sMojingDevice) deviceLifecycleState(ctx context.Context, deviceID string) (string, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select lifecycle_status
		from backend.devices
		where id = $1 and deleted = false
	`, deviceID)
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	return record["lifecycle_status"].String(), nil
}

func rejectTerminalLifecycle(state string) error {
	switch state {
	case "disabled":
		return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_DISABLED")
	case "retired":
		return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_RETIRED")
	default:
		return nil
	}
}
