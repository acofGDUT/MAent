package license

import (
	"context"

	v1 "hotgo/api/api/mojing/license/v1"
	mojingctx "hotgo/internal/controller/api/mojing/shared"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) Status(ctx context.Context, req *v1.StatusReq) (*v1.MapRes, error) {
	if _, err := service.MojingDevice().DeviceSnapshot(ctx, req.DeviceID, mojingctx.RequestMeta(ctx)); err != nil {
		return nil, err
	}
	provider := shared.FirstText(req.Provider, "volc_rtc")
	return mapRes(service.MojingLicense().LicenseStatus(ctx, req.DeviceID, provider))
}

func mapRes(result g.Map, err error) (*v1.MapRes, error) {
	if err != nil {
		return nil, err
	}
	return &v1.MapRes{Result: result}, nil
}
