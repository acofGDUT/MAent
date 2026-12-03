package mojingmq

import "testing"

func TestParseSkinAnalysisProgressPayloadPreservesExtra(t *testing.T) {
	payload, err := ParseSkinAnalysisStatusPayload([]byte(`{
		"task_id": "runtime-task-1",
		"external_task_id": "skinprocessor-task-1",
			"message_id": "message-1",
			"status": "progress",
			"stage": "image_analysis",
			"message": "image quality checked",
		"sequence": 3,
		"updated_at": "2026-06-29T00:01:00Z",
		"extra": {
			"current_step": "face_region_quality_check",
			"unknown_future_field": {
				"kept": true
			}
		}
	}`))
	if err != nil {
		t.Fatalf("ParseSkinAnalysisStatusPayload() error = %v", err)
	}

	if payload.Status != "progress" {
		t.Fatalf("Status = %q, want progress", payload.Status)
	}
	if payload.Stage != "image_analysis" {
		t.Fatalf("Stage = %q, want image_analysis", payload.Stage)
	}
	if payload.Extra["unknown_future_field"] == nil {
		t.Fatalf("Extra did not preserve unknown_future_field")
	}
}

func TestParseSkinAnalysisLifecyclePayloadsPreserveExtra(t *testing.T) {
	cases := []string{
		`{"task_id":"task-1","status":"requested","extra":{"unknown_future_field":{"kept":true}}}`,
		`{"task_id":"task-1","status":"accepted","accepted_at":"2026-06-29T00:00:01Z","extra":{"unknown_future_field":{"kept":true}}}`,
		`{"task_id":"task-1","status":"progress","stage":"image_analysis","message":"running","updated_at":"2026-06-29T00:01:00Z","extra":{"unknown_future_field":{"kept":true}}}`,
		`{"task_id":"task-1","status":"completed","completed_at":"2026-06-29T00:03:00Z","extra":{"unknown_future_field":{"kept":true}}}`,
		`{"task_id":"task-1","status":"failed","error_code":"IMAGE_FETCH_FAILED","failure_stage":"resource_fetch","retryable":true,"failed_at":"2026-06-29T00:03:00Z","extra":{"unknown_future_field":{"kept":true}}}`,
		`{"task_id":"task-1","status":"cancelled","cancelled_at":"2026-06-29T00:02:00Z","extra":{"unknown_future_field":{"kept":true}}}`,
	}
	for _, raw := range cases {
		payload, err := ParseSkinAnalysisStatusPayload([]byte(raw))
		if err != nil {
			t.Fatalf("ParseSkinAnalysisStatusPayload() error = %v", err)
		}
		if payload.Extra["unknown_future_field"] == nil {
			t.Fatalf("Extra did not preserve unknown_future_field for %s", payload.Status)
		}
	}
}

func TestParseSkinAnalysisStatusPayloadAllowsEnvelopeOwnedIDs(t *testing.T) {
	payload, err := ParseSkinAnalysisStatusPayload([]byte(`{
		"status": "accepted",
		"accepted_at": "2026-07-03T00:00:00Z"
	}`))
	if err != nil {
		t.Fatalf("ParseSkinAnalysisStatusPayload() error = %v", err)
	}
	if payload.TaskID != "" {
		t.Fatalf("TaskID = %q, want empty payload task_id", payload.TaskID)
	}
	if payload.Status != "accepted" {
		t.Fatalf("Status = %q, want accepted", payload.Status)
	}
}

func TestParseSkinAnalysisCompletedPayloadMapsResultReferenceFields(t *testing.T) {
	payload, err := ParseSkinAnalysisStatusPayload([]byte(`{
		"status": "completed",
		"completed_at": "2026-07-03T00:00:00Z",
		"content_id": "service_content:task-1:skin_analysis_result",
		"business_ref_id": "service_content:task-1:skin_analysis_result",
		"render_view_id": "render-view:task-1",
		"detail_url": "/skin-analysis/tasks/task-1",
		"result_summary": "年轻紧致底子好"
	}`))
	if err != nil {
		t.Fatalf("ParseSkinAnalysisStatusPayload() error = %v", err)
	}
	if payload.ContentID != "service_content:task-1:skin_analysis_result" {
		t.Fatalf("ContentID = %q", payload.ContentID)
	}
	if payload.ResultSummary != "年轻紧致底子好" {
		t.Fatalf("ResultSummary = %q", payload.ResultSummary)
	}
}
