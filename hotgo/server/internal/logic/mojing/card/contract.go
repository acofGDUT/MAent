// Package card contains the versioned function-card contract shared by Agent
// ingress and HotGo persistence.  It validates semantics only; the client is
// still responsible for choosing the visual layout.
package card

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	SchemaVersion = "1"
	MaxBytes      = 64 * 1024
)

var cardKinds = map[string]struct{}{
	"info": {}, "decision": {}, "task": {}, "result": {},
}

var cardVariants = map[string]struct{}{
	"default": {}, "summary_collapsed": {}, "result_collapsed": {},
}

var sourceKinds = map[string]struct{}{
	"system": {}, "deep_report": {}, "skin_diary": {}, "skincare_cabinet": {},
}

var actionTypes = map[string]struct{}{
	"acknowledge": {}, "select": {}, "view_progress": {}, "view_result": {},
	"retry": {}, "cancel": {}, "dismiss": {},
}

// Normalize decodes, validates, and returns a detached canonical card.
func Normalize(value interface{}) (map[string]interface{}, error) {
	if value == nil {
		return nil, nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("card is not JSON serializable: %w", err)
	}
	if len(raw) > MaxBytes {
		return nil, fmt.Errorf("card exceeds %d bytes", MaxBytes)
	}
	if string(raw) == "null" {
		return nil, nil
	}
	var result map[string]interface{}
	if err := json.Unmarshal(raw, &result); err != nil || result == nil {
		return nil, fmt.Errorf("card must be a JSON object")
	}
	if err := validate(result); err != nil {
		return nil, err
	}
	canonical, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("card is not JSON serializable: %w", err)
	}
	if len(canonical) > MaxBytes {
		return nil, fmt.Errorf("card exceeds %d bytes", MaxBytes)
	}
	return result, nil
}

// Dismissed reports whether raw card JSON is the durable "user closed this
// failed task card" marker. It is not a displayable card.
func Dismissed(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return false
	}
	var value map[string]interface{}
	if json.Unmarshal([]byte(raw), &value) != nil || value == nil {
		return false
	}
	dismissed, _ := value["dismissed"].(bool)
	return dismissed
}

// JSON returns the canonical JSON representation of a card.
func JSON(value interface{}) ([]byte, error) {
	normalized, err := Normalize(value)
	if err != nil || normalized == nil {
		return nil, err
	}
	return json.Marshal(normalized)
}

// TaskCard creates the standard task-card fallback for status events emitted
// by workers that predate the explicit card field.
func TaskCard(cardID, sourceKind, title, body, taskID, status string, progress int, retryable bool) (map[string]interface{}, error) {
	if status == "" {
		status = "active"
	}
	if progress < 0 {
		progress = 0
	}
	if progress > 100 {
		progress = 100
	}
	actionType := "view_progress"
	actionLabel := "查看进度"
	if status == "failed" || status == "cancelled" {
		actionType = "retry"
		actionLabel = "重试"
	}
	primaryAction := map[string]interface{}{
		"action_type": actionType,
		"label":       actionLabel,
		"task_id":     taskID,
	}
	secondaryAction := interface{}(nil)
	if status == "active" {
		secondaryAction = map[string]interface{}{"action_type": "cancel", "label": "取消", "task_id": taskID}
	}
	if status == "failed" || status == "cancelled" {
		secondaryAction = map[string]interface{}{
			"action_type": "dismiss",
			"label":       "关掉",
			"task_id":     taskID,
		}
	}
	return Normalize(map[string]interface{}{
		"schema_version":   SchemaVersion,
		"card_id":          cardID,
		"card_kind":        "task",
		"source_kind":      sourceKind,
		"variant":          "default",
		"title":            title,
		"body":             body,
		"primary_action":   primaryAction,
		"secondary_action": secondaryAction,
		"task": map[string]interface{}{
			"task_id":          taskID,
			"status":           status,
			"progress_percent": progress,
			"retryable":        retryable,
		},
	})
}

