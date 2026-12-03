package realtime

import (
	"context"

	v1 "hotgo/api/api/mojing/realtime/v1"
)

type IRealtimeV1 interface {
	Token(ctx context.Context, req *v1.TokenReq) (res *v1.TokenRes, err error)
}
