package service

import (
	"context"

	"hotgo/internal/model/input/mojingin"
)

type IMojingBehavior interface {
	Batch(ctx context.Context, in *mojingin.AppBehaviorBatchInp) (res *mojingin.AppBehaviorBatchModel, err error)
}

var localMojingBehavior IMojingBehavior

func MojingBehavior() IMojingBehavior {
	if localMojingBehavior == nil {
		panic("implement not found for interface IMojingBehavior, forgot register?")
	}
	return localMojingBehavior
}

func RegisterMojingBehavior(i IMojingBehavior) {
	localMojingBehavior = i
}
