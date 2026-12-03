package externaldisplay

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSkinDiaryByRequestBuildsPageDTOFromRenderView(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/render-views/by-request" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("task_id") != "task-1" || r.URL.Query().Get("user_id") != "user-1" {
			t.Fatalf("unexpected query = %s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      true,
			"matched": true,
			"render_views": []interface{}{
				map[string]interface{}{
					"id":                 "render-46",
					"service_content_id": "content-33",
					"summary":            "今日状态稳定",
					"state":              "stable",
					"state_label":        "今日状态稳定！",
					"analyzed_at":        "2026-07-07T10:00:00Z",
					"chips": []interface{}{
						map[string]interface{}{"label": "泛红", "isNew": true, "severity": "mild"},
					},
					"morning_steps": []interface{}{
						map[string]interface{}{"order": 1, "title": "洁面", "usage": "温和洁面", "effect": "减少刺激"},
					},
					"evening_steps": []interface{}{
						map[string]interface{}{"order": 1, "title": "修护", "usage": "薄涂精华", "effect": "稳定屏障"},
					},
				},
			},
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinDiary: NewSkinDiaryHTTPClient(upstream.URL, upstream.Client()),
	})
	diary, err := service.SkinDiaryByRequest(context.Background(), SkinDiaryByRequestRequest{
		UserID:    "user-1",
		TaskID:    "task-1",
		SessionID: "session-1",
		MessageID: "message-1",
	})
	if err != nil {
		t.Fatalf("SkinDiaryByRequest() error = %v", err)
	}
	if diary.ID != "render-46" {
		t.Fatalf("ID = %q", diary.ID)
	}
	if diary.StateLabel != "今日状态稳定！" || diary.Summary != "今日状态稳定" {
		t.Fatalf("diary = %#v", diary)
	}
	if len(diary.Chips) != 1 || diary.Chips[0]["label"] != "泛红" {
		t.Fatalf("chips = %#v", diary.Chips)
	}
	if len(diary.MorningSteps) != 1 || diary.MorningSteps[0]["title"] != "洁面" {
		t.Fatalf("morning steps = %#v", diary.MorningSteps)
	}

	body, err := json.Marshal(diary)
	if err != nil {
		t.Fatalf("Marshal(diary) error = %v", err)
	}
	for _, forbidden := range []string{"progressPercent", "progress_percent", `"progress"`} {
		if containsJSONKey(body, forbidden) {
			t.Fatalf("response contains forbidden progress field %s: %s", forbidden, body)
		}
	}
}

func TestSkinDiaryListAndDetailBuildPageDTOFromRenderViews(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/render-views":
			if r.URL.Query().Get("user_id") != "user-1" || r.URL.Query().Get("limit") != "10" || r.URL.Query().Get("offset") != "20" {
				t.Fatalf("unexpected list query = %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":      true,
				"matched": true,
				"total":   3,
				"render_views": []interface{}{
					renderViewRecord("render-46", "2026-07-07T10:00:00Z"),
				},
			})
		case "/render-views/render-46":
			if r.URL.Query().Get("user_id") != "user-1" {
				t.Fatalf("unexpected detail query = %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":          true,
				"matched":     true,
				"render_view": renderViewRecord("render-46", "2026-07-07T10:00:00Z"),
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinDiary: NewSkinDiaryHTTPClient(upstream.URL, upstream.Client()),
	})
	history, err := service.SkinDiaryList(context.Background(), SkinDiaryListRequest{
		UserID: "user-1",
		Limit:  10,
		Offset: 20,
	})
	if err != nil {
		t.Fatalf("SkinDiaryList() error = %v", err)
	}
	if history.Total != 3 || len(history.List) != 1 {
		t.Fatalf("history total/len = %d/%d", history.Total, len(history.List))
	}
	if history.List[0].ID != "render-46" || history.List[0].State != "stable" {
		t.Fatalf("history item = %#v", history.List[0])
	}

	detail, err := service.SkinDiaryDetail(context.Background(), SkinDiaryDetailRequest{
		UserID:    "user-1",
		ContentID: "render-46",
	})
	if err != nil {
		t.Fatalf("SkinDiaryDetail() error = %v", err)
	}
	if detail.ID != "render-46" || detail.StateLabel != "今日状态稳定！" || detail.AnalyzedAt != "2026-07-07T10:00:00Z" {
		t.Fatalf("detail = %#v", detail)
	}
	if len(detail.EveningSteps) != 1 || detail.EveningSteps[0]["title"] != "修护" {
		t.Fatalf("evening steps = %#v", detail.EveningSteps)
	}
}

