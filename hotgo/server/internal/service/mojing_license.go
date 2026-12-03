package service

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

type IMojingLicense interface {
	BindLicense(ctx context.Context, deviceID string, req g.Map) (g.Map, error)
	ActivateLicense(ctx context.Context, deviceID, provider string, req g.Map) (g.Map, error)
	FailLicense(ctx context.Context, deviceID, provider string, req g.Map) (g.Map, error)
	RetryLicense(ctx context.Context, deviceID, provider string, req g.Map) (g.Map, error)
	LicenseStatus(ctx context.Context, deviceID, provider string) (g.Map, error)
	LicenseCredential(ctx context.Context, deviceID, provider string) (g.Map, error)
}

var localMojingLicense IMojingLicense

func MojingLicense() IMojingLicense {
	if localMojingLicense == nil {
		panic("implement not found for interface IMojingLicense, forgot register?")
	}
	return localMojingLicense
}

func RegisterMojingLicense(i IMojingLicense) {
	localMojingLicense = i
}
