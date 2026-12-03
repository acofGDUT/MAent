package device

import (
	"context"
	"crypto/hmac"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/logic/mojing/factoryidentity"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/model/mojingconfig"
)

type RegistrationPolicy struct {
	Enabled                   bool
	RegistrationSecret        string
	RegistrationSecretRef     string
	RegistrationSigningKey    string
	RegistrationSigningKeyRef string
	FactoryBatchID            string
	FactoryManufacturedAtMS   int64
	CodePrefix                string
	CodeLength                int
	AutoActivate              bool
}

type BaiduProvisionInput struct {
	DeviceID            string
	DeviceCode          string
	DeviceType          string
	HardwareFingerprint string
	HardwarePublicKey   string
	TraceID             string
}

type BaiduProvisionResult struct {
	Provider         string
	IoTCoreID        string
	Region           string
	MQTTDeviceKey    string
	MQTTDeviceSecret string
	MQTTSecretRef    string
	AuthAlgorithm    string
	BrokerHost       string
	BrokerPort       int
	UseTLS           bool
}

type BaiduProvisioner interface {
	ProvisionDevice(ctx context.Context, in BaiduProvisionInput) (BaiduProvisionResult, error)
}

type BaiduRevokeInput struct {
	DeviceID      string
	DeviceCode    string
	MQTTDeviceKey string
	TraceID       string
}

type BaiduDeviceRevoker interface {
	RevokeDevice(ctx context.Context, in BaiduRevokeInput) error
}

var registrationMu sync.RWMutex
var registrationPolicyOverride *RegistrationPolicy
var baiduProvisionerOverride BaiduProvisioner
var baiduProvisionerProduction BaiduProvisioner
var baiduDeviceRevokerOverride BaiduDeviceRevoker
var baiduDeviceRevokerProduction BaiduDeviceRevoker

func SetRegistrationPolicyForTest(policy RegistrationPolicy) func() {
	registrationMu.Lock()
	previous := registrationPolicyOverride
	copy := policy
	registrationPolicyOverride = &copy
	registrationMu.Unlock()
	return func() {
		registrationMu.Lock()
		registrationPolicyOverride = previous
		registrationMu.Unlock()
	}
}

func SetBaiduProvisionerForTest(provider BaiduProvisioner) func() {
	registrationMu.Lock()
	previous := baiduProvisionerOverride
	baiduProvisionerOverride = provider
	registrationMu.Unlock()
	return func() {
		registrationMu.Lock()
		baiduProvisionerOverride = previous
		registrationMu.Unlock()
	}
}

func SetBaiduDeviceRevokerForTest(provider BaiduDeviceRevoker) func() {
	registrationMu.Lock()
	previous := baiduDeviceRevokerOverride
	baiduDeviceRevokerOverride = provider
	registrationMu.Unlock()
	return func() {
		registrationMu.Lock()
		baiduDeviceRevokerOverride = previous
		registrationMu.Unlock()
	}
}

func ConfigureBaiduProvisioner(provider BaiduProvisioner) {
	registrationMu.Lock()
	baiduProvisionerProduction = provider
	registrationMu.Unlock()
}

func ConfigureBaiduDeviceRevoker(provider BaiduDeviceRevoker) {
	registrationMu.Lock()
	baiduDeviceRevokerProduction = provider
	registrationMu.Unlock()
}

func BaiduProvisionerConfigured() bool {
	registrationMu.RLock()
	defer registrationMu.RUnlock()
	return baiduProvisionerOverride != nil || baiduProvisionerProduction != nil
}

func registrationPolicy(ctx context.Context) RegistrationPolicy {
	registrationMu.RLock()
	if registrationPolicyOverride != nil {
		policy := *registrationPolicyOverride
		registrationMu.RUnlock()
		return policy
	}
	registrationMu.RUnlock()
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return RegistrationPolicy{}
	}
	return RegistrationPolicy{
		Enabled:                   config.DeviceRegistration.Enabled,
		RegistrationSecret:        config.DeviceRegistration.RegistrationSecret,
		RegistrationSecretRef:     config.DeviceRegistration.RegistrationSecretRef,
		RegistrationSigningKey:    config.DeviceRegistration.RegistrationSigningKey,
		RegistrationSigningKeyRef: config.DeviceRegistration.RegistrationSigningKeyRef,
		FactoryBatchID:            config.DeviceRegistration.FactoryBatchID,
		FactoryManufacturedAtMS:   config.DeviceRegistration.FactoryManufacturedAtMS,
		CodePrefix:                config.DeviceRegistration.CodePrefix,
		CodeLength:                config.DeviceRegistration.CodeLength,
		AutoActivate:              config.DeviceRegistration.AutoActivate,
	}
}

