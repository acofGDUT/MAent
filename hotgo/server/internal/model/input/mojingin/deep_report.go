package mojingin

type DeepReportDetailInp struct {
	Authorization string
	ReportID      string
}

type DeepReportMarkReadInp struct {
	Authorization string
	ReportID      string
}

type DeepReportGrowthChartInp struct {
	Authorization string
	ReportID      string
	Limit         int
}

type DeepReportRegenerateInp struct {
	Authorization string
	ReportID      string
	FocusTags     []string
}

type DeepReportListInp struct {
	Authorization string
	Limit         int
	Offset        int
}

type DeepReportListModel struct {
	Reports []*DeepReportSimpleModel `json:"reports"`
	Limit   int                      `json:"limit"`
	Offset  int                      `json:"offset"`
	Total   int                      `json:"total"`
}

type DeepReportSimpleModel struct {
	ReportID     string   `json:"reportId"`
	Summary      string   `json:"summary,omitempty"`
	ReadStatus   int      `json:"readStatus,omitempty"`
	CreateTime   string   `json:"createTime,omitempty"`
	OverallScore int      `json:"overallScore,omitempty"`
	SignalNames  []string `json:"signalNames,omitempty"`
	SkinImageURL string   `json:"skinImageUrl,omitempty"`
}

type DeepReportDetailModel struct {
	ReportID     string                      `json:"reportId"`
	Summary      string                      `json:"summary,omitempty"`
	Content      string                      `json:"content,omitempty"`
	ReadStatus   int                         `json:"readStatus,omitempty"`
	CreateTime   string                      `json:"createTime,omitempty"`
	HasOverview  bool                        `json:"hasOverview"`
	MarkdownBody string                      `json:"markdownBody,omitempty"`
	References   []*DeepReportReferenceModel `json:"references"`
	PageData     map[string]interface{}      `json:"pageData,omitempty"`
}

type DeepReportReferenceModel struct {
	Index int    `json:"index"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type DeepReportMarkReadModel struct {
	ReportID   string `json:"reportId"`
	ReadStatus int    `json:"readStatus"`
}

type DeepReportGrowthPointModel struct {
	ReportID        string                   `json:"reportId"`
	CreateTime      string                   `json:"createTime"`
	RadarDimensions []map[string]interface{} `json:"radarDimensions"`
}

type DeepReportGrowthChartModel struct {
	Points              []*DeepReportGrowthPointModel `json:"points"`
	DayNumber           int                           `json:"dayNumber"`
	IsFirstReport       bool                          `json:"isFirstReport"`
	FirstDeepReportTime string                        `json:"firstDeepReportTime"`
}

type DeepReportRegenerateModel struct {
	ReportID string `json:"reportId"`
	Status   string `json:"status"`
}
