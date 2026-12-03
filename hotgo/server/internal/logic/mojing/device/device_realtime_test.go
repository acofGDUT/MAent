package device

import (
	"testing"

	"github.com/gogf/gf/v2/frame/g"
)

func TestCommandRealtimeDataCarriesSuccessfulResultWithoutSensitiveValues(t *testing.T) {
	data := commandRealtimeData("ack_changed", g.Map{
		"command_id": "cmd-success",
		"device_id":  "device-1",
		"command":    "volume_set",
		"status":     "ack_success",
		"response": g.Map{
			"message": "volume_set_completed",
			"result": g.Map{
				"current_volume": 35,
				"device_token":   "must-not-leak",
				"upload_url":     "https://tos.example/photo.jpg?signature=secret",
			},
		},
		"updated_at": "2026-07-11T00:00:00Z",
	})

	result := g.NewVar(data["result"]).Map()
	if data["command_id"] != "cmd-success" || data["status"] != "ack_success" || result["current_volume"] != 35 {
		t.Fatalf("data = %#v", data)
	}
	if result["device_token"] != "[REDACTED]" || result["upload_url"] != "https://tos.example/photo.jpg?redacted=1" {
		t.Fatalf("sensitive result was not redacted: %#v", result)
	}
	if _, exists := data["mqtt_topic"]; exists {
		t.Fatalf("realtime data contains mqtt_topic: %#v", data)
	}
}

func TestCommandRealtimeDataDoesNotApplyFailedResult(t *testing.T) {
	data := commandRealtimeData("ack_changed", g.Map{
		"command_id":    "cmd-failed",
		"device_id":     "device-1",
		"command":       "volume_set",
		"status":        "ack_failed",
		"error_code":    "DEVICE_COMMAND_ACK_FAILED",
		"error_message": "simulated failure",
		"response": g.Map{
			"result": g.Map{"current_volume": 99},
		},
	})

	if len(g.NewVar(data["result"]).Map()) != 0 {
		t.Fatalf("failed realtime event exposes an executable result: %#v", data)
	}
	if data["error_code"] != "DEVICE_COMMAND_ACK_FAILED" || data["error_message"] != "simulated failure" {
		t.Fatalf("failed realtime event misses error: %#v", data)
	}
}

func TestCommandRealtimeDataCarriesTimeoutAsTerminalResult(t *testing.T) {
	data := commandRealtimeData("timeout", g.Map{
		"command_id":    "cmd-timeout",
		"device_id":     "device-1",
		"command":       "volume_set",
		"status":        "timeout",
		"error_code":    "DEVICE_COMMAND_TIMEOUT",
		"error_message": "command timed out",
	})

	if data["status"] != "timeout" || data["error_code"] != "DEVICE_COMMAND_TIMEOUT" {
		t.Fatalf("timeout realtime event = %#v", data)
	}
}

func TestLateAndDuplicateCommandResponsesAreNotRepublished(t *testing.T) {
	if shouldPublishCommandResponse(g.Map{"late": true, "status": "timeout"}) {
		t.Fatal("late response must not be republished")
	}
	if shouldPublishCommandResponse(g.Map{"duplicate": true, "status": "ack_success"}) {
		t.Fatal("duplicate response must not be republished")
	}
	if !shouldPublishCommandResponse(g.Map{"status": "ack_success"}) {
		t.Fatal("new terminal response should be published")
	}
}
