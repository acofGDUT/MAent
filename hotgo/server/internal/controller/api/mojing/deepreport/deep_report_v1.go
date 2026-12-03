package deepreport

import (
	"context"

	v1 "hotgo/api/api/mojing/deepreport/v1"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error) {
	list, err := service.MojingDeepReport().List(ctx, &mojingin.DeepReportListInp{
		Authorization: authorization(ctx),
		Limit:         req.Limit,
		Offset:        req.Offset,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListRes{DeepReportListModel: list}, nil
}

func (c *ControllerV1) Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error) {
	report, err := service.MojingDeepReport().Detail(ctx, &mojingin.DeepReportDetailInp{
		Authorization: authorization(ctx),
		ReportID:      req.ReportID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DetailRes{DeepReportDetailModel: report}, nil
}

func (c *ControllerV1) MarkRead(ctx context.Context, req *v1.MarkReadReq) (res *v1.MarkReadRes, err error) {
	result, err := service.MojingDeepReport().MarkRead(ctx, &mojingin.DeepReportMarkReadInp{
		Authorization: authorization(ctx),
		ReportID:      req.ReportID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.MarkReadRes{DeepReportMarkReadModel: result}, nil
}

func (c *ControllerV1) GrowthChart(ctx context.Context, req *v1.GrowthChartReq) (res *v1.GrowthChartRes, err error) {
	result, err := service.MojingDeepReport().GrowthChart(ctx, &mojingin.DeepReportGrowthChartInp{
		Authorization: authorization(ctx),
		ReportID:      req.ReportID,
		Limit:         req.Limit,
	})
	if err != nil {
		return nil, err
	}
	return &v1.GrowthChartRes{DeepReportGrowthChartModel: result}, nil
}

func (c *ControllerV1) Regenerate(ctx context.Context, req *v1.RegenerateReq) (res *v1.RegenerateRes, err error) {
	result, err := service.MojingDeepReport().Regenerate(ctx, &mojingin.DeepReportRegenerateInp{
		Authorization: authorization(ctx),
		ReportID:      req.ReportID,
		FocusTags:     req.FocusTags,
	})
	if err != nil {
		return nil, err
	}
	return &v1.RegenerateRes{DeepReportRegenerateModel: result}, nil
}

func authorization(ctx context.Context) string {
	if r := g.RequestFromCtx(ctx); r != nil {
		return r.Header.Get("Authorization")
	}
	return ""
}
