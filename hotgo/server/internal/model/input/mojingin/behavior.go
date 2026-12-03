package mojingin

import "encoding/json"

type AppBehaviorEvent struct {
	SchemaVersion int         `json:"schema_version"`
	EventID       string      `json:"event_id"`
	MiniSessionID string      `json:"mini_session_id"`
	PageViewID    string      `json:"page_view_id"`
	PageID        string      `json:"page_id"`
	EventType     string      `json:"event_type"`
	TriggerID     string      `json:"trigger_id"`
	SourcePageID  string      `json:"source_page_id"`
	OccurredAt    int64       `json:"occurred_at"`
	DeviceID      string      `json:"device_id"`
	Value         interface{} `json:"value"`
	AppVersion    string      `json:"app_version"`
}

type AppBehaviorBatchInp struct {
	Authorization string
	TraceID       string
	Events        []json.RawMessage
}

type AppBehaviorRejectedModel struct {
	EventID string `json:"event_id,omitempty"`
	Reason  string `json:"reason"`
}

type AppBehaviorBatchModel struct {
	AcceptedCount  int                         `json:"accepted_count"`
	DuplicateCount int                         `json:"duplicate_count"`
	Rejected       []*AppBehaviorRejectedModel `json:"rejected,omitempty"`
}
