package skinanalysis

import (
	"context"

	"hotgo/api/api/mojing/skinanalysis/v1"
)

type ISkinAnalysisV1 interface {
	ByRequest(ctx context.Context, req *v1.ByRequestReq) (res *v1.ByRequestRes, err error)
	Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error)
	ByTask(ctx context.Context, req *v1.ByTaskReq) (res *v1.ByTaskRes, err error)
}