// ResultCard creates the standard completed-result card for status events.
func ResultCard(cardID, sourceKind, title, body, taskID, resultID, contentID, detailURL string) (map[string]interface{}, error) {
	return Normalize(map[string]interface{}{
		"schema_version": SchemaVersion,
		"card_id":        cardID,
		"card_kind":      "result",
		"source_kind":    sourceKind,
		"variant":        "result_collapsed",
		"title":          title,
		"body":           body,
		"primary_action": map[string]interface{}{
			"action_type": "view_result",
			"label":       "查看",
			"task_id":     taskID,
		},
		"task": map[string]interface{}{
			"task_id": taskID,
			"status":  "completed",
		},
		"result": map[string]interface{}{
			"result_id":  resultID,
			"content_id": contentID,
			"detail_url": detailURL,
		},
	})
}

// Selection is the outcome of confirming a decision card option once.
type Selection struct {
	Card     map[string]interface{}
	SendText string
	Replay   bool
}

// ApplySelection confirms one option on a decision card.
// Repeating the same option is a replay and must not trigger Agent again.
func ApplySelection(card map[string]interface{}, optionID string) (*Selection, error) {
	normalized, err := Normalize(card)
	if err != nil || normalized == nil {
		return nil, fmt.Errorf("CARD_NOT_FOUND")
	}
	if text(normalized["card_kind"]) != "decision" {
		return nil, fmt.Errorf("CARD_NOT_DECISION")
	}
	optionID = strings.TrimSpace(optionID)
	if optionID == "" {
		return nil, fmt.Errorf("CARD_OPTION_INVALID")
	}
	selected := text(normalized["selected_option_id"])
	if selected != "" {
		if selected != optionID {
			return nil, fmt.Errorf("CARD_DECISION_ALREADY_CONFIRMED")
		}
		return &Selection{Card: normalized, SendText: optionSendText(normalized, optionID), Replay: true}, nil
	}
	if !hasOption(normalized, optionID) {
		return nil, fmt.Errorf("CARD_OPTION_INVALID")
	}
	normalized["selected_option_id"] = optionID
	normalized["decision_status"] = "done"
	normalized["label"] = "已确认"
	return &Selection{
		Card:     normalized,
		SendText: optionSendText(normalized, optionID),
		Replay:   false,
	}, nil
}

func hasOption(card map[string]interface{}, optionID string) bool {
	options, err := array(card["options"])
	if err != nil {
		return false
	}
	for _, raw := range options {
		option, ok := raw.(map[string]interface{})
		if ok && text(option["option_id"]) == optionID {
			return true
		}
	}
	return false
}

func optionSendText(card map[string]interface{}, optionID string) string {
	options, err := array(card["options"])
	if err != nil {
		return ""
	}
	for _, raw := range options {
		option, ok := raw.(map[string]interface{})
		if !ok || text(option["option_id"]) != optionID {
			continue
		}
		if send := text(option["send_text"]); send != "" {
			return send
		}
		return text(option["label"])
	}
	return ""
}

