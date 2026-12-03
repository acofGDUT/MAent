package skindiary

import (
	"context"

	"hotgo/api/api/mojing/skindiary/v1"
)

type ISkinDiaryV1 interface {
	ByRequest(ctx context.Context, req *v1.ByRequestReq) (res *v1.ByRequestRes, err error)
	Latest(ctx context.Context, req *v1.LatestReq) (res *v1.LatestRes, err error)
	Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error)
	History(ctx context.Context, req *v1.HistoryReq) (res *v1.HistoryRes, err error)
}
