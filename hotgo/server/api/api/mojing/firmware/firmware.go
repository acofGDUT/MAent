package firmware

import (
	"context"

	v1 "hotgo/api/api/mojing/firmware/v1"
)

type IFirmwareV1 interface {
	Latest(ctx context.Context, req *v1.LatestReq) (*v1.MapRes, error)
	StartOTA(ctx context.Context, req *v1.StartOTAReq) (*v1.MapRes, error)
}
