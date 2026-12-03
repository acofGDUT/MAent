package externaldisplay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	mojingauth "hotgo/internal/logic/mojing/auth"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

type sMojingDeepReport struct{}

func init() {
	service.RegisterMojingDeepReport(NewMojingDeepReport())
}

func NewMojingDeepReport() service.IMojingDeepReport {
	return &sMojingDeepReport{}
}

func (s *sMojingDeepReport) List(ctx context.Context, in *mojingin.DeepReportListInp) (*mojingin.DeepReportListModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	result, err := NewService(Dependencies{DeepResearch: deepResearchClientFromConfig(ctx)}).DeepReportList(
		ctx,
		DeepReportListRequest{
			UserID: auth.UserID,
			Limit:  in.Limit,
			Offset: in.Offset,
		},
	)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return result, nil
	}
	for _, report := range result.Reports {
		if report == nil {
			continue
		}
		report.SkinImageURL = restoreStableMediaURL(ctx, auth.UserID, report.SkinImageURL)
	}
	return result, nil
}

func (s *sMojingDeepReport) Detail(ctx context.Context, in *mojingin.DeepReportDetailInp) (*mojingin.DeepReportDetailModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	result, err := NewService(depsFromConfig(ctx)).DeepReportDetail(
		ctx,
		DeepReportDetailRequest{UserID: auth.UserID, ReportID: in.ReportID},
	)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return result, nil
	}
	result.PageData = restoreStableReportMediaURLs(ctx, auth.UserID, result.PageData)
	return result, nil
}

func restoreStableMediaURL(ctx context.Context, userID, rawURL string) string {
	objectKey := signedTOSObjectKey(rawURL)
	if objectKey == "" {
		return rawURL
	}
	stableURL, err := service.MojingMedia().StableMediaURLByObjectKey(ctx, userID, objectKey)
	if err != nil || strings.TrimSpace(stableURL) == "" {
		return rawURL
	}
	return stableURL
}

func restoreStableReportMediaURLs(ctx context.Context, userID string, pageData map[string]interface{}) map[string]interface{} {
	resolvedURLs := make(map[string]string)
	for key, value := range pageData {
		pageData[key] = restoreStableReportMediaValue(ctx, userID, value, resolvedURLs)
	}
	return pageData
}

func restoreStableReportMediaValue(ctx context.Context, userID string, value interface{}, resolvedURLs map[string]string) interface{} {
	switch typed := value.(type) {
	case string:
		if restored, exists := resolvedURLs[typed]; exists {
			return restored
		}
		restored := restoreStableMediaURL(ctx, userID, typed)
		resolvedURLs[typed] = restored
		return restored
	case map[string]interface{}:
		for key, item := range typed {
			typed[key] = restoreStableReportMediaValue(ctx, userID, item, resolvedURLs)
		}
		return typed
	case []interface{}:
		for index, item := range typed {
			typed[index] = restoreStableReportMediaValue(ctx, userID, item, resolvedURLs)
		}
		return typed
	case []string:
		for index, item := range typed {
			typed[index] = restoreStableReportMediaValue(ctx, userID, item, resolvedURLs).(string)
		}
		return typed
	default:
		return value
	}
}

func signedTOSObjectKey(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	query := parsed.Query()
	if query.Get("X-Tos-Algorithm") == "" || query.Get("X-Tos-Signature") == "" {
		return ""
	}
	return strings.TrimLeft(parsed.Path, "/")
}

func (s *sMojingDeepReport) MarkRead(ctx context.Context, in *mojingin.DeepReportMarkReadInp) (*mojingin.DeepReportMarkReadModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	result, err := deepResearchClientFromConfig(ctx).MarkReportRead(ctx, DeepResearchReportRequest{
		UserID:   auth.UserID,
		ReportID: in.ReportID,
	})
	if err != nil {
		return nil, err
	}
	return &mojingin.DeepReportMarkReadModel{
		ReportID:   result.ReportID,
		ReadStatus: result.ReadStatus,
	}, nil
}