func TestSkinDiaryFallsBackToLegacyServiceContentEndpoints(t *testing.T) {
	var paths []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/render-views", "/render-views/content-33", "/render-views/by-request":
			http.NotFound(w, r)
		case "/service-contents":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":               true,
				"matched":          true,
				"total":            1,
				"service_contents": []interface{}{nestedSkinDiaryRecord("content-33", "2026-07-07T10:00:00Z")},
			})
		case "/service-contents/content-33":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":              true,
				"matched":         true,
				"service_content": nestedSkinDiaryRecord("content-33", "2026-07-07T10:00:00Z"),
			})
		case "/service-contents/by-request":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":               true,
				"matched":          true,
				"service_contents": []interface{}{nestedSkinDiaryRecord("content-33", "2026-07-07T10:00:00Z")},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinDiary: NewSkinDiaryHTTPClient(upstream.URL, upstream.Client()),
	})

	history, err := service.SkinDiaryList(context.Background(), SkinDiaryListRequest{
		UserID: "user-1",
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("SkinDiaryList() legacy fallback error = %v", err)
	}
	if history.Total != 1 || len(history.List) != 1 || history.List[0].ID != "content-33" {
		t.Fatalf("legacy history = %#v", history)
	}

	detail, err := service.SkinDiaryDetail(context.Background(), SkinDiaryDetailRequest{
		UserID:    "user-1",
		ContentID: "content-33",
	})
	if err != nil {
		t.Fatalf("SkinDiaryDetail() legacy fallback error = %v", err)
	}
	if detail.ID != "content-33" || detail.Summary == "" {
		t.Fatalf("legacy detail = %#v", detail)
	}

	byRequest, err := service.SkinDiaryByRequest(context.Background(), SkinDiaryByRequestRequest{
		UserID:    "user-1",
		TaskID:    "task-1",
		SessionID: "session-1",
		MessageID: "message-1",
	})
	if err != nil {
		t.Fatalf("SkinDiaryByRequest() legacy fallback error = %v", err)
	}
	if byRequest.ID != "content-33" {
		t.Fatalf("legacy by-request = %#v", byRequest)
	}

	for _, expected := range []string{
		"/render-views",
		"/service-contents",
		"/render-views/content-33",
		"/service-contents/content-33",
		"/render-views/by-request",
		"/service-contents/by-request",
	} {
		found := false
		for _, path := range paths {
			if path == expected {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("fallback path %q not called; paths=%v", expected, paths)
		}
	}
}

func renderViewRecord(id string, analyzedAt string) map[string]interface{} {
	return map[string]interface{}{
		"id": id, "service_content_id": "content-33", "service_task_id": "task-1", "user_id": "user-1",
		"state": "stable", "state_label": "今日状态稳定！", "summary": "今日状态稳定", "analyzed_at": analyzedAt,
		"chips":         []interface{}{map[string]interface{}{"label": "泛红", "isNew": false}},
		"morning_steps": []interface{}{},
		"evening_steps": []interface{}{map[string]interface{}{"order": 1, "title": "修护", "usage": "薄涂精华", "effect": "稳定屏障"}},
	}
}

func nestedSkinDiaryRecord(id string, createdAt string) map[string]interface{} {
	return map[string]interface{}{
		"identity": map[string]interface{}{
			"id":              id,
			"service_task_id": "task-1",
			"user_id":         "user-1",
			"task_id":         "task-1",
			"session_id":      "session-1",
			"message_id":      "message-1",
		},
		"content": map[string]interface{}{
			"content_type":      "skin_diary",
			"content_date":      "2026-07-07",
			"content_slot":      "evening",
			"generation_reason": "requested",
			"title":             "晚间肌肤日记",
			"summary":           "今日状态稳定",
			"content_markdown":  "## 晚间肌肤日记",
		},
		"data": map[string]interface{}{
			"content_json": map[string]interface{}{
				"display": map[string]interface{}{
					"state":         "stable",
					"stateLabel":    "今日状态稳定！",
					"summary":       "今日状态稳定",
					"chips":         []interface{}{map[string]interface{}{"label": "泛红", "isNew": false}},
					"morning_steps": []interface{}{},
					"evening_steps": []interface{}{map[string]interface{}{"order": 1, "title": "修护", "usage": "薄涂精华", "effect": "稳定屏障"}},
				},
			},
			"object_refs": []interface{}{},
			"version":     1,
		},
		"timestamps": map[string]interface{}{
			"created_at": createdAt,
			"updated_at": createdAt,
		},
	}
}
