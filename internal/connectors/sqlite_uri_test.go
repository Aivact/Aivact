package connectors

import (
	"context"
	"database/sql"
	"net/url"
	"path/filepath"
	"testing"
)

func TestSQLiteURIWindowsDriveIsNotAuthority(t *testing.T) {
	for _, path := range []string{"C:/Users/runner/data.db", "D:/space and #hash/price%25.db"} {
		u, err := url.Parse(sqliteFileURI(path))
		if err != nil {
			t.Fatal(err)
		}
		if u.Host != "" || u.Path != "/"+path || u.Query().Get("mode") != "ro" || u.Fragment != "" {
			t.Fatalf("unsafe file URI: %s", u)
		}
	}
}

func TestSQLiteEscapedFilenameReadOnly(t *testing.T) {
	root := t.TempDir()
	name := "price #100%.db"
	path := filepath.Join(root, name)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("CREATE TABLE items(id TEXT); INSERT INTO items VALUES ('one')"); err != nil {
		t.Fatal(err)
	}
	rows, err := Read(context.Background(), root, Source{"kind": "sqlite", "path": name, "table": "items", "columns": []any{"id"}})
	if err != nil || len(rows) != 1 {
		t.Fatalf("read failed: %v", err)
	}
	reader, err := sql.Open("sqlite", sqliteFileURI(path))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if _, err = reader.Exec("DELETE FROM items"); err == nil {
		t.Fatal("read-only URI permitted a write")
	}
}
