package card

import (
	"encoding/json"
	"fmt"
)

// FromBusinessEvent is the presentation boundary. Agent supplies facts;
// HotGo selects the card kind, standard actions and display variant.
func FromBusinessEvent(raw interface{}) (map[string]interface{}, string, error) {
	data, err := json.Marshal(raw)
	if err != nil || len(data) > MaxBytes {
		return nil, "", fmt.Errorf("invalid business event")
	}
	var event struct {
		Version string `json:"schema_version"`
		ID      string `json:"event_id"`
		Type    string `json:"event_type"`
		Source  string `json:"source_kind"`
		Entity  string `json:"entity_id"`
		TaskID  string `json:"task_id"`
		Payload struct {
			Title     string                   `json:"title"`
			Summary   string                   `json:"summary"`
			Status    string                   `json:"status"`
			Stage     string                   `json:"stage"`
			Progress  int                      `json:"progress_percent"`
			Retryable bool                     `json:"retryable"`
			Options   []map[string]interface{} `json:"options"`
			Result    struct {
				ID      string `json:"result_id"`
				Content string `json:"content_id"`
			} `json:"result"`
		} `json:"payload"`
	}
	if json.Unmarshal(data, &event) != nil || event.Version != "1" || event.ID == "" || event.Entity == "" {
		return nil, "", fmt.Errorf("invalid business event identity")
	}
	p := event.Payload
	var card map[string]interface{}
	switch event.Type {
	case "task.created", "task.status_changed":
		if event.TaskID == "" {
			return nil, "", fmt.Errorf("task_id required")
		}
		status := p.Status
		switch status {
		case "queued", "requested", "accepted", "running", "wait_external", "progress", "active":
			status = "active"
		case "completed", "succeeded":
			status = "completed"
		case "failed", "cancelled":
		default:
			return nil, "", fmt.Errorf("unsupported task status")
		}
		if status == "completed" && (p.Result.ID != "" || p.Result.Content != "") {
			card, err = ResultCard("task:"+event.TaskID, event.Source, p.Title, p.Summary, event.TaskID, p.Result.ID, p.Result.Content, "")
		} else {
			card, err = TaskCard("task:"+event.TaskID, event.Source, p.Title, p.Summary, event.TaskID, status, p.Progress, p.Retryable)
			if err == nil {
				card["task"].(map[string]interface{})["stage"] = p.Stage
				if status == "completed" {
					card["primary_action"] = nil
					card["secondary_action"] = nil
				}
			}
		}
	case "info.created", "decision.requested":
		kind := "info"
		if event.Type == "decision.requested" {
			kind = "decision"
		}
		card = map[string]interface{}{"schema_version": "1", "card_id": event.Entity, "card_kind": kind, "source_kind": event.Source, "title": p.Title, "body": p.Summary, "options": p.Options}
		if kind == "info" {
			card["primary_action"] = map[string]interface{}{"action_type": "acknowledge", "label": "知道了"}
		}
		card, err = Normalize(card)
	default:
		return nil, "", fmt.Errorf("unsupported business event type")
	}
	if card != nil {
		card["revision"] = 1
	}
	return card, event.ID, err
}
