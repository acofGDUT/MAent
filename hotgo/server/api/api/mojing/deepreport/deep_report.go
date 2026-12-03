package deepreport

import (
	"context"

	"hotgo/api/api/mojing/deepreport/v1"
)

type IDeepReportV1 interface {
	List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error)
	Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error)
}
