package chat

import (
	"testing"

	"github.com/gogf/gf/v2/frame/g"
)

func TestHistoryMessagesNewestFirst(t *testing.T) {
	ascending := []g.Map{
		{"message_seq": int64(1), "content": "oldest"},
		{"message_seq": int64(2), "content": "middle"},
		{"message_seq": int64(3), "content": "newest"},
	}

	got := historyMessagesNewestFirst(ascending)
	if got[0]["content"] != "newest" || got[1]["content"] != "middle" || got[2]["content"] != "oldest" {
		t.Fatalf("history order = %#v", got)
	}
	if ascending[0]["content"] != "oldest" {
		t.Fatalf("history projection mutated sync order: %#v", ascending)
	}
}

func TestChatSessionTypeFromCode(t *testing.T) {
	tests := map[int]string{
		0: "app_chat",
		1: "hardware_dialogue",
		2: "deep_report",
		3: "skin_diary",
		9: "app_chat",
	}
	for code, want := range tests {
		if got := chatSessionTypeFromCode(code); got != want {
			t.Fatalf("chatSessionTypeFromCode(%d) = %q, want %q", code, got, want)
		}
	}
}
