package task

import (
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

func TestTaskModelExposesResultIdentity(t *testing.T) {
	record := gdb.Record{
		"task_id":           gvar.New("task-1"),
		"task_type":         gvar.New("skin_diary"),
		"status":            gvar.New("completed"),
		"content_id":        gvar.New("33"),
		"render_view_id":    gvar.New("46"),
		"retryable":         gvar.New(false),
		"status_changed_at": gvar.New("2026-07-13T00:00:00Z"),
		"created_at":        gvar.New("2026-07-13T00:00:00Z"),
		"updated_at":        gvar.New("2026-07-13T00:00:00Z"),
	}

	model := taskModel(record)
	if model.ContentID != "33" || model.RenderViewID != "46" {
		t.Fatalf("result identity = content:%q render:%q", model.ContentID, model.RenderViewID)
	}
}
