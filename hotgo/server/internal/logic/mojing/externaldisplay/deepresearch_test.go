package externaldisplay

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeepReportDetailBuildsPageDTOFromDeepResearchReport(t *testing.T) {
	var requestedPath string
	var requestedUserID string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		requestedUserID = r.URL.Query().Get("user_id")
		if r.URL.Path != "/api/deep-report/reports/report-1" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"report_id":       "report-1",
			"session_id":      "session-1",
			"message_id":      "message-1",
			"content_id":      "service_content:report-1:deep_report_result",
			"summary":         "今日肌肤状态稳定",
			"report_markdown": "# 深度报告\n\n内容",
			"read_status":     0,
			"created_at":      "2026-07-07T10:00:00Z",
			"overview_json": map[string]interface{}{
				"introText": "肌肤全貌说明",
				"radarDimensions": []interface{}{
					map[string]interface{}{"name": "水润度", "status": "稳定"},
				},
			},
			"decode_json": map[string]interface{}{
				"bannerText": "深层破译说明",
				"signals":    []interface{}{"屏障稳定"},
			},
			"secret_json": map[string]interface{}{
				"introText":      "魔法秘典说明",
				"secretLocation": "T区",
			},
			"track_json": map[string]interface{}{
				"talentTags": []interface{}{"稳定"},
				"signalItems": []interface{}{
					map[string]interface{}{"name": "泛红", "trend": "down"},
				},
			},
			"progress":          100,
			"progressPercent":   100,
			"first_report_time": "2026-07-01T10:00:00Z",
			"day_number":        7,
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		DeepResearch: NewDeepResearchHTTPClient(upstream.URL, upstream.Client()),
	})
	report, err := service.DeepReportDetail(context.Background(), DeepReportDetailRequest{
		UserID:   "user-1",
		ReportID: "report-1",
	})
	if err != nil {
		t.Fatalf("DeepReportDetail() error = %v", err)
	}

	if requestedPath != "/api/deep-report/reports/report-1" {
		t.Fatalf("requested path = %q", requestedPath)
	}
	if requestedUserID != "user-1" {
		t.Fatalf("requested user_id = %q", requestedUserID)
	}
	if report.ReportID != "report-1" {
		t.Fatalf("ReportID = %q", report.ReportID)
	}
	if report.Summary != "今日肌肤状态稳定" {
		t.Fatalf("Summary = %q", report.Summary)
	}
	if report.Content != "# 深度报告\n\n内容" {
		t.Fatalf("Content = %q", report.Content)
	}
	if !report.HasOverview {
		t.Fatal("HasOverview = false")
	}
	if report.MarkdownBody != "# 深度报告\n\n内容" {
		t.Fatalf("MarkdownBody = %q", report.MarkdownBody)
	}
	if len(report.References) != 0 {
		t.Fatalf("References = %#v", report.References)
	}
	if report.PageData["overview"].(map[string]interface{})["introText"] != "肌肤全貌说明" {
		t.Fatalf("overview introText = %#v", report.PageData["overview"])
	}

	body, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("Marshal(report) error = %v", err)
	}
	for _, forbidden := range []string{"progressPercent", "progress_percent", `"progress"`} {
		if containsJSONKey(body, forbidden) {
			t.Fatalf("response contains forbidden progress field %s: %s", forbidden, body)
		}
	}
}

func TestGetReportCompletesWhenCallerContextAlreadyCancelled(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"report_id":       "report-1",
			"report_markdown": "# 深度报告",
			"overview_json": map[string]interface{}{
				"introText": "肌肤全貌说明",
			},
			"decode_json": map[string]interface{}{
				"signals": []interface{}{
					map[string]interface{}{"name": "泛红"},
				},
			},
		})
	}))
	defer upstream.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := NewDeepResearchHTTPClient(upstream.URL, upstream.Client())
	report, err := client.GetReport(ctx, DeepResearchReportRequest{
		UserID:   "user-1",
		ReportID: "report-1",
	})
	if err != nil {
		t.Fatalf("GetReport() error = %v", err)
	}
	if report.ReportID != "report-1" {
		t.Fatalf("ReportID = %q", report.ReportID)
	}
	if report.Content != "# 深度报告" {
		t.Fatalf("Content = %q", report.Content)
	}
}

