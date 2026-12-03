package skindiary

import (
	"context"

	v1 "hotgo/api/api/mojing/skindiary/v1"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) ByRequest(ctx context.Context, req *v1.ByRequestReq) (res *v1.ByRequestRes, err error) {
	diary, err := service.MojingExternalDisplay().SkinDiaryByRequest(ctx, &mojingin.SkinDiaryByRequestInp{
		Authorization: authorization(ctx),
		TaskID:        req.TaskID,
		SessionID:     req.SessionID,
		MessageID:     req.MessageID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ByRequestRes{SkinDiaryModel: diary}, nil
}

func (c *ControllerV1) Latest(ctx context.Context, req *v1.LatestReq) (res *v1.LatestRes, err error) {
	diary, err := service.MojingExternalDisplay().SkinDiaryLatest(ctx, &mojingin.SkinDiaryLatestInp{
		Authorization: authorization(ctx),
	})
	if err != nil {
		return nil, err
	}
	return &v1.LatestRes{SkinDiaryModel: diary}, nil
}

func (c *ControllerV1) Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error) {
	diary, err := service.MojingExternalDisplay().SkinDiaryDetail(ctx, &mojingin.SkinDiaryDetailInp{
		Authorization: authorization(ctx),
		DiaryID:       req.DiaryID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DetailRes{SkinDiaryModel: diary}, nil
}

func (c *ControllerV1) History(ctx context.Context, req *v1.HistoryReq) (res *v1.HistoryRes, err error) {
	history, err := service.MojingExternalDisplay().SkinDiaryHistory(ctx, &mojingin.SkinDiaryHistoryInp{
		Authorization: authorization(ctx),
		PageNo:        req.PageNo,
		PageSize:      req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	return &v1.HistoryRes{SkinDiaryHistoryModel: history}, nil
}

func authorization(ctx context.Context) string {
	if r := g.RequestFromCtx(ctx); r != nil {
		return r.Header.Get("Authorization")
	}
	return ""
}
