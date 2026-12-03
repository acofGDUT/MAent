package externaldisplay

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type DeepResearchClient interface {
	ListReports(ctx context.Context, req DeepResearchListReportsRequest) (*DeepResearchReportList, error)
	GetReport(ctx context.Context, req DeepResearchReportRequest) (*DeepResearchReport, error)
	MarkReportRead(ctx context.Context, req DeepResearchReportRequest) (*DeepResearchMarkReadResult, error)
	GetSelectedContent(ctx context.Context, req DeepResearchSelectedContentRequest) (*DeepResearchSelectedContent, error)
}

type DeepResearchListReportsRequest struct {
	UserID string
	Limit  int
	Offset int
}

type DeepResearchReportRequest struct {
	UserID   string
	ReportID string
}

type DeepResearchSelectedContentRequest struct {
	UserID    string
	TaskID    string
	SessionID string
	MessageID string
}

type DeepResearchReportList struct {
	Reports []*DeepResearchReportSummary
	Total   int
}

type DeepResearchReportSummary struct {
	ReportID     string
	Summary      string
	ReadStatus   int
	CreateTime   string
	OverallScore int
	SignalNames  []string
	SkinImageURL string
}

type DeepResearchReport struct {
	ReportID        string
	UserID          string
	SessionID       string
	MessageID       string
	ContentID       string
	Summary         string
	Content         string
	ReadStatus      int
	CreateTime      string
	FirstReportTime string
	DayNumber       int
	Overview        map[string]interface{}
	Decode          map[string]interface{}
	Secret          map[string]interface{}
	Track           map[string]interface{}
}

type DeepResearchMarkReadResult struct {
	ReportID   string
	ReadStatus int
}

type DeepResearchSelectedContent struct {
	ReportID    string
	UserID      string
	SessionID   string
	Status      string
	ContentID   string
	ContentJSON map[string]interface{}
}

type deepResearchHTTPClient struct {
	baseURL string
	client  *http.Client
}

func NewDeepResearchHTTPClient(baseURL string, client *http.Client) DeepResearchClient {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &deepResearchHTTPClient{
		baseURL: normalizedBaseURL(baseURL),
		client:  client,
	}
}

func (c *deepResearchHTTPClient) ListReports(ctx context.Context, req DeepResearchListReportsRequest) (*DeepResearchReportList, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("DEEP_RESEARCH_BASE_URL_REQUIRED")
	}
	endpoint := c.baseURL + "/api/deep-report/reports"
	values := url.Values{}
	if userID := strings.TrimSpace(req.UserID); userID != "" {
		values.Set("user_id", userID)
	}
	if req.Limit > 0 {
		values.Set("limit", fmt.Sprintf("%d", req.Limit))
	}
	if req.Offset > 0 {
		values.Set("offset", fmt.Sprintf("%d", req.Offset))
	}
	if encoded := values.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}
	raw, err := c.getJSON(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	payload := nestedPayload(raw, "data")
	items := firstArray(payload, "reports", "list", "items")
	reports := make([]*DeepResearchReportSummary, 0, len(items))
	for _, item := range items {
		record, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		reports = append(reports, &DeepResearchReportSummary{
			ReportID:     firstString(record, "reportId", "report_id", "task_id"),
			Summary:      firstString(record, "summary", "result_summary"),
			ReadStatus:   firstInt(record, "readStatus", "read_status"),
			CreateTime:   firstString(record, "createTime", "created_at", "updated_at"),
			OverallScore: firstInt(record, "overallScore", "overall_score"),
			SignalNames:  firstStringSlice(record, "signalNames", "signal_names"),
			SkinImageURL: firstString(record, "skinImageUrl", "skin_image_url", "cover_url"),
		})
	}
	total := firstInt(payload, "total", "count")
	if total == 0 {
		total = len(reports)
	}
	return &DeepResearchReportList{Reports: reports, Total: total}, nil
}

func (c *deepResearchHTTPClient) GetReport(ctx context.Context, req DeepResearchReportRequest) (*DeepResearchReport, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("DEEP_RESEARCH_BASE_URL_REQUIRED")
	}
	reportID := strings.TrimSpace(req.ReportID)
	if reportID == "" {
		return nil, errInvalidRequest("DEEP_REPORT_ID_REQUIRED")
	}
	endpoint := c.baseURL + "/api/deep-report/reports/" + url.PathEscape(reportID)
	values := url.Values{}
	if userID := strings.TrimSpace(req.UserID); userID != "" {
		values.Set("user_id", userID)
	}
	if encoded := values.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}
	raw, err := c.getJSON(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	payload := nestedPayload(raw, "data", "report")
	report := &DeepResearchReport{
		ReportID:        firstString(payload, "reportId", "report_id", "task_id"),
		UserID:          firstString(payload, "userId", "user_id"),
		SessionID:       firstString(payload, "sessionId", "session_id"),
		MessageID:       firstString(payload, "messageId", "message_id"),
		ContentID:       firstString(payload, "contentId", "content_id"),
		Summary:         firstString(payload, "summary", "result_summary"),
		Content:         firstString(payload, "content", "report_markdown", "markdown_report"),
		ReadStatus:      firstInt(payload, "readStatus", "read_status"),
		CreateTime:      firstString(payload, "createTime", "created_at", "updated_at"),
		FirstReportTime: firstString(payload, "firstReportTime", "first_report_time"),
		DayNumber:       firstInt(payload, "dayNumber", "day_number"),
		Overview:        firstMap(payload, "pageData.overview", "overview", "overview_json"),
		Decode:          firstMap(payload, "pageData.decode", "decode", "decode_json"),
		Secret:          firstMap(payload, "pageData.secret", "secret", "secret_json"),
		Track:           firstMap(payload, "pageData.track", "track", "track_json"),
	}
	if report.ReportID == "" {
		report.ReportID = reportID
	}
	return report, nil
}

