package chat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBuildAgentIngressPayloadUsesUnifiedMojingSSEContract(t *testing.T) {
	payload := buildAgentIngressPayload(agentIngressRequest{
		TenantKey:       "user-1",
		SessionID:       "chat-session-1",
		OriginSessionID: "chat-session-1",
		Message:         "看看这份报告",
		MessageID:       "chat-message-1",
		Media:           []string{"https://cdn.example/a.jpg", "https://cdn.example/a.jpg"},
		ReportID:        "report-1",
		CapturePhoto:    true,
		TraceID:         "trace-1",
	})

	if payload["source"] != "app" {
		t.Fatalf("source = %#v", payload["source"])
	}
	if payload["message_type"] != "user_message" {
		t.Fatalf("message_type = %#v", payload["message_type"])
	}
	if payload["tenant_key"] != "user-1" || payload["session_id"] != "chat-session-1" {
		t.Fatalf("identity payload = %#v", payload)
	}
	delivery := payload["delivery"].(map[string]interface{})
	if delivery["mode"] != "sse" || delivery["format"] != "mojing" {
		t.Fatalf("delivery = %#v", delivery)
	}
	media := payload["media"].([]string)
	if len(media) != 1 || media[0] != "https://cdn.example/a.jpg" {
		t.Fatalf("media = %#v", media)
	}
	if payload["report_id"] != "report-1" {
		t.Fatalf("report_id = %#v", payload["report_id"])
	}
}

func TestBuildAgentIngressPayloadDeviceButtonPhoto(t *testing.T) {
	payload := buildAgentIngressPayload(agentIngressRequest{
		TenantKey:       "user-1",
		SessionID:       "main:device-1",
		OriginSessionID: "main:device-1",
		Message:         "用户按了拍照键，照片已拍好，请基于这张图分析。",
		MessageID:       "cmd-button-1",
		Media:           []string{"https://hotgo-test.example/media/captures/cmd-button-1"},
		CapturePhoto:    false,
		Source:          "device",
		DeviceID:        "device-1",
		DeviceCode:      "MJ76EAF211",
		TraceID:         "cmd-button-1",
	})

	if payload["source"] != "device" {
		t.Fatalf("source = %#v", payload["source"])
	}
	if payload["prompt_surface"] != "device" {
		t.Fatalf("prompt_surface = %#v", payload["prompt_surface"])
	}
	if payload["capture_photo_enabled"] != false {
		t.Fatalf("capture_photo_enabled = %#v", payload["capture_photo_enabled"])
	}
	if payload["device_id"] != "device-1" || payload["device_code"] != "MJ76EAF211" {
		t.Fatalf("device payload = %#v", payload)
	}
	if payload["session_id"] != "main:device-1" || payload["session_key"] != "main:device-1" {
		t.Fatalf("session payload = %#v", payload)
	}
	media := payload["media"].([]string)
	if len(media) != 1 || media[0] != "https://hotgo-test.example/media/captures/cmd-button-1" {
		t.Fatalf("media = %#v", media)
	}
}

func TestAgentIngressClientStreamsMojingSSEAndCollectsAssistantText(t *testing.T) {
	var received map[string]interface{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/agent/ingress" {
			http.NotFound(w, r)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("Decode request body error = %v", err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"type\":\"chunk\",\"node\":\"first_token_llm\",\"data\":{\"text\":\"你好呀。\",\"source\":\"first_token_llm\"}}\n\n"))
		_, _ = w.Write([]byte("data: {\"type\":\"chunk\",\"node\":\"expert\",\"data\":{\"text\":\"\\n我是魔镜精灵\",\"source\":\"main_agent\"}}\n\n"))
		_, _ = w.Write([]byte("data: {\"type\":\"done\",\"node\":null,\"data\":{\"current_state\":\"expert\"}}\n\n"))
	}))
	defer upstream.Close()

	client := newAgentIngressClient(upstream.URL, upstream.Client())
	var streamed string
	result, err := client.stream(context.Background(), agentIngressRequest{
		TenantKey: "user-1",
		SessionID: "chat-session-1",
		Message:   "你好",
		MessageID: "chat-message-1",
	}, func(chunk []byte) error {
		streamed += string(chunk)
		return nil
	})
	if err != nil {
		t.Fatalf("stream() error = %v", err)
	}
	if received["message_type"] != "user_message" {
		t.Fatalf("received payload = %#v", received)
	}
	if result.AssistantText != "你好呀。[BREAK]\n我是魔镜精灵" {
		t.Fatalf("AssistantText = %q", result.AssistantText)
	}
	if !strings.Contains(streamed, `"text":"[BREAK]"`) {
		t.Fatalf("streamed SSE missing bubble boundary: %s", streamed)
	}
	if !strings.Contains(streamed, `"type":"done"`) {
		t.Fatalf("streamed SSE missing done event: %s", streamed)
	}
}

func TestAgentIngressRequestLinkSkipsStartForwardForButtonPhoto(t *testing.T) {
	req := agentIngressRequest{
		TenantKey:        "user-1",
		SessionID:        "main:device-1",
		TraceID:          "cmd-button-1",
		SkipStartForward: true,
	}
	link := req.requestLink()
	if link.Method != "" || link.Path != "" {
		t.Fatalf("button photo must not invent method/path: %#v", link)
	}
	line := link.Line(0, "网关照片已就绪开始转给Agent")
	if !strings.Contains(line, "[TraceId:cmd-button-1] [UserId:user-1] - - - 耗时0ms - 网关照片已就绪开始转给Agent") {
		t.Fatalf("line = %q", line)
	}
	if strings.Contains(line, "[SessionId:") {
		t.Fatalf("session id leaked into log: %q", line)
	}
}

func TestAgentIngressBadStatusIncludesStatusCode(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer upstream.Close()

	_, err := newAgentIngressClient(upstream.URL, upstream.Client()).stream(context.Background(), agentIngressRequest{
		TenantKey: "user-1",
		TraceID:   "trace-502",
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("error = %v", err)
	}
	line := agentIngressRequest{TenantKey: "user-1", TraceID: "trace-502"}.requestLink().Line(0, "网关转给Agent失败(AGENT_INGRESS_BAD_STATUS:502)")
	if !strings.Contains(line, "AGENT_INGRESS_BAD_STATUS:502") {
		t.Fatalf("line = %q", line)
	}
}

func TestAgentIngressWriteErrorIsClientGone(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"type\":\"chunk\",\"node\":\"expert\",\"data\":{\"text\":\"hi\"}}\n\n"))
	}))
	defer upstream.Close()

	_, err := newAgentIngressClient(upstream.URL, upstream.Client()).stream(context.Background(), agentIngressRequest{
		TenantKey: "user-1",
		TraceID:   "trace-write",
	}, func(chunk []byte) error {
		return errors.New("broken pipe")
	})
	if err == nil {
		t.Fatal("expected write error")
	}
}

func TestAgentIngressCanceledContextIsInterrupted(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"type\":\"done\"}\n\n"))
	}))
	defer upstream.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := newAgentIngressClient(upstream.URL, upstream.Client()).stream(ctx, agentIngressRequest{
		TenantKey: "user-1",
		TraceID:   "trace-cancel",
	}, nil)
	if err == nil {
		t.Fatal("expected canceled error")
	}
}
