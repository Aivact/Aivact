package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestOperatorLifecycle(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "db")
	db, e := sql.Open("sqlite", p)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(`CREATE TABLE records(id TEXT NOT NULL PRIMARY KEY,revision INTEGER NOT NULL,value TEXT NOT NULL);INSERT INTO records VALUES('one',0,'before')`); e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(dir, "request.json")
	if e = os.WriteFile(file, []byte(`{"table":"records","key":"id","id":"one","version":"revision","changes":{"value":"after"}}`), 0600); e != nil {
		t.Fatal(e)
	}
	call := func(want int, args ...string) map[string]any {
		t.Helper()
		var out, errout bytes.Buffer
		code := run(append([]string{"--database", p}, args...), &out, &errout)
		if code != want {
			t.Fatalf("code %d output %s %s", code, out.String(), errout.String())
		}
		m := map[string]any{}
		if want == 0 && out.Len() > 0 {
			_ = json.Unmarshal(out.Bytes(), &m)
		}
		return m
	}
	id := call(0, "--request", file, "approve")["approval_id"].(string)
	call(0, "execute", id)
	call(2, "execute", id)
	if call(0, "status", id)["state"] != "consumed" {
		t.Fatal("wrong state")
	}
	id = call(0, "--request", file, "approve")["approval_id"].(string)
	call(0, "revoke", id)
	call(2, "execute", id)
	id = call(0, "--request", file, "approve")["approval_id"].(string)
	call(0, "invalidate")
	call(2, "execute", id)
	for _, body := range []string{
		`{"operation":"insert","table":"records","key":"id","id":"two","version":"revision","changes":{"value":"new"}}`,
		`{"operation":"rename","table":"records","key":"id","id":"two","new_id":"three","version":"revision"}`,
		`{"operation":"delete","table":"records","key":"id","id":"three","version":"revision"}`,
	} {
		if e := os.WriteFile(file, []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
		id := call(0, "--request", file, "approve")["approval_id"].(string)
		call(0, "execute", id)
		call(2, "execute", id)
	}

	call(0, "events")
	call(2, "--listen", "0.0.0.0:8082", "serve")
}
func TestRequestRejectsAmbiguousJSON(t *testing.T) {
	for _, body := range []string{`{"table":"one","table":"two"}`, `{"sql":"DELETE FROM records"}`, `{} {}`, `{"table":"records","key":"id","id":"one","version":"revision","changes":{"value":null}}`} {
		p := filepath.Join(t.TempDir(), "request.json")
		if e := os.WriteFile(p, []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := loadRequest(p); e == nil {
			t.Fatal("ambiguous request accepted")
		}
	}
}