func TestDeepReportDetailRecoversJSONStringsAndBuildsFallbackOverview(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"report_id":       "report-string-sections",
			"report_markdown": "# 深度报告\n\n完整内容",
			"overview_json":   "{}",
			"decode_json": `{
				"signals": [
					{"name": "泛红"},
					{"name": "痘痘"},
					{"name": "屏障"}
				]
			}`,
			"secret_json": `{"morningSteps":[{"name":"温和清洁"}]}`,
			"track_json":  `{"task_id":"task-1"}`,
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		DeepResearch: NewDeepResearchHTTPClient(upstream.URL, upstream.Client()),
	})
	report, err := service.DeepReportDetail(context.Background(), DeepReportDetailRequest{
		UserID:   "user-1",
		ReportID: "report-string-sections",
	})
	if err != nil {
		t.Fatalf("DeepReportDetail() error = %v", err)
	}

	decode := report.PageData["decode"].(map[string]interface{})
	if got := len(decode["signals"].([]interface{})); got != 3 {
		t.Fatalf("decode signals count = %d", got)
	}
	overview := report.PageData["overview"].(map[string]interface{})
	signal := overview["signal"].(map[string]interface{})
	if got := signal["count"]; got != 3 {
		t.Fatalf("overview signal count = %#v", got)
	}
	if overview["hasDeepOverview"] != true {
		t.Fatalf("overview hasDeepOverview = %#v", overview["hasDeepOverview"])
	}
}

func TestDeepReportDetailEnrichesIncompleteReportFromSkinProcessor(t *testing.T) {
	var requestedSkinTask string
	var requestedSkinUser string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/deep-report/reports/report-incomplete":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"report_id":       "report-incomplete",
				"report_markdown": "# 深度报告\n\n完整内容",
				"overview_json":   map[string]interface{}{},
				"decode_json": map[string]interface{}{
					"signals": []interface{}{
						map[string]interface{}{
							"name":            "黑头（轻度）",
							"westernMedicine": "保留深度报告的详细解读",
						},
						map[string]interface{}{"name": "摩擦暗沉（轻度）"},
					},
				},
				"track_json": map[string]interface{}{
					"image_analysis_task_id": "skin-task-1",
				},
			})
		case "/skin-analysis/service-contents/by-task/skin-task-1":
			requestedSkinTask = r.URL.Path
			requestedSkinUser = r.URL.Query().Get("user_id")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"service_contents": []interface{}{
					map[string]interface{}{
						"id":           "skin-content-1",
						"content_type": "skin_analysis_result",
						"formatted_content_json": []interface{}{
							map[string]interface{}{
								"overview_json": map[string]interface{}{
									"radarDimensions": []interface{}{
										map[string]interface{}{"name": "匀净度", "level": "超棒"},
										map[string]interface{}{"name": "水油平衡", "level": 80},
										map[string]interface{}{"name": "纹理细腻", "level": "1级"},
										map[string]interface{}{"name": "紧致抗老", "level": "70-89分"},
										map[string]interface{}{"name": "健康度", "level": "低风险"},
									},
								},
								"decode_json": map[string]interface{}{
									"signals": []interface{}{
										map[string]interface{}{
											"name":         "黑头",
											"signalCode":   "blackhead",
											"type":         "structural",
											"locationText": "鼻子",
										},
										map[string]interface{}{
											"name":         "摩擦暗沉",
											"type":         "pigment",
											"locationText": "下巴",
										},
									},
								},
							},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		DeepResearch:  NewDeepResearchHTTPClient(upstream.URL, upstream.Client()),
		SkinProcessor: NewSkinProcessorHTTPClient(upstream.URL, upstream.Client()),
	})
	report, err := service.DeepReportDetail(context.Background(), DeepReportDetailRequest{
		UserID:   "user-1",
		ReportID: "report-incomplete",
	})
	if err != nil {
		t.Fatalf("DeepReportDetail() error = %v", err)
	}
	if requestedSkinTask != "/skin-analysis/service-contents/by-task/skin-task-1" || requestedSkinUser != "user-1" {
		t.Fatalf("skin processor request = %q user=%q", requestedSkinTask, requestedSkinUser)
	}

	overview := report.PageData["overview"].(map[string]interface{})
	dimensions := overview["radarDimensions"].([]interface{})
	if len(dimensions) != 5 {
		t.Fatalf("radar dimensions = %#v", dimensions)
	}
	firstDimension := dimensions[0].(map[string]interface{})
	if firstDimension["score"] != 90 || firstDimension["status"] != "超棒" || firstDimension["statusType"] != "excellent" {
		t.Fatalf("normalized first dimension = %#v", firstDimension)
	}
	secondDimension := dimensions[1].(map[string]interface{})
	if secondDimension["score"] != 80 {
		t.Fatalf("normalized numeric dimension = %#v", secondDimension)
	}

	decode := report.PageData["decode"].(map[string]interface{})
	signals := decode["signals"].([]interface{})
	blackhead := signals[0].(map[string]interface{})
	if blackhead["type"] != "structural" || blackhead["locationText"] != "鼻子" {
		t.Fatalf("enriched blackhead = %#v", blackhead)
	}
	if blackhead["westernMedicine"] != "保留深度报告的详细解读" {
		t.Fatalf("deep report detail was overwritten: %#v", blackhead)
	}
	darkening := signals[1].(map[string]interface{})
	if darkening["type"] != "pigment" || darkening["locationText"] != "下巴" {
		t.Fatalf("enriched darkening = %#v", darkening)
	}
}

