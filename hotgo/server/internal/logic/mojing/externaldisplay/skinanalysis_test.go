package externaldisplay

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSkinAnalysisByRequestBuildsChatAnalysisCardDTO(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/skin-analysis/service-contents" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"service_contents": []interface{}{
				map[string]interface{}{
					"id":           "analysis-content-1",
					"content_type": "skin_analysis_result",
					"summary":      "屏障稳定，轻微泛红",
					"content_json": map[string]interface{}{
						"imageUrl":   "https://cdn.example/skin.jpg",
						"cardIntro":  "初步分析结果",
						"advice":     "今晚以舒缓修护为主",
						"content":    "屏障稳定，轻微泛红",
						"analysisId": "analysis-1",
						"results": []interface{}{
							map[string]interface{}{"label": "泛红", "value": "轻微", "color": "#E58A8A"},
						},
					},
				},
			},
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinProcessor: NewSkinProcessorHTTPClient(upstream.URL, upstream.Client()),
	})
	card, err := service.SkinAnalysisByRequest(context.Background(), SkinAnalysisByRequestRequest{
		UserID:    "user-1",
		TaskID:    "task-1",
		SessionID: "session-1",
		MessageID: "message-1",
	})
	if err != nil {
		t.Fatalf("SkinAnalysisByRequest() error = %v", err)
	}
	if card.AnalysisID != "analysis-1" || card.ImageURL != "https://cdn.example/skin.jpg" {
		t.Fatalf("card identity = %#v", card)
	}
	if card.Content != "屏障稳定，轻微泛红" || card.Advice != "今晚以舒缓修护为主" {
		t.Fatalf("card content = %#v", card)
	}
	if len(card.Results) != 1 || card.Results[0]["label"] != "泛红" {
		t.Fatalf("results = %#v", card.Results)
	}
}

func TestSkinAnalysisDetailAndByTaskRecoverCardFromFormattedServiceContent(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/skin-analysis/service-contents/by-task/task-1":
			if r.URL.Query().Get("user_id") != "user-1" {
				t.Fatalf("unexpected by-task query = %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"service_contents": []interface{}{formattedSkinAnalysisRecord()},
			})
		case "/skin-analysis/service-contents/analysis-content-1":
			if r.URL.Query().Get("user_id") != "user-1" {
				t.Fatalf("unexpected detail query = %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"service_content": formattedSkinAnalysisRecord(),
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinProcessor: NewSkinProcessorHTTPClient(upstream.URL, upstream.Client()),
	})
	byTask, err := service.SkinAnalysisByTask(context.Background(), SkinAnalysisByTaskRequest{
		UserID: "user-1",
		TaskID: "task-1",
	})
	if err != nil {
		t.Fatalf("SkinAnalysisByTask() error = %v", err)
	}
	if byTask.AnalysisID != "analysis-content-1" || byTask.ImageURL != "https://cdn.example/skin.jpg" {
		t.Fatalf("byTask identity = %#v", byTask)
	}
	if len(byTask.Results) != 1 || byTask.Results[0]["label"] != "黑头" {
		t.Fatalf("byTask results = %#v", byTask.Results)
	}

	detail, err := service.SkinAnalysisDetail(context.Background(), SkinAnalysisDetailRequest{
		UserID:     "user-1",
		AnalysisID: "analysis-content-1",
	})
	if err != nil {
		t.Fatalf("SkinAnalysisDetail() error = %v", err)
	}
	if detail.Content != "屏障稳定，轻微黑头" || detail.Advice != "鼻部有轻微黑头，今晚以温和清洁为主" {
		t.Fatalf("detail = %#v", detail)
	}
}

func formattedSkinAnalysisRecord() map[string]interface{} {
	return map[string]interface{}{
		"id":           "analysis-content-1",
		"content_type": "skin_analysis_result",
		"summary":      "屏障稳定，轻微黑头",
		"formatted_content_json": []interface{}{
			map[string]interface{}{
				"decode_json": map[string]interface{}{
					"signals": []interface{}{
						map[string]interface{}{
							"name":          "黑头",
							"locationText":  "鼻部",
							"aiLevelDetail": "鼻部有轻微黑头，今晚以温和清洁为主",
							"images": []interface{}{
								map[string]interface{}{"url": "https://cdn.example/skin.jpg", "label": "原图"},
							},
						},
					},
				},
			},
		},
	}
}
