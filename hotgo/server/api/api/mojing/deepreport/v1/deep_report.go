package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/mojingin"
)

type ListReq struct {
	g.Meta `path:"/mojing/deep-reports" method:"get" tags:"Mojing深度报告" summary:"读取当前用户深度报告列表"`
	Limit  int `json:"limit" in:"query" dc:"返回条数，默认20，最大100"`
	Offset int `json:"offset" in:"query" dc:"偏移量"`
}

type ListRes struct {
	*mojingin.DeepReportListModel
}

type DetailReq struct {
	g.Meta   `path:"/mojing/deep-reports/{report_id}" method:"get" tags:"Mojing深度报告" summary:"读取当前用户深度报告详情"`
	ReportID string `json:"report_id" in:"path" v:"required" dc:"报告ID"`
}

type DetailRes struct {
	*mojingin.DeepReportDetailModel
}

type MarkReadReq struct {
	g.Meta   `path:"/mojing/deep-reports/{report_id}/read" method:"post" tags:"Mojing深度报告" summary:"标记当前用户深度报告已读"`
	ReportID string `json:"report_id" in:"path" v:"required" dc:"报告ID"`
}

type MarkReadRes struct {
	*mojingin.DeepReportMarkReadModel
}

type GrowthChartReq struct {
	g.Meta   `path:"/mojing/deep-reports/{report_id}/growth-chart" method:"get" tags:"Mojing深度报告" summary:"读取当前用户深度报告成长追踪数据"`
	ReportID string `json:"report_id" in:"path" v:"required" dc:"报告ID"`
	Limit    int    `json:"limit" in:"query" dc:"返回条数，默认50，最大100"`
}

type GrowthChartRes struct {
	*mojingin.DeepReportGrowthChartModel
}

type RegenerateReq struct {
	g.Meta    `path:"/mojing/deep-reports/{report_id}/regenerate" method:"post" tags:"Mojing深度报告" summary:"通过统一Agent重新生成深度报告"`
	ReportID  string   `json:"report_id" in:"path" v:"required" dc:"报告ID"`
	FocusTags []string `json:"focusTags" dc:"用户关注重点标签"`
}

type RegenerateRes struct {
	*mojingin.DeepReportRegenerateModel
}
