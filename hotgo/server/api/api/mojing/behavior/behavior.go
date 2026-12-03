package behavior

import (
	"context"

	v1 "hotgo/api/api/mojing/behavior/v1"
)

type IBehaviorV1 interface {
	Batch(ctx context.Context, req *v1.BatchReq) (res *v1.BatchRes, err error)
}
