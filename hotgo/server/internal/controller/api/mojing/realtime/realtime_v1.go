package realtime

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	v1 "hotgo/api/api/mojing/realtime/v1"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"
)

func (c *ControllerV1) Token(ctx context.Context, req *v1.TokenReq) (*v1.TokenRes, error) {
	httpReq := ghttp.RequestFromCtx(ctx)
	res, err := service.MojingRealtime().Token(ctx, &mojingin.RealtimeTokenInp{
		Authorization: httpReq.Header.Get("Authorization"),
		Channels:      req.Channels,
		TraceID:       httpReq.Header.Get("X-Trace-Id"),
	})
	if err != nil {
		return nil, err
	}
	return &v1.TokenRes{RealtimeTokenModel: res}, nil
}