func (s *sMojingDeepReport) GrowthChart(ctx context.Context, in *mojingin.DeepReportGrowthChartInp) (*mojingin.DeepReportGrowthChartModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	report, err := deepResearchClientFromConfig(ctx).GetReport(ctx, DeepResearchReportRequest{
		UserID:   auth.UserID,
		ReportID: in.ReportID,
	})
	if err != nil {
		return nil, err
	}
	dayNumber := report.DayNumber
	if dayNumber <= 0 {
		dayNumber = 1
	}
	return &mojingin.DeepReportGrowthChartModel{
		Points: []*mojingin.DeepReportGrowthPointModel{{
			ReportID:        report.ReportID,
			CreateTime:      report.CreateTime,
			RadarDimensions: radarDimensionsFromOverview(report.Overview),
		}},
		DayNumber:           dayNumber,
		IsFirstReport:       dayNumber <= 1,
		FirstDeepReportTime: firstNonEmpty(report.FirstReportTime, report.CreateTime),
	}, nil
}

func (s *sMojingDeepReport) Regenerate(ctx context.Context, in *mojingin.DeepReportRegenerateInp) (*mojingin.DeepReportRegenerateModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	report, err := deepResearchClientFromConfig(ctx).GetReport(ctx, DeepResearchReportRequest{
		UserID:   auth.UserID,
		ReportID: in.ReportID,
	})
	if err != nil {
		return nil, err
	}
	if err := submitDeepReportRegenerateToAgent(ctx, auth.UserID, report, in.FocusTags); err != nil {
		return nil, err
	}
	return &mojingin.DeepReportRegenerateModel{ReportID: report.ReportID, Status: "queued"}, nil
}

func deepResearchClientFromConfig(ctx context.Context) DeepResearchClient {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return NewDeepResearchHTTPClient("", nil)
	}
	endpoint := config.ExternalServices.DeepResearch
	return NewDeepResearchHTTPClient(endpoint.BaseURL, &http.Client{Timeout: endpointTimeout(endpoint)})
}

func radarDimensionsFromOverview(overview map[string]interface{}) []map[string]interface{} {
	dimensions := firstArray(overview, "radarDimensions", "radar_dimensions")
	out := make([]map[string]interface{}, 0, len(dimensions))
	for _, item := range dimensions {
		if record, ok := item.(map[string]interface{}); ok {
			out = append(out, record)
		}
	}
	return out
}

func submitDeepReportRegenerateToAgent(ctx context.Context, userID string, report *DeepResearchReport, focusTags []string) error {
	if report == nil || strings.TrimSpace(report.ReportID) == "" {
		return errInvalidRequest("DEEP_REPORT_ID_REQUIRED")
	}
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return err
	}
	baseURL := normalizedBaseURL(config.Agent.BaseURL)
	if baseURL == "" {
		return errExternalServiceUnavailable("MOJING_AGENT_BASE_URL_REQUIRED")
	}
	message := "请根据当前深度报告重新生成一版。"
	if len(focusTags) > 0 {
		message = fmt.Sprintf("%s关注重点：%s", message, strings.Join(focusTags, "、"))
	}
	payload := map[string]interface{}{
		"message_type":      "user_message",
		"source":            "app",
		"tenant_key":        userID,
		"session_id":        firstNonEmpty(report.SessionID, report.ReportID),
		"origin_session_id": firstNonEmpty(report.SessionID, report.ReportID),
		"message":           message,
		"report_id":         report.ReportID,
		"delivery":          map[string]interface{}{"mode": "sse", "format": "mojing"},
		"metadata": map[string]interface{}{
			"action":     "deep_report_regenerate",
			"focusTags":  focusTags,
			"content_id": report.ContentID,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	timeout := endpointTimeout(config.Agent)
	if timeout < time.Second {
		timeout = 10 * time.Minute
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/agent/ingress", bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		return errExternalServiceFailed("MOJING_AGENT_REQUEST_FAILED", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		preview, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return errExternalServiceFailed("MOJING_AGENT_BAD_STATUS", fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(preview))))
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func endpointTimeout(endpoint mojingconfig.ServiceEndpointConfig) time.Duration {
	if endpoint.TimeoutSeconds <= 0 {
		return 10 * time.Second
	}
	return time.Duration(endpoint.TimeoutSeconds) * time.Second
}

func normalizedBaseURL(value string) string {
	return strings.TrimRight(strings.TrimSpace(value), "/")
}
