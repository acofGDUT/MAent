package shared

import (
	"context"

	"hotgo/internal/consts"
	mojingshared "hotgo/internal/logic/mojing/shared"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func RequestMeta(ctx context.Context) service.MojingRequestContext {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return service.MojingRequestContext{
			TraceID: mojingshared.ResolveTraceID("", ctx),
		}
	}
	return service.MojingRequestContext{
		Authorization: r.Header.Get("Authorization"),
		TraceID:       mojingshared.ResolveTraceID(r.Header.Get("X-Trace-Id"), ctx),
		RemoteIP:      r.GetClientIp(),
		UserAgent:     r.UserAgent(),
	}
}

func WriteSSE(ctx context.Context, events []g.Map) {
	r := g.RequestFromCtx(ctx)
	r.Response.Header().Set("Content-Type", consts.HTTPContentTypeStream)
	r.Response.Header().Set("Cache-Control", "no-cache")
	r.Response.Write(mojingshared.SSEBytes(events))
}