func (c *deepResearchHTTPClient) MarkReportRead(ctx context.Context, req DeepResearchReportRequest) (*DeepResearchMarkReadResult, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("DEEP_RESEARCH_BASE_URL_REQUIRED")
	}
	reportID := strings.TrimSpace(req.ReportID)
	if reportID == "" {
		return nil, errInvalidRequest("DEEP_REPORT_ID_REQUIRED")
	}
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(req.UserID))
	endpoint := c.baseURL + "/api/deep-report/reports/" + url.PathEscape(reportID) + "/read?" + values.Encode()
	raw, err := c.doJSON(ctx, http.MethodPost, endpoint)
	if err != nil {
		return nil, err
	}
	payload := nestedPayload(raw, "data")
	return &DeepResearchMarkReadResult{
		ReportID:   firstString(payload, "reportId", "report_id"),
		ReadStatus: firstInt(payload, "readStatus", "read_status"),
	}, nil
}

func (c *deepResearchHTTPClient) GetSelectedContent(ctx context.Context, req DeepResearchSelectedContentRequest) (*DeepResearchSelectedContent, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("DEEP_RESEARCH_BASE_URL_REQUIRED")
	}
	taskID := strings.TrimSpace(req.TaskID)
	if taskID == "" {
		return nil, errInvalidRequest("DEEP_REPORT_TASK_ID_REQUIRED")
	}
	values := url.Values{}
	values.Set("task_id", taskID)
	values.Set("user_id", strings.TrimSpace(req.UserID))
	values.Set("session_id", strings.TrimSpace(req.SessionID))
	values.Set("message_id", strings.TrimSpace(req.MessageID))
	raw, err := c.getJSON(ctx, c.baseURL+"/api/deep-report/selected-content?"+values.Encode())
	if err != nil {
		return nil, err
	}
	payload := nestedPayload(raw, "data")
	contentJSON := firstMap(payload, "content_json", "contentJson")
	return &DeepResearchSelectedContent{
		ReportID:    firstString(payload, "report_id", "reportId"),
		UserID:      firstString(payload, "user_id", "userId"),
		SessionID:   firstString(payload, "session_id", "sessionId"),
		Status:      firstString(payload, "status"),
		ContentID:   firstString(payload, "content_id", "contentId"),
		ContentJSON: contentJSON,
	}, nil
}

func (c *deepResearchHTTPClient) getJSON(ctx context.Context, endpoint string) (map[string]interface{}, error) {
	return c.doJSON(ctx, http.MethodGet, endpoint)
}

func (c *deepResearchHTTPClient) doJSON(ctx context.Context, method string, endpoint string) (map[string]interface{}, error) {
	timeout := time.Duration(0)
	if c.client != nil {
		timeout = c.client.Timeout
	}
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	// Mini-program clients abort at 8s. Keep the upstream read on our own
	// deadline so a cancelled caller context does not truncate a 200 body
	// into DEEP_RESEARCH_BAD_JSON: unexpected EOF.
	reqCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(reqCtx, method, endpoint, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, mapDeepResearchClientError(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errExternalServiceFailed("DEEP_RESEARCH_BAD_JSON", err)
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, errExternalNotFound("DEEP_REPORT_NOT_FOUND")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, mapDeepResearchHTTPError(resp.StatusCode, body)
	}
	var raw map[string]interface{}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil {
		return nil, errExternalServiceFailed("DEEP_RESEARCH_BAD_JSON", err)
	}
	return raw, nil
}

func mapDeepResearchClientError(err error) error {
	if isDeepResearchTransportUnavailable(err) {
		return errDeepReportUnavailable()
	}
	return errExternalServiceFailed("DEEP_RESEARCH_REQUEST_FAILED", err)
}

func mapDeepResearchHTTPError(statusCode int, body []byte) error {
	if statusCode == http.StatusBadGateway || statusCode == http.StatusServiceUnavailable {
		return errDeepReportUnavailable()
	}
	if isDeepResearchUnavailableBody(body) {
		return errDeepReportUnavailable()
	}
	return errExternalServiceFailed("DEEP_RESEARCH_BAD_STATUS", fmt.Errorf("status %d", statusCode))
}

func isDeepResearchUnavailableBody(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(body, &payload); err == nil {
		code := strings.TrimSpace(fmt.Sprint(payload["code"]))
		if strings.EqualFold(code, "CONNECTION_ERROR") {
			return true
		}
	}
	text := string(body)
	return strings.Contains(text, "CONNECTION_ERROR") ||
		strings.Contains(text, "postgres_store_unavailable") ||
		strings.Contains(text, "页面投影未就绪")
}

func isDeepResearchTransportUnavailable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	msg := strings.ToLower(err.Error())
	needles := []string{
		"connection refused",
		"connection reset",
		"no such host",
		"network is unreachable",
		"i/o timeout",
		"timeout awaiting response",
	}
	for _, needle := range needles {
		if strings.Contains(msg, needle) {
			return true
		}
	}
	return false
}
