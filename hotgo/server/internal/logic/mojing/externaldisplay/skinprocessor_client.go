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

type SkinProcessorClient interface {
	GetByRequest(ctx context.Context, req SkinProcessorServiceContentsRequest) (*SkinProcessorServiceContent, error)
	GetByID(ctx context.Context, req SkinProcessorServiceContentDetailRequest) (*SkinProcessorServiceContent, error)
	GetByTask(ctx context.Context, req SkinProcessorServiceContentByTaskRequest) (*SkinProcessorServiceContent, error)
}

type SkinProcessorServiceContentsRequest struct {
	UserID    string
	TaskID    string
	SessionID string
	MessageID string
}

type SkinProcessorServiceContentDetailRequest struct {
	UserID    string
	ContentID string
}

type SkinProcessorServiceContentByTaskRequest struct {
	UserID string
	TaskID string
}

type SkinProcessorServiceContent struct {
	ID          string
	Summary     string
	ContentJSON map[string]interface{}
}

type skinProcessorHTTPClient struct {
	baseURL string
	client  *http.Client
}

func NewSkinProcessorHTTPClient(baseURL string, client *http.Client) SkinProcessorClient {
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &skinProcessorHTTPClient{
		baseURL: normalizedBaseURL(baseURL),
		client:  client,
	}
}

func (c *skinProcessorHTTPClient) GetByRequest(ctx context.Context, req SkinProcessorServiceContentsRequest) (*SkinProcessorServiceContent, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_PROCESSOR_BASE_URL_REQUIRED")
	}
	values := url.Values{}
	values.Set("task_id", strings.TrimSpace(req.TaskID))
	values.Set("user_id", strings.TrimSpace(req.UserID))
	values.Set("session_id", strings.TrimSpace(req.SessionID))
	values.Set("message_id", strings.TrimSpace(req.MessageID))
	raw, err := c.getJSON(ctx, c.baseURL+"/skin-analysis/service-contents?"+values.Encode(), "SKIN_ANALYSIS_NOT_FOUND")
	if err != nil {
		return nil, err
	}
	for _, content := range skinProcessorContentsFromRaw(raw) {
		return content, nil
	}
	return nil, errExternalNotFound("SKIN_ANALYSIS_CONTENT_NOT_FOUND")
}

func (c *skinProcessorHTTPClient) GetByID(ctx context.Context, req SkinProcessorServiceContentDetailRequest) (*SkinProcessorServiceContent, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_PROCESSOR_BASE_URL_REQUIRED")
	}
	contentID := strings.TrimSpace(req.ContentID)
	if contentID == "" {
		return nil, errInvalidRequest("SKIN_ANALYSIS_CONTENT_ID_REQUIRED")
	}
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(req.UserID))
	raw, err := c.getJSON(
		ctx,
		c.baseURL+"/skin-analysis/service-contents/"+url.PathEscape(contentID)+"?"+values.Encode(),
		"SKIN_ANALYSIS_NOT_FOUND",
	)
	if err != nil {
		return nil, err
	}
	if record := firstMap(raw, "service_content"); len(record) > 0 {
		if content := skinProcessorContentFromRecord(record); content != nil {
			return content, nil
		}
	}
	if content := skinProcessorContentFromRecord(raw); content != nil {
		return content, nil
	}
	return nil, errExternalNotFound("SKIN_ANALYSIS_CONTENT_NOT_FOUND")
}

func (c *skinProcessorHTTPClient) GetByTask(ctx context.Context, req SkinProcessorServiceContentByTaskRequest) (*SkinProcessorServiceContent, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_PROCESSOR_BASE_URL_REQUIRED")
	}
	taskID := strings.TrimSpace(req.TaskID)
	if taskID == "" {
		return nil, errInvalidRequest("SKIN_ANALYSIS_TASK_ID_REQUIRED")
	}
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(req.UserID))
	raw, err := c.getJSON(
		ctx,
		c.baseURL+"/skin-analysis/service-contents/by-task/"+url.PathEscape(taskID)+"?"+values.Encode(),
		"SKIN_ANALYSIS_NOT_FOUND",
	)
	if err != nil {
		return nil, err
	}
	for _, content := range skinProcessorContentsFromRaw(raw) {
		return content, nil
	}
	return nil, errExternalNotFound("SKIN_ANALYSIS_CONTENT_NOT_FOUND")
}

func (c *skinProcessorHTTPClient) getJSON(ctx context.Context, endpoint string, notFoundCode string) (map[string]interface{}, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, errExternalServiceFailed("SKIN_PROCESSOR_REQUEST_FAILED", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, errExternalNotFound(notFoundCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errExternalServiceFailed("SKIN_PROCESSOR_BAD_STATUS", fmt.Errorf("status %d", resp.StatusCode))
	}
	var raw map[string]interface{}
	decoder := json.NewDecoder(resp.Body)
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil {
		return nil, errExternalServiceFailed("SKIN_PROCESSOR_BAD_JSON", err)
	}
	return raw, nil
}

func skinProcessorContentsFromRaw(raw map[string]interface{}) []*SkinProcessorServiceContent {
	items := firstArray(raw, "service_contents", "contents")
	contents := make([]*SkinProcessorServiceContent, 0, len(items))
	for _, item := range items {
		record, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if content := skinProcessorContentFromRecord(record); content != nil {
			contents = append(contents, content)
		}
	}
	return contents
}

func skinProcessorContentFromRecord(record map[string]interface{}) *SkinProcessorServiceContent {
	if len(record) == 0 {
		return nil
	}
	contentType := firstString(record, "content_type", "contentType")
	if contentType != "" && contentType != "skin_analysis_result" {
		return nil
	}
	return &SkinProcessorServiceContent{
		ID:          firstString(record, "id", "content_id"),
		Summary:     firstString(record, "summary"),
		ContentJSON: firstMapOrFirstArrayMap(record, "formatted_content_json", "content_json"),
	}
}

func firstMapOrFirstArrayMap(raw map[string]interface{}, keys ...string) map[string]interface{} {
	for _, key := range keys {
		value := lookup(raw, key)
		switch v := value.(type) {
		case map[string]interface{}:
			return v
		case []interface{}:
			for _, item := range v {
				if record, ok := item.(map[string]interface{}); ok {
					return record
				}
			}
		case string:
			var decodedMap map[string]interface{}
			if json.Unmarshal([]byte(v), &decodedMap) == nil {
				return decodedMap
			}
			var decodedArray []interface{}
			if json.Unmarshal([]byte(v), &decodedArray) == nil {
				for _, item := range decodedArray {
					if record, ok := item.(map[string]interface{}); ok {
						return record
					}
				}
			}
		}
	}
	return map[string]interface{}{}
}
