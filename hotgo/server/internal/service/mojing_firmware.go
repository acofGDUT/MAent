package service

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

type IMojingFirmware interface {
	PublishRelease(ctx context.Context, req g.Map) (g.Map, error)
	PublishArtifact(ctx context.Context, req g.Map) (g.Map, error)
	SetLatest(ctx context.Context, releaseID string, req g.Map) (g.Map, error)
	LatestForDevice(ctx context.Context, deviceID string) (g.Map, error)
	StartOTA(ctx context.Context, deviceID string, req g.Map) (g.Map, error)
	StartOTARelease(ctx context.Context, deviceID, releaseID string, req g.Map) (g.Map, error)
	FirmwareDownloadURL(ctx context.Context, releaseID string) (string, error)
}

var localMojingFirmware IMojingFirmware

func MojingFirmware() IMojingFirmware {
	if localMojingFirmware == nil {
		panic("implement not found for interface IMojingFirmware, forgot register?")
	}
	return localMojingFirmware
}

func RegisterMojingFirmware(i IMojingFirmware) {
	localMojingFirmware = i
}
