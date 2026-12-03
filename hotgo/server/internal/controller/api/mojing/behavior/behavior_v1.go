package behavior

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	v1 "hotgo/api/api/mojing/behavior/v1"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"
)

func (c *ControllerV1) Batch(ctx context.Context, req *v1.BatchReq) (*v1.BatchRes, error) {
	httpReq := ghttp.RequestFromCtx(ctx)
	result, err := service.MojingBehavior().Batch(ctx, &mojingin.AppBehaviorBatchInp{
		Authorization: httpReq.Header.Get("Authorization"),
		TraceID:       httpReq.Header.Get("X-Trace-Id"),
		Events:        req.Events,
	})
	if err != nil {
		return nil, err
	}
	return &v1.BatchRes{AppBehaviorBatchModel: result}, nil
}
