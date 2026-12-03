package mojingmq

import (
	"encoding/json"
	"fmt"

	mojingcard "hotgo/internal/logic/mojing/card"
)

var skinAnalysisStatuses = map[string]struct{}{
	"requested": {},
	"accepted":  {},
	"progress":  {},
	"completed": {},
	"failed":    {},
	"cancelled": {},
}

type SkinAnalysisStatusPayload struct {
	TaskID          string                 `json:"task_id"`
	ExternalTaskID  string                 `json:"external_task_id,omitempty"`
	MessageID       string                 `json:"message_id,omitempty"`
	Status          string                 `json:"status"`
	Stage           string                 `json:"stage,omitempty"`
	ProgressPercent int                    `json:"progress_percent,omitempty"`
	Message         string                 `json:"message,omitempty"`
	Sequence        int                    `json:"sequence,omitempty"`
	UpdatedAt       string                 `json:"updated_at,omitempty"`
	AcceptedAt      string                 `json:"accepted_at,omitempty"`
	CompletedAt     string                 `json:"completed_at,omitempty"`
	FailedAt        string                 `json:"failed_at,omitempty"`
	CancelledAt     string                 `json:"cancelled_at,omitempty"`
	ErrorCode       string                 `json:"error_code,omitempty"`
	Retryable       bool                   `json:"retryable,omitempty"`
	FailureStage    string                 `json:"failure_stage,omitempty"`
	CancelReason    string                 `json:"cancel_reason,omitempty"`
	ContentID       string                 `json:"content_id,omitempty"`
	BusinessRefID   string                 `json:"business_ref_id,omitempty"`
	RenderViewID    string                 `json:"render_view_id,omitempty"`
	DetailURL       string                 `json:"detail_url,omitempty"`
	ResultSummary   string                 `json:"result_summary,omitempty"`
	Card            map[string]interface{} `json:"card,omitempty"`
	Extra           map[string]interface{} `json:"extra,omitempty"`
}

func ParseSkinAnalysisStatusPayload(data []byte) (*SkinAnalysisStatusPayload, error) {
	return ParseServiceStatusPayload(data, "skin_analysis")
}

func ParseServiceStatusPayload(data []byte, serviceName string) (*SkinAnalysisStatusPayload, error) {
	var payload SkinAnalysisStatusPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	if _, ok := skinAnalysisStatuses[payload.Status]; !ok {
		if serviceName == "" {
			serviceName = "service"
		}
		return nil, fmt.Errorf("unsupported %s status: %s", serviceName, payload.Status)
	}
	if payload.Extra == nil {
		payload.Extra = map[string]interface{}{}
	}
	if payload.ProgressPercent < 0 || payload.ProgressPercent > 100 {
		return nil, fmt.Errorf("progress_percent must be between 0 and 100")
	}
	if payload.Card != nil {
		normalized, err := mojingcard.Normalize(payload.Card)
		if err != nil {
			return nil, fmt.Errorf("invalid card: %w", err)
		}
		payload.Card = normalized
	}
	if payload.Status == "progress" {
		if payload.Stage == "" {
			return nil, fmt.Errorf("stage is required for progress")
		}
		if payload.Message == "" {
			return nil, fmt.Errorf("message is required for progress")
		}
		if payload.UpdatedAt == "" {
			return nil, fmt.Errorf("updated_at is required for progress")
		}
	}
	return &payload, nil
}
