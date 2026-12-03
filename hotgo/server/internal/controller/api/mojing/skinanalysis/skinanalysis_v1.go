package skinanalysis

import (
	"context"

	v1 "hotgo/api/api/mojing/skinanalysis/v1"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) ByRequest(ctx context.Context, req *v1.ByRequestReq) (res *v1.ByRequestRes, err error) {
	card, err := service.MojingExternalDisplay().SkinAnalysisByRequest(ctx, &mojingin.SkinAnalysisByRequestInp{
		Authorization: authorization(ctx),
		TaskID:        req.TaskID,
		SessionID:     req.SessionID,
		MessageID:     req.MessageID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ByRequestRes{SkinAnalysisCardModel: card}, nil
}

func (c *ControllerV1) Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error) {
	card, err := service.MojingExternalDisplay().SkinAnalysisDetail(ctx, &mojingin.SkinAnalysisDetailInp{
		Authorization: authorization(ctx),
		AnalysisID:    req.AnalysisID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DetailRes{SkinAnalysisCardModel: card}, nil
}

func (c *ControllerV1) ByTask(ctx context.Context, req *v1.ByTaskReq) (res *v1.ByTaskRes, err error) {
	card, err := service.MojingExternalDisplay().SkinAnalysisByTask(ctx, &mojingin.SkinAnalysisByTaskInp{
		Authorization: authorization(ctx),
		TaskID:        req.TaskID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ByTaskRes{SkinAnalysisCardModel: card}, nil
}

func authorization(ctx context.Context) string {
	if r := g.RequestFromCtx(ctx); r != nil {
		return r.Header.Get("Authorization")
	}
	return ""
}
