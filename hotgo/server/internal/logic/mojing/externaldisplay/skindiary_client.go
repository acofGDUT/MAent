package externaldisplay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type SkinDiaryClient interface {
	GetByRequest(ctx context.Context, req SkinDiaryServiceContentsRequest) (*SkinDiaryServiceContent, error)
	List(ctx context.Context, req SkinDiaryServiceContentsListRequest) (*SkinDiaryServiceContentList, error)
	GetByID(ctx context.Context, req SkinDiaryServiceContentDetailRequest) (*SkinDiaryServiceContent, error)
	GetActiveCarePlan(ctx context.Context, userID string, businessDate string) (*SkinDiaryCarePlanResponse, error)
	GetCarePlanByDiary(ctx context.Context, userID string, diaryID string) (*SkinDiaryCarePlanResponse, error)
}

type SkinDiaryCarePlanResponse struct {
	Plan       map[string]interface{}
	LinkStatus string
	Generation map[string]interface{}
}

type SkinDiaryServiceContentsRequest struct {
	UserID    string
	TaskID    string
	SessionID string
	MessageID string
}

type SkinDiaryServiceContentsListRequest struct {
	UserID string
	Limit  int
	Offset int
}

type SkinDiaryServiceContentDetailRequest struct {
	UserID    string
	ContentID string
}

type SkinDiaryServiceContent struct {
	ID          string
	Summary     string
	ContentJSON map[string]interface{}
}

type SkinDiaryServiceContentList struct {
	Contents []*SkinDiaryServiceContent
	Total    int
}

type skinDiaryHTTPClient struct {
	baseURL string
	client  *http.Client
}

func NewSkinDiaryHTTPClient(baseURL string, client *http.Client) SkinDiaryClient {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &skinDiaryHTTPClient{
		baseURL: normalizedBaseURL(baseURL),
		client:  client,
	}
}

func (c *skinDiaryHTTPClient) GetActiveCarePlan(ctx context.Context, userID string, businessDate string) (*SkinDiaryCarePlanResponse, error) {
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(userID))
	values.Set("date", strings.TrimSpace(businessDate))
	raw, err := c.getJSON(ctx, c.baseURL+"/v2/care-plans/active?"+values.Encode(), "SKIN_DIARY_PLAN_NOT_FOUND")
	if err != nil {
		return nil, err
	}
	return carePlanResponseFromRaw(raw), nil
}

func (c *skinDiaryHTTPClient) GetCarePlanByDiary(ctx context.Context, userID string, diaryID string) (*SkinDiaryCarePlanResponse, error) {
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(userID))
	endpoint := c.baseURL + "/v2/care-plans/by-diary/" + url.PathEscape(strings.TrimSpace(diaryID)) + "?" + values.Encode()
	raw, err := c.getJSON(ctx, endpoint, "SKIN_DIARY_PLAN_NOT_FOUND")
	if err != nil {
		return nil, err
	}
	return carePlanResponseFromRaw(raw), nil
}

func (c *skinDiaryHTTPClient) GetByRequest(ctx context.Context, req SkinDiaryServiceContentsRequest) (*SkinDiaryServiceContent, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_DIARY_BASE_URL_REQUIRED")
	}
	values := url.Values{}
	values.Set("task_id", strings.TrimSpace(req.TaskID))
	values.Set("user_id", strings.TrimSpace(req.UserID))
	values.Set("session_id", strings.TrimSpace(req.SessionID))
	values.Set("message_id", strings.TrimSpace(req.MessageID))
	endpoint := c.baseURL + "/render-views/by-request?" + values.Encode()
	raw, err := c.getJSON(ctx, endpoint, "SKIN_DIARY_NOT_FOUND")
	if isExternalNotFound(err) {
		// The first SkinDiary cluster contract exposed service contents only.
		// Keep HotGo compatible while newer clusters migrate to render views.
		fallbackEndpoint := c.baseURL + "/service-contents/by-request?" + values.Encode()
		raw, err = c.getJSON(ctx, fallbackEndpoint, "SKIN_DIARY_NOT_FOUND")
	}
	if err != nil {
		return nil, err
	}
	for _, content := range skinDiaryContentsFromRaw(raw) {
		return content, nil
	}
	return nil, errExternalNotFound("SKIN_DIARY_CONTENT_NOT_FOUND")
}

func (c *skinDiaryHTTPClient) List(ctx context.Context, req SkinDiaryServiceContentsListRequest) (*SkinDiaryServiceContentList, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_DIARY_BASE_URL_REQUIRED")
	}
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(req.UserID))
	values.Set("limit", fmt.Sprintf("%d", boundedLimit(req.Limit)))
	values.Set("offset", fmt.Sprintf("%d", boundedOffset(req.Offset)))
	endpoint := c.baseURL + "/render-views?" + values.Encode()
	raw, err := c.getJSON(ctx, endpoint, "SKIN_DIARY_NOT_FOUND")
	if isExternalNotFound(err) {
		fallbackEndpoint := c.baseURL + "/service-contents?" + values.Encode()
		raw, err = c.getJSON(ctx, fallbackEndpoint, "SKIN_DIARY_NOT_FOUND")
	}
	if err != nil {
		return nil, err
	}
	contents := skinDiaryContentsFromRaw(raw)
	total := firstInt(raw, "total", "count")
	if total == 0 {
		total = len(contents)
	}
	return &SkinDiaryServiceContentList{Contents: contents, Total: total}, nil
}

