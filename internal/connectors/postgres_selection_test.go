package connectors

import (
	"context"
	"github.com/jackc/pgx/v5"
	"os"
	"strings"
	"testing"
)

func TestPostgresQuerySelection(t *testing.T) {
	dsn := os.Getenv("AIVACT_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires isolated PostgreSQL fixture")
	}
	ctx := context.Background()
	db, e := pgx.Connect(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close(ctx)
	_, e = db.Exec(ctx, `CREATE TABLE aivact_selected_records(id TEXT PRIMARY KEY,value TEXT); INSERT INTO aivact_selected_records SELECT 'P'||n,'before' FROM generate_series(1,10001) n;CREATE INDEX aivact_selected_id ON aivact_selected_records(id COLLATE "C");ANALYZE aivact_selected_records`)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Exec(ctx, "DROP TABLE aivact_selected_records")
	hostile := `x') OR 1=1 --`
	if _, e = db.Exec(ctx, "INSERT INTO aivact_selected_records VALUES($1,$2)", hostile, "literal"); e != nil {
		t.Fatal(e)
	}
	s := Source{"kind": "postgres", "dsn_env": "AIVACT_TEST_POSTGRES_DSN", "table": "aivact_selected_records", "columns": []any{"id", "value"}, "selection": map[string]any{"key": "id", "values": []any{"P1", hostile}}}
	if _, e = Read(ctx, t.TempDir(), s); e != ErrLimit {
		t.Fatal("legacy read did not reject oversize", e)
	}
	s["selection_read"] = "query"
	rows, e := Read(ctx, t.TempDir(), s)
	if e != nil || len(rows) != 2 {
		t.Fatal(rows, e)
	}
	q, cols, e := query(s)
	if e != nil {
		t.Fatal(e)
	}
	q, args, e := postgresSelectionQuery(q, cols, s)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := db.Query(ctx, "EXPLAIN "+q, args...)
	if e != nil {
		t.Fatal(e)
	}
	var lines strings.Builder
	for plan.Next() {
		var line string
		if e = plan.Scan(&line); e != nil {
			t.Fatal(e)
		}
		lines.WriteString(line)
	}
	e = plan.Err()
	plan.Close()
	if e != nil || !strings.Contains(lines.String(), "aivact_selected_id") {
		t.Fatal(lines.String(), e)
	}
	s["selection"] = map[string]any{"key": "id", "values": []any{"absent"}}
	rows, e = ReadRecords(ctx, t.TempDir(), s)
	if e != nil || len(rows) != 0 {
		t.Fatal(rows, e)
	}
}
