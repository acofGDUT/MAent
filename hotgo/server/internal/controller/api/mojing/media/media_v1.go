package media

import (
	"context"

	v1 "hotgo/api/api/mojing/media/v1"
	mojingctx "hotgo/internal/controller/api/mojing/shared"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) CreateMediaAsset(ctx context.Context, req *v1.CreateMediaAssetReq) (*v1.MapRes, error) {
	return mapRes(service.MojingMedia().CreateMediaAsset(ctx, g.Map{"device_id": req.DeviceID, "source_type": req.SourceType, "media_type": req.MediaType, "object_key": req.ObjectKey, "mime_type": req.MimeType, "byte_size": req.ByteSize, "quality": req.Quality}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) UploadMediaAsset(ctx context.Context, _ *v1.UploadMediaAssetReq) (*v1.MapRes, error) {
	r := g.RequestFromCtx(ctx)
	return mapRes(service.MojingMedia().UploadMediaAsset(ctx, r.GetUploadFile("file"), g.Map{"source_type": "app_chat_upload"}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) GetMediaAsset(ctx context.Context, req *v1.GetMediaAssetReq) (*v1.MapRes, error) {
	return mapRes(service.MojingMedia().GetMediaAsset(ctx, req.AssetID, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) CompleteMediaAsset(ctx context.Context, req *v1.CompleteMediaAssetReq) (*v1.MapRes, error) {
	return mapRes(service.MojingMedia().CompleteMediaAsset(ctx, req.AssetID, mojingctx.RequestMeta(ctx)))
}

func mapRes(result g.Map, err error) (*v1.MapRes, error) {
	if err != nil {
		return nil, err
	}
	return &v1.MapRes{Result: result}, nil
}