func baiduProvisioner() BaiduProvisioner {
	registrationMu.RLock()
	defer registrationMu.RUnlock()
	if baiduProvisionerOverride != nil {
		return baiduProvisionerOverride
	}
	return baiduProvisionerProduction
}

func baiduDeviceRevoker() BaiduDeviceRevoker {
	registrationMu.RLock()
	defer registrationMu.RUnlock()
	if baiduDeviceRevokerOverride != nil {
		return baiduDeviceRevokerOverride
	}
	return baiduDeviceRevokerProduction
}

func validateRegistrationRequest(ctx context.Context, req g.Map, policy RegistrationPolicy) (factoryidentity.RegistrationClaims, error) {
	_ = ctx
	if !policy.Enabled {
		return factoryidentity.RegistrationClaims{}, nil
	}
	provided := shared.StringField(req, "registration_secret")
	if policy.signedSecretConfigurationPresent() {
		_, expectedClaims, err := policy.issueRegistrationSecret()
		if err != nil {
			return factoryidentity.RegistrationClaims{}, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_REGISTER_SECRET_UNRESOLVED")
		}
		claims, err := factoryidentity.VerifyRegistrationSecret(provided, policy.signingKey())
		if err != nil {
			legacySecret := policy.expectedSecret()
			if legacySecret != "" && hmac.Equal([]byte(provided), []byte(legacySecret)) {
				return factoryidentity.RegistrationClaims{}, nil
			}
			return factoryidentity.RegistrationClaims{}, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_REGISTER_SECRET_INVALID")
		}
		if claims.BatchID != expectedClaims.BatchID || claims.ManufacturedAtMS != expectedClaims.ManufacturedAtMS {
			return factoryidentity.RegistrationClaims{}, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_REGISTER_SECRET_INVALID")
		}
		return claims, nil
	}
	expected := policy.expectedSecret()
	if expected == "" {
		return factoryidentity.RegistrationClaims{}, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_REGISTER_SECRET_UNRESOLVED")
	}
	if !hmac.Equal([]byte(provided), []byte(expected)) {
		return factoryidentity.RegistrationClaims{}, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_REGISTER_SECRET_INVALID")
	}
	return factoryidentity.RegistrationClaims{}, nil
}

func (p RegistrationPolicy) expectedSecret() string {
	if strings.TrimSpace(p.RegistrationSecret) != "" {
		return strings.TrimSpace(p.RegistrationSecret)
	}
	ref := strings.TrimSpace(p.RegistrationSecretRef)
	if strings.HasPrefix(ref, "literal://") {
		return strings.TrimPrefix(ref, "literal://")
	}
	return ""
}

func (p RegistrationPolicy) signedSecretConfigurationPresent() bool {
	return strings.TrimSpace(p.RegistrationSigningKey) != "" ||
		strings.TrimSpace(p.RegistrationSigningKeyRef) != "" ||
		strings.TrimSpace(p.FactoryBatchID) != "" ||
		p.FactoryManufacturedAtMS != 0
}

func (p RegistrationPolicy) signingKey() string {
	if strings.TrimSpace(p.RegistrationSigningKey) != "" {
		return strings.TrimSpace(p.RegistrationSigningKey)
	}
	ref := strings.TrimSpace(p.RegistrationSigningKeyRef)
	if strings.HasPrefix(ref, "literal://") {
		return strings.TrimSpace(strings.TrimPrefix(ref, "literal://"))
	}
	return ""
}

func (p RegistrationPolicy) issueRegistrationSecret() (string, factoryidentity.RegistrationClaims, error) {
	return factoryidentity.IssueRegistrationSecret(
		p.signingKey(),
		p.FactoryBatchID,
		p.FactoryManufacturedAtMS,
	)
}