func TestDeepReportDetailExtractsMarkdownFootnotesForOverviewPage(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"report_id":       "report-refs",
			"report_markdown": "# 完整报告\n\n屏障护理建议[^1]。\n\n[^1]: AAD acne guidance | https://example.com/aad",
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		DeepResearch: NewDeepResearchHTTPClient(upstream.URL, upstream.Client()),
	})
	report, err := service.DeepReportDetail(context.Background(), DeepReportDetailRequest{
		UserID:   "user-1",
		ReportID: "report-refs",
	})
	if err != nil {
		t.Fatalf("DeepReportDetail() error = %v", err)
	}

	if !report.HasOverview {
		t.Fatal("HasOverview = false")
	}
	if report.MarkdownBody != "# 完整报告\n\n屏障护理建议[[1]](#ref-1)。" {
		t.Fatalf("MarkdownBody = %q", report.MarkdownBody)
	}
	if len(report.References) != 1 {
		t.Fatalf("References = %#v", report.References)
	}
	if report.References[0].Index != 1 || report.References[0].Title != "AAD acne guidance" || report.References[0].URL != "https://example.com/aad" {
		t.Fatalf("Reference = %#v", report.References[0])
	}
}

func TestDeepResearchClientMarksRenderViewRead(t *testing.T) {
	var method string
	var requestedPath string
	var requestedUserID string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		requestedPath = r.URL.Path
		requestedUserID = r.URL.Query().Get("user_id")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"report_id":   "report-1",
			"read_status": 1,
		})
	}))
	defer upstream.Close()

	client := NewDeepResearchHTTPClient(upstream.URL, upstream.Client())
	result, err := client.MarkReportRead(context.Background(), DeepResearchReportRequest{
		UserID:   "user-1",
		ReportID: "report-1",
	})
	if err != nil {
		t.Fatalf("MarkReportRead() error = %v", err)
	}
	if method != http.MethodPost || requestedPath != "/api/deep-report/reports/report-1/read" {
		t.Fatalf("request = %s %s", method, requestedPath)
	}
	if requestedUserID != "user-1" || result.ReportID != "report-1" || result.ReadStatus != 1 {
		t.Fatalf("result/query = %#v user=%q", result, requestedUserID)
	}
}

