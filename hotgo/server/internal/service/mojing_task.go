package service

import (
	"context"

	"hotgo/internal/model/input/mojingin"
)

type IMojingTask interface {
	Action(ctx context.Context, authorization, taskID, action, idempotencyKey string) (newTaskID, status string, err error)
	List(ctx context.Context, in *mojingin.TaskListInp) (res *mojingin.TaskListModel, err error)
	Detail(ctx context.Context, in *mojingin.TaskDetailInp) (res *mojingin.TaskModel, err error)
	Result(ctx context.Context, in *mojingin.TaskResultInp) (res *mojingin.TaskResultModel, err error)
}

var localMojingTask IMojingTask

func MojingTask() IMojingTask {
	if localMojingTask == nil {
		panic("implement not found for interface IMojingTask, forgot register?")
	}
	return localMojingTask
}

func RegisterMojingTask(i IMojingTask) {
	localMojingTask = i
}
