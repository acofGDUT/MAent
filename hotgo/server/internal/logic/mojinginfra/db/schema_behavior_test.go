package db

import (
	"strings"
	"testing"
)

func TestAppBehaviorSchemaMigratesExistingTable(t *testing.T) {
	statements := appBehaviorSchemaStatements()
	sql := strings.ToLower(strings.Join(statements, "\n"))
	for _, expected := range []string{
		"add column if not exists event_id",
		"add column if not exists user_id",
		"drop constraint if exists app_behavior_events_schema_version_check",
		"add constraint app_behavior_events_schema_version_check",
		"drop constraint if exists app_behavior_events_event_type_check",
		"add constraint app_behavior_events_event_type_check",
	} {
		if !strings.Contains(sql, expected) {
			t.Fatalf("behavior schema migration is missing %q", expected)
		}
	}

	addEventID := statementIndex(statements, "add column if not exists event_id text")
	markIncomplete := statementIndex(statements, "set deleted = true")
	backfill := statementIndex(statements, "set id = coalesce(id, gen_random_uuid())")
	setNotNull := statementIndex(statements, "alter column event_id set not null")
	if addEventID < 0 || markIncomplete < 0 || backfill < 0 || setNotNull < 0 {
		t.Fatalf("behavior schema migration is missing nullable add/backfill/not-null phases")
	}
	if strings.Contains(strings.ToLower(statements[addEventID]), "not null") {
		t.Fatal("event_id must be added nullable before legacy rows are backfilled")
	}
	if !(addEventID < markIncomplete && markIncomplete < backfill && backfill < setNotNull) {
		t.Fatalf("unsafe behavior migration order: add=%d mark=%d backfill=%d not-null=%d", addEventID, markIncomplete, backfill, setNotNull)
	}

	deduplicateIDs := statementIndex(statements, "with duplicate_ids as")
	rebuildPrimaryKey := statementIndex(statements, "do $migration$")
	if deduplicateIDs < 0 || rebuildPrimaryKey < 0 || deduplicateIDs >= rebuildPrimaryKey {
		t.Fatal("duplicate legacy ids must be isolated before rebuilding the id primary key")
	}
	if !strings.Contains(strings.ToLower(statements[deduplicateIDs]), "deleted = true") {
		t.Fatal("duplicate legacy ids must be excluded from analytics")
	}

	deduplicateEvents := statementIndex(statements, "with duplicate_event_ids as")
	if deduplicateEvents < 0 || !strings.Contains(strings.ToLower(statements[deduplicateEvents]), "deleted = true") {
		t.Fatal("duplicate legacy event ids must be excluded from analytics")
	}
}

func statementIndex(statements []string, fragment string) int {
	for i, statement := range statements {
		if strings.Contains(strings.ToLower(statement), fragment) {
			return i
		}
	}
	return -1
}
