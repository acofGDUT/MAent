package service

import (
	"context"

	"hotgo/internal/model/input/mojingin"
)

type IMojingDeepReport interface {
	List(ctx context.Context, in *mojingin.DeepReportListInp) (res *mojingin.DeepReportListModel, err error)
	Detail(ctx context.Context, in *mojingin.DeepReportDetailInp) (res *mojingin.DeepReportDetailModel, err error)
	MarkRead(ctx context.Context, in *mojingin.DeepReportMarkReadInp) (res *mojingin.DeepReportMarkReadModel, err error)
	GrowthChart(ctx context.Context, in *mojingin.DeepReportGrowthChartInp) (res *mojingin.DeepReportGrowthChartModel, err error)
	Regenerate(ctx context.Context, in *mojingin.DeepReportRegenerateInp) (res *mojingin.DeepReportRegenerateModel, err error)
}

var localMojingDeepReport IMojingDeepReport

func MojingDeepReport() IMojingDeepReport {
	if localMojingDeepReport == nil {
		panic("implement not found for interface IMojingDeepReport, forgot register?")
	}
	return localMojingDeepReport
}

func RegisterMojingDeepReport(i IMojingDeepReport) {
	localMojingDeepReport = i
}
