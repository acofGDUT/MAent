package hook

import (
	"strings"
	"testing"
)

func TestIsProbePath(t *testing.T) {
	for _, path := range []string{"/health", "/ready", "/version", "/health/", "/ready?ok=1"} {
		if !IsProbePath(path) {
			t.Fatalf("expected probe path %q", path)
		}
	}
	if IsProbePath("/api/mojing/chat/sessions/chat_session_abc/send") {
		t.Fatal("chat send must not be treated as a probe")
	}
}

func TestIsNoisyAccessPath(t *testing.T) {
	if !IsNoisyAccessPath("GET", "/media/assets/e559355d-d389-4403-967f-e59053e0f155") {
		t.Fatal("media redirect should be skipped")
	}
	if !IsNoisyAccessPath("OPTIONS", "/vendor/mojing/firmware/releases") {
		t.Fatal("CORS preflight should be skipped")
	}
	if IsNoisyAccessPath("POST", "/internal/devices/a8279cee/rtc/credential") {
		t.Fatal("rtc credential must stay")
	}
}

func TestIsProbeAccessLogContent(t *testing.T) {
	line := `200 "GET http 10.0.0.1 /health HTTP/1.1" 0.001, 10.0.0.2, "kube-probe/1.28",`
	if !IsProbeAccessLogContent(line) {
		t.Fatalf("health access log should be skipped: %s", line)
	}
	media := `{a2b633a06de9cf180a88dd0d7da89dd8} 302 "GET https hotgo.onrunlab.com /media/assets/e559355d-d389-4403-967f-e59053e0f155 HTTP/1.1" 0.001, 14.146.38.146, "https://servicewechat.com/wx9ced67130bc502e6/devtools/page-frame.html", "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.0 Mobile/15E148 Safari/604.1 wechatdevtools"`
	if !IsProbeAccessLogContent(media) {
		t.Fatalf("media redirect should be skipped: %s", media)
	}
	chat := `{abc} 200 "POST https hotgo.onrunlab.com /api/mojing/chat/sessions/chat_session_abc/send HTTP/1.1" 3.400, 1.2.3.4, "Mozilla", "Mozilla"`
	if IsProbeAccessLogContent(chat) {
		t.Fatalf("chat access log must not be skipped: %s", chat)
	}
}

func TestCompactAccessLogStripsRefererAndUA(t *testing.T) {
	line := `{72889089dce9cf18da89dd0d5a38b4d1} 200 "POST https hotgo.onrunlab.com /internal/devices/a8279cee-cf03-48fb-9ffd-4ec06aa76cae/rtc/credential HTTP/1.1" 0.253, 14.146.38.146, "", "Hi3516CV610-RtcConversation/1.0"`
	got, ok := CompactAccessLog(line)
	if !ok {
		t.Fatal("should parse access log")
	}
	want := `POST /internal/devices/a8279cee-cf03-48fb-9ffd-4ec06aa76cae/rtc/credential 200 耗时253ms 14.146.38.146`
	if got != want {
		t.Fatalf("compact = %q, want %q", got, want)
	}
	if strings.Contains(got, "{") || strings.Contains(got, "Hi3516") || strings.Contains(got, "Mozilla") {
		t.Fatalf("ua or ctx id leaked: %q", got)
	}
	vendor := `{9608c3b395e9cf18b088dd0d8764a15b} 400 "GET https hotgo.onrunlab.com /vendor/mojing/firmware/releases?hardware_model=mojing_mirror_v1 HTTP/1.1" 0.000, 14.146.38.146, "", "curl/8.18.0"`
	got, ok = CompactAccessLog(vendor)
	if !ok || strings.Contains(got, "curl") || strings.Contains(got, "hardware_model") || strings.Contains(got, "{") {
		t.Fatalf("vendor compact = %q", got)
	}
	if got != "GET /vendor/mojing/firmware/releases 400 耗时0ms 14.146.38.146" {
		t.Fatalf("vendor compact = %q", got)
	}
}
