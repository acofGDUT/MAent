package task

import (
	"context"

	v1 "hotgo/api/api/mojing/task/v1"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error) {
	out, err := service.MojingTask().List(ctx, &mojingin.TaskListInp{
		Authorization: authorization(ctx),
		Limit:         req.Limit,
		Offset:        req.Offset,
		TaskType:      req.TaskType,
		Status:        req.Status,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListRes{TaskListModel: out}, nil
}

func (c *ControllerV1) Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error) {
	task, err := service.MojingTask().Detail(ctx, &mojingin.TaskDetailInp{
		Authorization: authorization(ctx),
		TaskID:        req.TaskID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DetailRes{Task: task}, nil
}

func (c *ControllerV1) Result(ctx context.Context, req *v1.ResultReq) (res *v1.ResultRes, err error) {
	result, err := service.MojingTask().Result(ctx, &mojingin.TaskResultInp{
		Authorization: authorization(ctx),
		TaskID:        req.TaskID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ResultRes{Result: result}, nil
}

func authorization(ctx context.Context) string {
	if r := g.RequestFromCtx(ctx); r != nil {
		return r.Header.Get("Authorization")
	}
	return ""
}

func (c *ControllerV1) Action(ctx context.Context, req *v1.ActionReq) (*v1.ActionRes, error) {
	id, status, err := service.MojingTask().Action(ctx, authorization(ctx), req.TaskID, req.Action, req.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	return &v1.ActionRes{TaskID: id, Status: status}, nil
}
