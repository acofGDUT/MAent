package mojingmq

import (
	"strings"
	"testing"
)

const (
	testMsgID     = "msg-status-1"
	testUserID    = "290"
	testTaskID    = "task-smoke-1"
	testSessionID = "main:session-1"
)

func TestDecideSkinAnalysisProjectionIgnoresProgressSequenceThatIsNotNewer(t *testing.T) {
	decision := decideSkinAnalysisProjection(SkinAnalysisStateRecord{
		Status:   "progress",
		Sequence: 3,
	}, &existingSkinAnalysisTask{
		Status:               "progress",
		LastEventSequence:    3,
		HasLastEventSequence: true,
	})

	if decision.Project {
		t.Fatalf("Project = true, want false")
	}
	if decision.IgnoreReason != "progress_sequence_not_newer" {
		t.Fatalf("IgnoreReason = %q", decision.IgnoreReason)
	}
}

func TestDecideSkinAnalysisProjectionDoesNotOverwriteTerminalTask(t *testing.T) {
	decision := decideSkinAnalysisProjection(SkinAnalysisStateRecord{
		Status:   "progress",
		Sequence: 8,
	}, &existingSkinAnalysisTask{
		Status: "completed",
	})

	if decision.Project {
		t.Fatalf("Project = true, want false")
	}
	if decision.Notify {
		t.Fatalf("Notify = true, want false")
	}
	if decision.IgnoreReason != "existing_task_terminal" {
		t.Fatalf("IgnoreReason = %q", decision.IgnoreReason)
	}
}

func TestDecideSkinAnalysisProjectionDoesNotDowngradeToRequested(t *testing.T) {
	decision := decideSkinAnalysisProjection(SkinAnalysisStateRecord{
		Status: "requested",
	}, &existingSkinAnalysisTask{
		Status: "progress",
	})

	if decision.Project {
		t.Fatalf("Project = true, want false")
	}
	if decision.Notify {
		t.Fatalf("Notify = true, want false")
	}
	if decision.IgnoreReason != "requested_would_downgrade_task" {
		t.Fatalf("IgnoreReason = %q", decision.IgnoreReason)
	}
}

func TestDecideSkinAnalysisProjectionProjectsTerminalStatusAndNotifies(t *testing.T) {
	decision := decideSkinAnalysisProjection(SkinAnalysisStateRecord{
		Status: "failed",
	}, &existingSkinAnalysisTask{
		Status:               "progress",
		LastEventSequence:    4,
		HasLastEventSequence: true,
	})

	if !decision.Project {
		t.Fatalf("Project = false, want true")
	}
	if !decision.Notify {
		t.Fatalf("Notify = false, want true")
	}
}

func TestNormalizeSkinAnalysisStateRecordRequiresExternalIDs(t *testing.T) {
	_, err := normalizeSkinAnalysisStateRecord(SkinAnalysisStateRecord{
		SchemaVersion:    "1.0",
		MsgID:            "",
		IdempotencyKey:   "skin_analysis:task-1:completed",
		TraceID:          "trace-1",
		Timestamp:        "2026-06-29T00:03:00Z",
		Producer:         "skinprocessor",
		EventType:        "skin_analysis.completed",
		UserID:           testUserID,
		TaskID:           testTaskID,
		Status:           "completed",
		CompletedAt:      "2026-06-29T00:03:00Z",
		EnvelopeSnapshot: []byte(`{"msg_id":"status-msg-1"}`),
	})

	if err == nil {
		t.Fatalf("normalizeSkinAnalysisStateRecord() error = nil, want required id error")
	}
}

func TestNormalizeSkinAnalysisStateRecordMapsPayloadFieldsForPostgres(t *testing.T) {
	record, err := normalizeSkinAnalysisStateRecord(SkinAnalysisStateRecord{
		SchemaVersion:    "1.0",
		MsgID:            testMsgID,
		IdempotencyKey:   "skin_analysis:" + testTaskID + ":progress:5",
		TraceID:          "trace-1",
		Timestamp:        "2026-06-29T00:03:00Z",
		Producer:         "skinprocessor",
		EventType:        "skin_analysis.progress",
		UserID:           testUserID,
		SessionID:        testSessionID,
		TaskID:           testTaskID,
		Status:           "progress",
		Stage:            "image_analysis",
		Message:          "image quality checked",
		Sequence:         5,
		UpdatedAt:        "2026-06-29T00:01:00Z",
		EnvelopeSnapshot: []byte(`{"msg_id":"msg-status-1"}`),
		Extra: map[string]interface{}{
			"result_summary": "partial result",
			"content_id":     "service_content:task-smoke-1:skin_analysis_result",
			"render_view_id": "render-view:task-smoke-1",
		},
	})
	if err != nil {
		t.Fatalf("normalizeSkinAnalysisStateRecord() error = %v", err)
	}

	if record.MsgID != testMsgID {
		t.Fatalf("MsgID = %q", record.MsgID)
	}
	if record.UserID != testUserID {
		t.Fatalf("UserID = %q", record.UserID)
	}
	if record.TaskID != testTaskID {
		t.Fatalf("TaskID = %q", record.TaskID)
	}
	if record.ContentID != "service_content:task-smoke-1:skin_analysis_result" {
		t.Fatalf("ContentID = %v", record.ContentID)
	}
	if record.RenderViewID != "render-view:task-smoke-1" {
		t.Fatalf("RenderViewID = %v", record.RenderViewID)
	}
	if record.Sequence != 5 {
		t.Fatalf("Sequence = %v, want 5", record.Sequence)
	}
	if record.EventTime.Format("2006-01-02T15:04:05Z") != "2026-06-29T00:01:00Z" {
		t.Fatalf("EventTime = %s", record.EventTime.Format("2006-01-02T15:04:05Z"))
	}
}

