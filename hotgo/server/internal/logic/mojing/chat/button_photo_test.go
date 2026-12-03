package chat

import (
	"strings"
	"testing"

	"hotgo/internal/service"
)

func TestShouldStartButtonPhotoAgentTurn(t *testing.T) {
	if !shouldStartButtonPhotoAgentTurn("internal") {
		t.Fatal("internal capture should start an agent turn")
	}
	if shouldStartButtonPhotoAgentTurn("agent") {
		t.Fatal("agent capture must not start a second agent turn")
	}
	if shouldStartButtonPhotoAgentTurn("miniapp") {
		t.Fatal("miniapp capture must not start a hardware button turn")
	}
}

func TestBeginButtonPhotoAgentTurnRejectsOverlap(t *testing.T) {
	deviceID := "device-inflight-test"
	endButtonPhotoAgentTurn(deviceID)
	if !beginButtonPhotoAgentTurn(deviceID) {
		t.Fatal("first turn should start")
	}
	if beginButtonPhotoAgentTurn(deviceID) {
		t.Fatal("overlapping turn for the same device must be skipped")
	}
	endButtonPhotoAgentTurn(deviceID)
	if !beginButtonPhotoAgentTurn(deviceID) {
		t.Fatal("turn should start again after the previous one finished")
	}
	endButtonPhotoAgentTurn(deviceID)
}

func TestButtonPhotoIngressRequestUsesHardwareSession(t *testing.T) {
	req := buttonPhotoIngressRequest(service.MojingCommandRecord{
		CommandID:  "cmd_button_1",
		DeviceID:   "a8279cee-cf03-48fb-9ffd-4ec06aa76cae",
		DeviceCode: "MJ76EAF211",
		UserID:     "c3ea4a63-df2c-416c-ac1f-12c8571a3efa",
		Source:     "internal",
	}, "https://hotgo-test.example/media/captures/cmd_button_1")

	payload := buildAgentIngressPayload(req)
	if payload["source"] != "device" || payload["prompt_surface"] != "device" {
		t.Fatalf("surface payload = %#v", payload)
	}
	if payload["capture_photo_enabled"] != false {
		t.Fatalf("capture_photo_enabled = %#v", payload["capture_photo_enabled"])
	}
	sessionID := "main:a8279cee-cf03-48fb-9ffd-4ec06aa76cae"
	if payload["session_id"] != sessionID || payload["origin_session_id"] != sessionID {
		t.Fatalf("session payload = %#v", payload)
	}
	if payload["upstream_trace_id"] != "cmd_button_1" {
		t.Fatalf("trace payload = %#v", payload)
	}
	if payload["message_id"] != "cmd_button_1" {
		t.Fatalf("message_id = %#v", payload["message_id"])
	}
	if payload["device_id"] != "a8279cee-cf03-48fb-9ffd-4ec06aa76cae" {
		t.Fatalf("device_id = %#v", payload["device_id"])
	}
	media := payload["media"].([]string)
	if len(media) != 1 || media[0] != "https://hotgo-test.example/media/captures/cmd_button_1" {
		t.Fatalf("media = %#v", media)
	}
}

func TestButtonPhotoSkipLineUsesTraceAndUser(t *testing.T) {
	rec := service.MojingCommandRecord{CommandID: "cmd-skip-1", UserID: "user-1"}
	line := buttonPhotoRequestLink(rec).Line(0, "网关跳过按键拍照(PHOTO_IN_FLIGHT)")
	if !strings.Contains(line, "[TraceId:cmd-skip-1] [UserId:user-1] - - - 耗时0ms - 网关跳过按键拍照(PHOTO_IN_FLIGHT)") {
		t.Fatalf("in flight = %q", line)
	}
	missing := buttonPhotoRequestLink(rec).Line(0, "网关跳过按键拍照(PHOTO_MISSING)")
	if !strings.Contains(missing, "PHOTO_MISSING") || strings.Contains(missing, "[SessionId:") {
		t.Fatalf("missing = %q", missing)
	}
}


