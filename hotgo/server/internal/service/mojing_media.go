package service

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type IMojingMedia interface {
	CreateMediaAsset(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	UploadMediaAsset(ctx context.Context, file *ghttp.UploadFile, req g.Map, meta MojingRequestContext) (g.Map, error)
	CompleteMediaAsset(ctx context.Context, assetID string, meta MojingRequestContext) (g.Map, error)
	GetMediaAsset(ctx context.Context, assetID string, meta MojingRequestContext) (g.Map, error)
	PublicMediaAsset(ctx context.Context, assetID string) (g.Map, error)
	MediaDownloadURL(ctx context.Context, assetID string) (string, error)
	RefreshDownloadURL(ctx context.Context, rawURL string) (string, error)
	StableMediaURLByObjectKey(ctx context.Context, userID, objectKey string) (string, error)
	CreateMediaAssetInternal(ctx context.Context, in MojingMediaAssetInput) (g.Map, error)
	MediaAsset(ctx context.Context, assetID string) (g.Map, error)
	PrepareCaptureUpload(ctx context.Context, commandRecordID, commandID, deviceID, userID, quality string) (g.Map, error)
	CompleteCapture(ctx context.Context, commandRecordID string) (g.Map, error)
	CaptureDownloadURL(ctx context.Context, commandID string) (string, error)
}

var localMojingMedia IMojingMedia

func MojingMedia() IMojingMedia {
	if localMojingMedia == nil {
		panic("implement not found for interface IMojingMedia, forgot register?")
	}
	return localMojingMedia
}

func RegisterMojingMedia(i IMojingMedia) {
	localMojingMedia = i
}
