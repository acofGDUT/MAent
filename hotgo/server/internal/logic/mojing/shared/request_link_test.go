package shared

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/os/gctx"
)

func TestRequestLinkLineUsesDashesForMissingFields(t *testing.T) {
	line := RequestLink{}.Line(0, "网关已收到请求")
	want := "[TraceId:-] [UserId:-] - - - 耗时0ms - 网关已收到请求"
	if line != want {
		t.Fatalf("line = %q, want %q", line, want)
	}
}

func TestRequestLinkLineMatchesAccessLogShape(t *testing.T) {
	line := RequestLink{
		TraceID: "a1b2c3",
		UserID:  "3f2a9c1e-user",
		IP:      "1.2.3.4",
		Method:  "POST",
		Path:    "/api/mojing/chat/sessions/chat_session_abc/send",
	}.Line(3400, "网关本轮结束")
	if !strings.Contains(line, "[TraceId:a1b2c3] [UserId:3f2a9c1e-user]") {
		t.Fatalf("ids = %q", line)
	}
	if strings.Contains(line, "[SessionId:") {
		t.Fatalf("session id leaked into log: %q", line)
	}
	if !strings.Contains(line, "1.2.3.4 POST /api/mojing/chat/sessions/chat_session_abc/send 耗时3400ms - 网关本轮结束") {
		t.Fatalf("access = %q", line)
	}
}

func TestResolveTraceIDPrefersHeaderThenCtxId(t *testing.T) {
	if got := ResolveTraceID("  header-1 ", context.Background()); got != "header-1" {
		t.Fatalf("header = %q", got)
	}
	ctx := gctx.New()
	got := ResolveTraceID("", ctx)
	if got == "" || got != gctx.CtxId(ctx) {
		t.Fatalf("generated = %q", got)
	}
}

func TestDeviceMainSessionID(t *testing.T) {
	if got := DeviceMainSessionID("dev-1"); got != "main:dev-1" {
		t.Fatalf("wrap = %q", got)
	}
	if got := DeviceMainSessionID("main:dev-1"); got != "main:dev-1" {
		t.Fatalf("keep = %q", got)
	}
	if got := DeviceMainSessionID(" "); got != "" {
		t.Fatalf("empty = %q", got)
	}
}

func TestRequestLinkElapsedMSFromStart(t *testing.T) {
	link := RequestLink{StartedAt: time.Now().Add(-40 * time.Millisecond)}
	if ms := link.ElapsedMS(); ms < 30 {
		t.Fatalf("elapsed = %d", ms)
	}
}

func TestRequestLinkOutcomeLines(t *testing.T) {
	link := RequestLink{TraceID: "t1", UserID: "u1"}
	if got := link.Line(12, "网关转给Agent失败(AGENT_INGRESS_BAD_STATUS:502)"); !strings.Contains(got, "失败(AGENT_INGRESS_BAD_STATUS:502)") {
		t.Fatalf("bad status = %q", got)
	}
	if got := link.Line(8, "网关本轮失败(MEDIA_FORBIDDEN)"); !strings.Contains(got, "网关本轮失败(MEDIA_FORBIDDEN)") {
		t.Fatalf("turn fail = %q", got)
	}
	if got := link.Line(3, "网关本轮被打断"); !strings.Contains(got, "网关本轮被打断") || strings.Contains(got, "本轮结束") {
		t.Fatalf("interrupt = %q", got)
	}
	if got := link.Line(5, "网关客户端断开"); !strings.Contains(got, "网关客户端断开") {
		t.Fatalf("client gone = %q", got)
	}
}

func TestIsInterrupted(t *testing.T) {
	if !IsInterrupted(context.Background(), context.Canceled) {
		t.Fatal("canceled error should count as interrupted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !IsInterrupted(ctx, errors.New("do failed")) {
		t.Fatal("canceled context should count as interrupted")
	}
	if IsInterrupted(context.Background(), errors.New("do failed")) {
		t.Fatal("plain error should not count as interrupted")
	}
}

func TestShortCode(t *testing.T) {
	if got := ShortCode(Fail(gcode.CodeNotAuthorized, "MEDIA_FORBIDDEN"), "MEDIA_ASSET"); got != "MEDIA_FORBIDDEN" {
		t.Fatalf("fail code = %q", got)
	}
	if got := ShortCode(errors.New("dial tcp timeout"), "AGENT_INGRESS_UNREACHABLE"); got != "AGENT_INGRESS_UNREACHABLE" {
		t.Fatalf("fallback = %q", got)
	}
}

func TestIsExpectedClientError(t *testing.T) {
	if !IsExpectedClientError(Fail(gcode.CodeNotAuthorized, "VENDOR_TOKEN_REQUIRED")) {
		t.Fatal("vendor token should be a client fault")
	}
	if IsExpectedClientError(errors.New("dial tcp timeout")) {
		t.Fatal("network error should not be a client fault")
	}
}
