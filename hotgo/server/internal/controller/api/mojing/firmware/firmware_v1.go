package firmware

import (
	"context"

	v1 "hotgo/api/api/mojing/firmware/v1"
	mojingctx "hotgo/internal/controller/api/mojing/shared"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) Latest(ctx context.Context, req *v1.LatestReq) (*v1.MapRes, error) {
	if _, err := service.MojingDevice().DeviceSnapshot(ctx, req.DeviceID, mojingctx.RequestMeta(ctx)); err != nil {
		return nil, err
	}
	return mapRes(service.MojingFirmware().LatestForDevice(ctx, req.DeviceID))
}

func (c *ControllerV1) StartOTA(ctx context.Context, req *v1.StartOTAReq) (*v1.MapRes, error) {
	if _, err := service.MojingDevice().DeviceSnapshot(ctx, req.DeviceID, mojingctx.RequestMeta(ctx)); err != nil {
		return nil, err
	}
	meta := mojingctx.RequestMeta(ctx)
	return mapRes(service.MojingFirmware().StartOTA(ctx, req.DeviceID, g.Map{
		"source":   "app",
		"trace_id": meta.TraceID,
	}))
}

func mapRes(result g.Map, err error) (*v1.MapRes, error) {
	if err != nil {
		return nil, err
	}
	return &v1.MapRes{Result: result}, nil
}
