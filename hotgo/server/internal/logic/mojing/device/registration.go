package device

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

type registrationMQTTCredential struct {
	Provider      string
	IoTCoreID     string
	Region        string
	DeviceKey     string
	DeviceSecret  string
	SecretRef     string
	AuthAlgorithm string
	BrokerHost    string
	BrokerPort    int
	UseTLS        bool
}

func generateDeviceCode(policy RegistrationPolicy) string {
	prefix := strings.TrimSpace(policy.CodePrefix)
	if prefix == "" {
		prefix = "MJ"
	}
	suffixLength := policy.CodeLength
	if suffixLength <= 0 {
		suffixLength = 8
	}
	token := strings.ToUpper(shared.HashShort(shared.RandomToken()))
	for len(token) < suffixLength {
		token += strings.ToUpper(shared.HashShort(shared.RandomToken()))
	}
	return prefix + token[:suffixLength]
}

func normalizeHardwareFingerprint(req g.Map) string {
	return strings.ToLower(shared.FirstText(
		shared.StringField(req, "hardware_fingerprint"),
		shared.StringField(req, "hardware_fingerprint_hint"),
	))
}

func normalizeDeviceSN(req g.Map, hardwareFingerprint string) string {
	return strings.ToUpper(strings.TrimSpace(shared.FirstText(
		shared.StringField(req, "device_sn"),
		hardwareFingerprint,
	)))
}

func (s *sMojingDevice) registrationMQTTCredential(ctx context.Context, deviceID, deviceCode, deviceType, fingerprint, publicKey string, req g.Map) (registrationMQTTCredential, error) {
	provider := baiduProvisioner()
	if provider == nil {
		return registrationMQTTCredential{}, shared.Fail(gcode.CodeBusinessValidationFailed, "BAIDU_IOT_PROVIDER_NOT_CONFIGURED")
	}
	result, err := provider.ProvisionDevice(ctx, BaiduProvisionInput{
		DeviceID:            deviceID,
		DeviceCode:          deviceCode,
		DeviceType:          deviceType,
		HardwareFingerprint: fingerprint,
		HardwarePublicKey:   publicKey,
		TraceID:             shared.StringField(req, "trace_id"),
	})
	if err != nil {
		return registrationMQTTCredential{}, err
	}
	brokerPort := result.BrokerPort
	if brokerPort == 0 {
		brokerPort = 1884
	}
	return registrationMQTTCredential{
		Provider:      shared.FirstText(result.Provider, "baidu-iot"),
		IoTCoreID:     result.IoTCoreID,
		Region:        result.Region,
		DeviceKey:     shared.FirstText(result.MQTTDeviceKey, deviceCode),
		DeviceSecret:  result.MQTTDeviceSecret,
		SecretRef:     shared.FirstText(result.MQTTSecretRef, "secret-ref:"+shared.HashShort(result.MQTTDeviceKey)),
		AuthAlgorithm: shared.FirstText(result.AuthAlgorithm, "MD5"),
		BrokerHost:    result.BrokerHost,
		BrokerPort:    brokerPort,
		UseTLS:        result.UseTLS,
	}, nil
}

func (s *sMojingDevice) markDeviceRegistered(ctx context.Context, deviceID string) error {
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set lifecycle_status = 'registered', updated_at = now()
		where id = $1 and lifecycle_status = 'provisioning' and deleted = false
	`, deviceID)
	return err
}

func (s *sMojingDevice) recordRegistrationError(ctx context.Context, deviceID, code, message, traceID string) error {
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set last_registration_error_code = $2,
		    last_registration_error_message = $3,
		    last_registration_trace_id = coalesce($4, last_registration_trace_id),
		    updated_at = now()
		where id = $1 and deleted = false
	`, deviceID, shared.NullText(code), shared.NullText(message), shared.NullText(traceID))
	return err
}

func (s *sMojingDevice) clearRegistrationError(ctx context.Context, deviceID string) error {
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set last_registration_error_code = null,
		    last_registration_error_message = null,
		    updated_at = now()
		where id = $1 and deleted = false
	`, deviceID)
	return err
}
