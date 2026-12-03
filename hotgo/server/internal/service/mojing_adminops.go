package service

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

type IMojingAdminOps interface {
	Overview(ctx context.Context, req g.Map) (g.Map, error)
	DeviceTroubleshooting(ctx context.Context, deviceID string, req g.Map) (g.Map, error)
	AuditLogs(ctx context.Context, req g.Map) (g.Map, error)
	RetryActivation(ctx context.Context, deviceID string, req g.Map) (g.Map, error)
	PublishFirmwareRelease(ctx context.Context, req g.Map) (g.Map, error)
	SetFirmwareLatest(ctx context.Context, releaseID string, req g.Map) (g.Map, error)
	RetryLicense(ctx context.Context, deviceID, provider string, req g.Map) (g.Map, error)
	RetryOTA(ctx context.Context, deviceID string, req g.Map) (g.Map, error)
	ReplayCommand(ctx context.Context, deviceID, commandID string, req g.Map) (g.Map, error)
	UnbindDevice(ctx context.Context, deviceID string, req g.Map) (g.Map, error)
	DisableDevice(ctx context.Context, deviceID string, req g.Map) (g.Map, error)
	RetireDevice(ctx context.Context, deviceID string, req g.Map) (g.Map, error)
}

var localMojingAdminOps IMojingAdminOps

func MojingAdminOps() IMojingAdminOps {
	if localMojingAdminOps == nil {
		panic("implement not found for interface IMojingAdminOps, forgot register?")
	}
	return localMojingAdminOps
}

func RegisterMojingAdminOps(i IMojingAdminOps) {
	localMojingAdminOps = i
}
