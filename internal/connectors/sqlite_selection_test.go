package connectors

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestSQLiteQuerySelectionLargeSource(t *testing.T) {
	root := t.TempDir()
	db, e := sql.Open("sqlite", filepath.Join(root, "data.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	_, e = db.Exec(`CREATE TABLE records(id TEXT PRIMARY KEY, value TEXT); WITH RECURSIVE n(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM n WHERE x<10001) INSERT INTO records SELECT 'P'||x,'before' FROM n;`)
	if e != nil {
		t.Fatal(e)
	}
	hostile := `x') OR 1=1 --`
	if _, e = db.Exec(`INSERT INTO records VALUES (?,?)`, hostile, "literal"); e != nil {
		t.Fatal(e)
	}
	s := Source{"kind": "sqlite", "path": "data.db", "table": "records", "columns": []any{"id", "value"}, "selection": map[string]any{"key": "id", "values": []any{"P1", hostile}}}
	if _, e = Read(context.Background(), root, s); e != ErrLimit {
		t.Fatalf("legacy oversized source: %v", e)
	}
	s["selection_read"] = "query"
	rows, e := Read(context.Background(), root, s)
	if e != nil || len(rows) != 2 {
		t.Fatalf("targeted read: %v %v", rows, e)
	}
	q, cols, e := query(s)
	if e != nil {
		t.Fatal(e)
	}
	q, args, e := sqliteSelectionQuery(q, cols, s)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := db.Query("EXPLAIN QUERY PLAN "+q, args...)
	if e != nil {
		t.Fatal(e)
	}
	defer plan.Close()
	indexed := false
	for plan.Next() {
		var a, b, c int
		var detail string
		if e = plan.Scan(&a, &b, &c, &detail); e != nil {
			t.Fatal(e)
		}
		if strings.Contains(detail, "SEARCH") && strings.Contains(detail, "INDEX") {
			indexed = true
		}
	}
	if !indexed {
		t.Fatal("query did not use identity index")
	}
	// A missing selected identity is an empty observation, not a fabricated row.
	s["selection"] = map[string]any{"key": "id", "values": []any{"missing"}}
	rows, e = ReadRecords(context.Background(), root, s)
	if e != nil || len(rows) != 0 {
		t.Fatalf("absence: %v %v", rows, e)
	}
}

func TestSQLiteQuerySelectionRejectsAmbiguousMatches(t *testing.T) {
	root := t.TempDir()
	db, e := sql.Open("sqlite", filepath.Join(root, "data.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(`CREATE TABLE records(id TEXT, value TEXT); INSERT INTO records VALUES ('P1','a'),('P1','b')`); e != nil {
		t.Fatal(e)
	}
	s := Source{"kind": "sqlite", "path": "data.db", "table": "records", "columns": []any{"id", "value"}, "selection_read": "query", "selection": map[string]any{"key": "id", "values": []any{"P1"}}}
	if _, e = ReadRecords(context.Background(), root, s); e == nil {
		t.Fatal("duplicate identity accepted")
	}
	s["selection"] = map[string]any{"key": `id" OR 1=1 --`, "values": []any{"P1"}}
	if _, e = ReadRecords(context.Background(), root, s); e == nil {
		t.Fatal("unsafe identifier accepted")
	}
}
