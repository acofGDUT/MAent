package skinphoto

import (
	"context"

	v1 "hotgo/api/api/mojing/skinphoto/v1"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) Process(ctx context.Context, req *v1.ProcessReq) (res *v1.ProcessRes, err error) {
	result, err := service.MojingExternalDisplay().ProcessSkinPhoto(ctx, &mojingin.SkinPhotoProcessInp{
		Authorization: authorization(ctx),
		ImageURL:      req.ImageURL,
		Region:        req.Region,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ProcessRes{SkinPhotoProcessModel: result}, nil
}

func authorization(ctx context.Context) string {
	if r := g.RequestFromCtx(ctx); r != nil {
		return r.Header.Get("Authorization")
	}
	return ""
}