func TestNormalizeSkinAnalysisStateRecordMapsCompletedResultReferenceFields(t *testing.T) {
	record, err := normalizeSkinAnalysisStateRecord(SkinAnalysisStateRecord{
		SchemaVersion:    "1.0",
		MsgID:            testMsgID,
		IdempotencyKey:   "skin_analysis:" + testTaskID + ":completed",
		TraceID:          "trace-1",
		Timestamp:        "2026-06-29T00:03:00Z",
		Producer:         "skinprocessor",
		EventType:        "skin_analysis.completed",
		UserID:           testUserID,
		SessionID:        testSessionID,
		TaskID:           testTaskID,
		Status:           "completed",
		CompletedAt:      "2026-06-29T00:03:00Z",
		ContentID:        "service_content:task-smoke-1:skin_analysis_result",
		BusinessRefID:    "service_content:task-smoke-1:skin_analysis_result",
		RenderViewID:     "render-view:task-smoke-1",
		DetailURL:        "/skin-analysis/tasks/task-smoke-1",
		ResultSummary:    "年轻紧致底子好",
		EnvelopeSnapshot: []byte(`{"msg_id":"msg-status-1"}`),
	})
	if err != nil {
		t.Fatalf("normalizeSkinAnalysisStateRecord() error = %v", err)
	}
	if record.ContentID != "service_content:task-smoke-1:skin_analysis_result" {
		t.Fatalf("ContentID = %v", record.ContentID)
	}
	if record.RenderViewID != "render-view:task-smoke-1" {
		t.Fatalf("RenderViewID = %v", record.RenderViewID)
	}
	if record.DetailURL != "/skin-analysis/tasks/task-smoke-1" {
		t.Fatalf("DetailURL = %v", record.DetailURL)
	}
	if summary := taskResultSummary(record.SkinAnalysisStateRecord); summary != "年轻紧致底子好" {
		t.Fatalf("taskResultSummary = %v", summary)
	}
}

func TestTaskFailureRetryableOnlyAppliesToFailedStatus(t *testing.T) {
	if !taskFailureRetryable(SkinAnalysisStateRecord{Status: "failed", Retryable: true}) {
		t.Fatalf("failed retryable task was not marked retryable")
	}
	if taskFailureRetryable(SkinAnalysisStateRecord{Status: "progress", Retryable: true}) {
		t.Fatalf("progress task must not be marked retryable")
	}
	if taskFailureRetryable(SkinAnalysisStateRecord{Status: "cancelled", Retryable: true}) {
		t.Fatalf("cancelled task must not be marked retryable")
	}
}

func TestPostgresStateRecorderUsesConfiguredSkinVaultDomain(t *testing.T) {
	recorder := NewPostgresStateRecorder(PostgresStateRecorderSettings{
		ServiceDomain: "skinvault",
		TaskType:      "skincare_cabinet",
		DisplayName:   "SkinVault",
	})
	record, err := recorder.normalizeStateRecord(SkinAnalysisStateRecord{
		SchemaVersion:    "1.0",
		MsgID:            "msg-skinvault-1",
		IdempotencyKey:   "skincare_cabinet:skinvault-task-1:skincare_cabinet.completed",
		TraceID:          "trace-skinvault-1",
		Timestamp:        "2026-07-03T00:03:00Z",
		Producer:         "skinvault",
		EventType:        "skincare_cabinet.completed",
		UserID:           testUserID,
		TaskID:           "skinvault-task-1",
		Status:           "completed",
		CompletedAt:      "2026-07-03T00:03:00Z",
		ContentID:        "service_content:skinvault-task-1:product_identification_result",
		ResultSummary:    "护肤柜产品导入完成",
		EnvelopeSnapshot: []byte(`{"msg_id":"msg-skinvault-1"}`),
	})
	if err != nil {
		t.Fatalf("normalizeStateRecord() error = %v", err)
	}
	if !strings.Contains(record.ActionParams, `"service_domain":"skinvault"`) {
		t.Fatalf("ActionParams = %s", record.ActionParams)
	}
	if recorder.taskTitle(record.SkinAnalysisStateRecord) != "SkinVault task" {
		t.Fatalf("taskTitle = %q", recorder.taskTitle(record.SkinAnalysisStateRecord))
	}
	_, _, title, _ := recorder.notificationFields(record.SkinAnalysisStateRecord)
	if title != "SkinVault completed" {
		t.Fatalf("notification title = %q", title)
	}
}
