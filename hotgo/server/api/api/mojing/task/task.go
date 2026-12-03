package task

import (
	"context"

	"hotgo/api/api/mojing/task/v1"
)

type ITaskV1 interface {
	Action(ctx context.Context, req *v1.ActionReq) (res *v1.ActionRes, err error)
	List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error)
	Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error)
	Result(ctx context.Context, req *v1.ResultReq) (res *v1.ResultRes, err error)
}
