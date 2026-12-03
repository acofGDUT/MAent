package service

import (
	"context"

	"hotgo/internal/model/input/mojingin"
)

type IMojingRealtime interface {
	Token(ctx context.Context, in *mojingin.RealtimeTokenInp) (res *mojingin.RealtimeTokenModel, err error)
}

var localMojingRealtime IMojingRealtime

func MojingRealtime() IMojingRealtime {
	if localMojingRealtime == nil {
		panic("implement not found for interface IMojingRealtime, forgot register?")
	}
	return localMojingRealtime
}

func RegisterMojingRealtime(i IMojingRealtime) {
	localMojingRealtime = i
}
