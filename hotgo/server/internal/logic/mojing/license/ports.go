package license

import (
	"context"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/mojingconfig"
)

type LicenseProviderInput struct {
	DeviceID           string
	Provider           string
	ProductNo          string
	ProviderDeviceID   string
	LicenseType        string
	ProviderDeviceType string
	TraceID            string
}

type LicenseProviderResult struct {
	ProductNo              string
	ProviderDeviceID       string
	LicenseType            string
	ProviderDeviceType     string
	CredentialObjectKey    string
	CredentialMediaAssetID string
	ProviderPayload        g.Map
}

type LicenseProvider interface {
	BindAndActivate(ctx context.Context, in LicenseProviderInput) (LicenseProviderResult, error)
}

type LicenseProviderError struct {
	Code    string
	Message string
	Payload g.Map
}

func (e LicenseProviderError) Error() string {
	if strings.TrimSpace(e.Message) == "" {
		return strings.TrimSpace(e.Code)
	}
	if strings.TrimSpace(e.Code) == "" {
		return strings.TrimSpace(e.Message)
	}
	return strings.TrimSpace(e.Code) + ": " + strings.TrimSpace(e.Message)
}

var licenseProviderMu sync.RWMutex
var licenseProviderOverride LicenseProvider
var licenseProviderOverrideSet bool

func SetLicenseProviderForTest(provider LicenseProvider) func() {
	licenseProviderMu.Lock()
	previous := licenseProviderOverride
	previousSet := licenseProviderOverrideSet
	licenseProviderOverride = provider
	licenseProviderOverrideSet = true
	licenseProviderMu.Unlock()
	return func() {
		licenseProviderMu.Lock()
		licenseProviderOverride = previous
		licenseProviderOverrideSet = previousSet
		licenseProviderMu.Unlock()
	}
}

func configuredLicenseProvider(ctx context.Context) LicenseProvider {
	licenseProviderMu.RLock()
	override := licenseProviderOverride
	overrideSet := licenseProviderOverrideSet
	licenseProviderMu.RUnlock()
	if overrideSet {
		return override
	}
	if override != nil {
		return override
	}
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return nil
	}
	providerConfig, ok := volcRTCProviderConfigFromMojingConfig(config)
	if !ok {
		return nil
	}
	return newVolcRTCLicenseProvider(providerConfig)
}