func TestDeepReportListBuildsHistoryDTOFromSingleListCall(t *testing.T) {
	var calls int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls += 1
		if r.URL.Path != "/api/deep-report/reports" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("user_id") != "user-1" {
			t.Fatalf("user_id = %q", r.URL.Query().Get("user_id"))
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"total": 2,
			"reports": []interface{}{
				map[string]interface{}{
					"report_id":      "report-1",
					"summary":        "状态稳定",
					"read_status":    0,
					"created_at":     "2026-07-07T10:00:00Z",
					"overall_score":  88,
					"signal_names":   []interface{}{"泛红", "屏障"},
					"skin_image_url": "https://cdn.example/skin.jpg",
				},
				map[string]interface{}{
					"report_id":   "report-2",
					"summary":     "水润度提升",
					"read_status": 1,
					"created_at":  "2026-07-06T10:00:00Z",
				},
			},
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		DeepResearch: NewDeepResearchHTTPClient(upstream.URL, upstream.Client()),
	})
	list, err := service.DeepReportList(context.Background(), DeepReportListRequest{
		UserID: "user-1",
		Limit:  2,
	})
	if err != nil {
		t.Fatalf("DeepReportList() error = %v", err)
	}
	if calls != 1 {
		t.Fatalf("list endpoint calls = %d, want 1", calls)
	}
	if list.Total != 2 || len(list.Reports) != 2 {
		t.Fatalf("list total/len = %d/%d", list.Total, len(list.Reports))
	}
	first := list.Reports[0]
	if first.ReportID != "report-1" || first.OverallScore != 88 || first.SkinImageURL != "https://cdn.example/skin.jpg" {
		t.Fatalf("first report = %#v", first)
	}
	if len(first.SignalNames) != 2 || first.SignalNames[0] != "泛红" {
		t.Fatalf("signal names = %#v", first.SignalNames)
	}
}

func TestDeepResearchUnavailableStatusMapsFriendlyMessage(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"code":    "CONNECTION_ERROR",
			"message": "DeepResearch PostgreSQL 不可用，页面投影未就绪",
		})
	}))
	defer upstream.Close()

	client := NewDeepResearchHTTPClient(upstream.URL, upstream.Client())
	_, err := client.ListReports(context.Background(), DeepResearchListReportsRequest{UserID: "user-1"})
	if err == nil {
		t.Fatal("ListReports() error = nil, want unavailable")
	}
	if got := err.Error(); got != "深度报告系统维护中，请稍后重试" {
		t.Fatalf("ListReports() error = %q", got)
	}
}

func TestDeepResearchBadGatewayMapsFriendlyMessage(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer upstream.Close()

	client := NewDeepResearchHTTPClient(upstream.URL, upstream.Client())
	_, err := client.GetReport(context.Background(), DeepResearchReportRequest{UserID: "user-1", ReportID: "report-1"})
	if err == nil {
		t.Fatal("GetReport() error = nil, want unavailable")
	}
	if got := err.Error(); got != "深度报告系统维护中，请稍后重试" {
		t.Fatalf("GetReport() error = %q", got)
	}
}

func TestDeepResearchConnectionRefusedMapsFriendlyMessage(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	baseURL := upstream.URL
	upstream.Close()

	client := NewDeepResearchHTTPClient(baseURL, upstream.Client())
	_, err := client.ListReports(context.Background(), DeepResearchListReportsRequest{UserID: "user-1"})
	if err == nil {
		t.Fatal("ListReports() error = nil, want unavailable")
	}
	if got := err.Error(); got != "深度报告系统维护中，请稍后重试" {
		t.Fatalf("ListReports() error = %q", got)
	}
}

func TestMapDeepResearchHTTPErrorKeepsOtherStatuses(t *testing.T) {
	err := mapDeepResearchHTTPError(http.StatusInternalServerError, []byte(`{"code":"OTHER"}`))
	if err == nil {
		t.Fatal("error = nil")
	}
	if got := err.Error(); got == "深度报告系统维护中，请稍后重试" {
		t.Fatalf("unexpected unavailable mapping for 500: %q", got)
	}
}

func containsJSONKey(body []byte, key string) bool {
	return json.Valid(body) && (stringContains(string(body), key))
}

func stringContains(value, needle string) bool {
	for i := 0; i+len(needle) <= len(value); i++ {
		if value[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