func (c *skinDiaryHTTPClient) GetByID(ctx context.Context, req SkinDiaryServiceContentDetailRequest) (*SkinDiaryServiceContent, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_DIARY_BASE_URL_REQUIRED")
	}
	contentID := strings.TrimSpace(req.ContentID)
	if contentID == "" {
		return nil, errInvalidRequest("SKIN_DIARY_CONTENT_ID_REQUIRED")
	}
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(req.UserID))
	endpoint := c.baseURL + "/render-views/" + url.PathEscape(contentID) + "?" + values.Encode()
	raw, err := c.getJSON(ctx, endpoint, "SKIN_DIARY_CONTENT_NOT_FOUND")
	if isExternalNotFound(err) {
		fallbackEndpoint := c.baseURL + "/service-contents/" + url.PathEscape(contentID) + "?" + values.Encode()
		raw, err = c.getJSON(ctx, fallbackEndpoint, "SKIN_DIARY_CONTENT_NOT_FOUND")
	}
	if err != nil {
		return nil, err
	}
	if record := firstMap(raw, "render_view", "service_content"); len(record) > 0 {
		if content := skinDiaryContentFromRecord(record); content != nil {
			return content, nil
		}
	}
	if content := skinDiaryContentFromRecord(raw); content != nil {
		return content, nil
	}
	return nil, errExternalNotFound("SKIN_DIARY_CONTENT_NOT_FOUND")
}

func (c *skinDiaryHTTPClient) getJSON(ctx context.Context, endpoint string, notFoundCode string) (map[string]interface{}, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, errExternalServiceFailed("SKIN_DIARY_REQUEST_FAILED", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, errExternalNotFound(notFoundCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errExternalServiceFailed("SKIN_DIARY_BAD_STATUS", fmt.Errorf("status %d", resp.StatusCode))
	}
	var raw map[string]interface{}
	decoder := json.NewDecoder(resp.Body)
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil {
		return nil, errExternalServiceFailed("SKIN_DIARY_BAD_JSON", err)
	}
	return raw, nil
}

func carePlanResponseFromRaw(raw map[string]interface{}) *SkinDiaryCarePlanResponse {
	data := firstMap(raw, "data")
	return &SkinDiaryCarePlanResponse{
		Plan:       firstMap(data, "plan"),
		LinkStatus: firstString(data, "link_status", "linkStatus"),
		Generation: firstMap(data, "generation"),
	}
}

func skinDiaryContentsFromRaw(raw map[string]interface{}) []*SkinDiaryServiceContent {
	items := firstArray(raw, "render_views", "service_contents", "contents")
	contents := make([]*SkinDiaryServiceContent, 0, len(items))
	for _, item := range items {
		record, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if content := skinDiaryContentFromRecord(record); content != nil {
			contents = append(contents, content)
		}
	}
	return contents
}

func skinDiaryContentFromRecord(record map[string]interface{}) *SkinDiaryServiceContent {
	if len(record) == 0 {
		return nil
	}
	if firstString(record, "state") != "" && firstString(record, "service_content_id", "serviceContentId") != "" {
		payload := cloneMap(record)
		return &SkinDiaryServiceContent{
			ID:          firstString(record, "id", "render_view_id", "renderViewId"),
			Summary:     firstString(record, "summary"),
			ContentJSON: payload,
		}
	}
	identity := firstMap(record, "identity")
	contentFields := firstMap(record, "content")
	data := firstMap(record, "data")
	timestamps := firstMap(record, "timestamps")

	contentType := firstNonEmpty(firstString(record, "content_type", "contentType"), firstString(contentFields, "content_type", "contentType"))
	if contentType != "" && contentType != "skin_diary" {
		return nil
	}

	contentJSON := firstMap(record, "content_json", "formatted_content_json")
	if len(contentJSON) == 0 {
		contentJSON = firstMap(data, "content_json", "formatted_content_json")
	}
	payload := cloneMap(firstMap(contentJSON, "display", "display_result"))
	if len(payload) == 0 {
		payload = cloneMap(contentJSON)
	}
	result := firstMap(contentJSON, "result")
	payload["service_content_id"] = firstNonEmpty(firstString(record, "id", "content_id"), firstString(identity, "id", "content_id"))
	copyFirstNonEmpty(payload, "summary", firstString(contentFields, "summary"), firstString(record, "summary"))
	copyFirstNonEmpty(payload, "content_summary", firstString(contentFields, "summary"), firstString(record, "summary"))
	copyFirstNonEmpty(payload, "created_at", firstString(timestamps, "created_at"), firstString(record, "created_at"))
	copyFirstNonEmpty(payload, "updated_at", firstString(timestamps, "updated_at"), firstString(record, "updated_at"))
	copyFirstNonEmpty(payload, "analyzedAt", firstString(result, "analyzedAt", "analyzed_at"), firstString(timestamps, "updated_at"), firstString(timestamps, "created_at"))
	copyFirstNonEmpty(payload, "content_date", firstString(contentFields, "content_date"), firstString(record, "content_date"))

	return &SkinDiaryServiceContent{
		ID:          firstNonEmpty(firstString(record, "id", "content_id"), firstString(identity, "id", "content_id")),
		Summary:     firstNonEmpty(firstString(contentFields, "summary"), firstString(record, "summary"), firstString(payload, "summary", "content_summary")),
		ContentJSON: payload,
	}
}

func cloneMap(raw map[string]interface{}) map[string]interface{} {
	if len(raw) == 0 {
		return map[string]interface{}{}
	}
	out := make(map[string]interface{}, len(raw))
	for key, value := range raw {
		out[key] = value
	}
	return out
}

func copyFirstNonEmpty(raw map[string]interface{}, key string, values ...string) {
	if raw == nil {
		return
	}
	if firstString(raw, key) != "" {
		return
	}
	if value := firstNonEmpty(values...); value != "" {
		raw[key] = value
	}
}
