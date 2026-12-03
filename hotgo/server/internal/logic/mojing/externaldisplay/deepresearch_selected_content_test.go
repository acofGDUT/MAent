package externaldisplay

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeepResearchClientReadsSelectedContentContract(t *testing.T) {
	var requestedPath string
	var query map[string]string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		query = map[string]string{
			"task_id":    r.URL.Query().Get("task_id"),
			"user_id":    r.URL.Query().Get("user_id"),
			"session_id": r.URL.Query().Get("session_id"),
			"message_id": r.URL.Query().Get("message_id"),
		}
		if r.URL.Path != "/api/deep-report/selected-content" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"report_id":  "task-1",
			"user_id":    "user-1",
			"session_id": "main:session-1",
			"status":     "completed",
			"content_id": "service_content:task-1:deep_report_result",
			"content_json": map[string]interface{}{
				"overview_json": map[string]interface{}{"skinAttribute": map[string]interface{}{"stage": "年轻肌"}},
				"decode_json":   map[string]interface{}{"signals": []interface{}{map[string]interface{}{"name": "黑头"}}},
				"secret_json": map[string]interface{}{
					"morningTitle": "晨间密典",
					"morningSteps": []interface{}{map[string]interface{}{"name": "温和洁面"}},
					"eveningTitle": "晚间密典",
					"eveningSteps": []interface{}{map[string]interface{}{"name": "舒缓修护"}},
				},
				"track_json": map[string]interface{}{"signalItems": []interface{}{map[string]interface{}{"label": "黑头"}}},
			},
			"progress": 100,
		})
	}))
	defer upstream.Close()

	client := NewDeepResearchHTTPClient(upstream.URL, upstream.Client())
	content, err := client.GetSelectedContent(context.Background(), DeepResearchSelectedContentRequest{
		UserID:    "user-1",
		TaskID:    "task-1",
		SessionID: "main:session-1",
		MessageID: "message-1",
	})
	if err != nil {
		t.Fatalf("GetSelectedContent() error = %v", err)
	}
	if requestedPath != "/api/deep-report/selected-content" {
		t.Fatalf("requestedPath = %q", requestedPath)
	}
	wantQuery := map[string]string{"task_id": "task-1", "user_id": "user-1", "session_id": "main:session-1", "message_id": "message-1"}
	for key, want := range wantQuery {
		if query[key] != want {
			t.Fatalf("query[%s] = %q, want %q", key, query[key], want)
		}
	}
	if content.ReportID != "task-1" || content.ContentID != "service_content:task-1:deep_report_result" {
		t.Fatalf("content identity = %#v", content)
	}
	overview := content.ContentJSON["overview_json"].(map[string]interface{})
	skinAttribute := overview["skinAttribute"].(map[string]interface{})
	if skinAttribute["stage"] != "年轻肌" {
		t.Fatalf("overview stage = %#v", overview)
	}

	body, err := json.Marshal(content)
	if err != nil {
		t.Fatalf("Marshal(content) error = %v", err)
	}
	if stringContains(string(body), `"progress"`) {
		t.Fatalf("selected content leaked forbidden progress field: %s", body)
	}
}
