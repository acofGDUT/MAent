package media

import (
	"context"

	v1 "hotgo/api/api/mojing/media/v1"
)

type IMediaV1 interface {
	CreateMediaAsset(ctx context.Context, req *v1.CreateMediaAssetReq) (*v1.MapRes, error)
	GetMediaAsset(ctx context.Context, req *v1.GetMediaAssetReq) (*v1.MapRes, error)
}