func validate(card map[string]interface{}) error {
	if text(card["schema_version"]) != SchemaVersion {
		return fmt.Errorf("card.schema_version must be %q", SchemaVersion)
	}
	for _, field := range []string{"card_id", "card_kind", "source_kind", "title"} {
		if text(card[field]) == "" {
			return fmt.Errorf("card.%s is required", field)
		}
	}
	if _, ok := cardKinds[text(card["card_kind"])]; !ok {
		return fmt.Errorf("unsupported card.card_kind: %s", text(card["card_kind"]))
	}
	if _, ok := sourceKinds[text(card["source_kind"])]; !ok {
		return fmt.Errorf("unsupported card.source_kind: %s", text(card["source_kind"]))
	}
	variant := text(card["variant"])
	if variant == "" {
		variant = "default"
		card["variant"] = variant
	}
	if _, ok := cardVariants[variant]; !ok {
		return fmt.Errorf("unsupported card.variant: %s", variant)
	}

	options, err := array(card["options"])
	if err != nil {
		return fmt.Errorf("card.options must be an array")
	}
	for i, rawOption := range options {
		option, ok := rawOption.(map[string]interface{})
		if !ok {
			return fmt.Errorf("card.options[%d] must be a JSON object", i)
		}
		if text(option["option_id"]) == "" || text(option["label"]) == "" {
			return fmt.Errorf("card.options[%d] requires option_id and label", i)
		}
		if action := text(option["action_type"]); action != "" {
			if _, ok := actionTypes[action]; !ok {
				return fmt.Errorf("unsupported card.options[%d].action_type: %s", i, action)
			}
		}
	}
	if text(card["card_kind"]) == "decision" && len(options) < 2 {
		return fmt.Errorf("decision card requires at least two options")
	}
	if status := text(card["decision_status"]); status != "" && status != "pending" && status != "done" {
		return fmt.Errorf("unsupported card.decision_status: %s", status)
	}
	for _, field := range []string{"primary_action", "secondary_action"} {
		if raw, exists := card[field]; exists && raw != nil {
			if err := validateAction(raw, field); err != nil {
				return err
			}
		}
	}
	if raw, exists := card["task"]; exists && raw != nil {
		if err := validateTask(raw); err != nil {
			return err
		}
	}
	if raw, exists := card["result"]; exists && raw != nil {
		if err := validateResult(raw); err != nil {
			return err
		}
	}
	if text(card["card_kind"]) == "task" {
		if _, ok := card["task"]; !ok {
			return fmt.Errorf("task card requires card.task")
		}
	}
	if text(card["card_kind"]) == "result" {
		if _, ok := card["result"]; !ok {
			return fmt.Errorf("result card requires card.result")
		}
	}
	return nil
}

func validateAction(value interface{}, field string) error {
	action, ok := value.(map[string]interface{})
	if !ok {
		return fmt.Errorf("card.%s must be a JSON object", field)
	}
	actionType := text(action["action_type"])
	if actionType == "" || text(action["label"]) == "" {
		return fmt.Errorf("card.%s requires action_type and label", field)
	}
	if _, ok := actionTypes[actionType]; !ok {
		return fmt.Errorf("unsupported card.%s.action_type: %s", field, actionType)
	}
	return nil
}

func validateTask(value interface{}) error {
	task, ok := value.(map[string]interface{})
	if !ok {
		return fmt.Errorf("card.task must be a JSON object")
	}
	if text(task["task_id"]) == "" {
		return fmt.Errorf("card.task.task_id is required")
	}
	status := text(task["status"])
	if status == "" {
		status = "active"
	}
	if _, ok := map[string]struct{}{"active": {}, "failed": {}, "cancelled": {}, "completed": {}}[status]; !ok {
		return fmt.Errorf("unsupported card.task.status: %s", status)
	}
	if progress, ok := number(task["progress_percent"]); ok && (progress < 0 || progress > 100) {
		return fmt.Errorf("card.task.progress_percent must be between 0 and 100")
	}
	return nil
}

func validateResult(value interface{}) error {
	result, ok := value.(map[string]interface{})
	if !ok {
		return fmt.Errorf("card.result must be a JSON object")
	}
	if text(result["result_id"]) == "" && text(result["content_id"]) == "" {
		return fmt.Errorf("card.result requires result_id or content_id")
	}
	return nil
}

func array(value interface{}) ([]interface{}, error) {
	if value == nil {
		return []interface{}{}, nil
	}
	items, ok := value.([]interface{})
	if !ok {
		return nil, fmt.Errorf("not an array")
	}
	return items, nil
}

func number(value interface{}) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case json.Number:
		parsed, err := typed.Float64()
		return parsed, err == nil
	default:
		return 0, false
	}
}

func text(value interface{}) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
