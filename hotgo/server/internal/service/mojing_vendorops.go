package service

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

type IMojingVendorOps interface {
	Authorize(ctx context.Context, authorization string) error
	FactoryBootstrap(ctx context.Context, authorization string) (g.Map, error)
	ListFirmwareReleases(ctx context.Context, authorization string, req g.Map) (g.Map, error)
	PublishFirmwareRelease(ctx context.Context, authorization string, req g.Map) (g.Map, error)
	DeviceOTAStatus(ctx context.Context, authorization, deviceID string) (g.Map, error)
	StartDeviceOTA(ctx context.Context, authorization, deviceID, releaseID string, req g.Map) (g.Map, error)
}

var localMojingVendorOps IMojingVendorOps

func MojingVendorOps() IMojingVendorOps {
	if localMojingVendorOps == nil {
		panic("implement not found for interface IMojingVendorOps, forgot register?")
	}
	return localMojingVendorOps
}

func RegisterMojingVendorOps(i IMojingVendorOps) {
	localMojingVendorOps = i
}
