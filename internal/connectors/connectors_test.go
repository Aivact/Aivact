package connectors

import (
	"context"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"github.com/jackc/pgx/v5/pgtype"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSQLite(t *testing.T) {
	d := t.TempDir()
	db, e := sql.Open("sqlite", filepath.Join(d, "data.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(`CREATE TABLE products(id TEXT, price REAL, name TEXT); INSERT INTO products VALUES ('P001', 12.5, 'First')`); e != nil {
		t.Fatal(e)
	}
	s := Source{"kind": "sqlite", "path": "data.db", "table": "products", "columns": []any{"id", "price", "name"}}
	rows, e := Read(context.Background(), d, s)
	if e != nil {
		t.Fatal(e)
	}
	if rows[0].(map[string]any)["price"] != json.Number("12.5") {
		t.Fatal(rows)
	}
	for _, tc := range []string{"missing_column", "injection", "missing_file", "blob", "empty_blob", "oversize", "rows"} {
		t.Run(tc, func(t *testing.T) {
			var e error
			c := Source{}
			for k, v := range s {
				c[k] = v
			}
			switch tc {
			case "missing_column":
				c["columns"] = []any{"id", "missing"}
			case "injection":
				c["table"] = "products; DROP TABLE products"
			case "missing_file":
				c["path"] = "absent.db"
			case "blob":
				_, e = db.Exec(`UPDATE products SET name=x'001122'`)
			case "empty_blob":
				_, e = db.Exec(`UPDATE products SET name=x''`)
			case "oversize":
				_, e = db.Exec(`UPDATE products SET name=zeroblob(5000001)`)
			case "rows":
				_, e = db.Exec(`DELETE FROM products; WITH RECURSIVE n(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM n WHERE x<10001) INSERT INTO products SELECT printf('P%d',x),1,'name' FROM n`)
			}
			if e != nil {
				t.Fatal(e)
			}
			if _, e = Read(context.Background(), d, c); e == nil {
				t.Fatal("unsafe observation accepted")
			}
		})
	}
	if _, e = os.Stat(filepath.Join(d, "absent.db")); !os.IsNotExist(e) {
		t.Fatal("readonly connector created db")
	}
	var count int
	if e = db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count); e != nil || count != 10001 {
		t.Fatal("table corrupted")
	}
}

func TestSQLiteStoredTypes(t *testing.T) {
	d := t.TempDir()
	db, e := sql.Open("sqlite", filepath.Join(d, "types.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	_, e = db.Exec(`CREATE TABLE items(id TEXT,d DATETIME,b BOOLEAN,r REAL,i INTEGER,n TEXT);INSERT INTO items VALUES ('A','2026-10-06 12:00:00.120000',1,1.0,9223372036854775807,NULL)`)
	if e != nil {
		t.Fatal(e)
	}
	rows, e := Read(context.Background(), d, Source{"kind": "sqlite", "path": "types.db", "table": "items", "columns": []any{"id", "d", "b", "r", "i", "n"}})
	if e != nil {
		t.Fatal(e)
	}
	row := rows[0].(map[string]any)
	if row["d"] != "2026-10-06 12:00:00.120000" || row["b"] != json.Number("1") || row["r"] != json.Number("1.0") || row["i"] != json.Number("9223372036854775807") || row["n"] != nil {
		t.Fatalf("changed stored representation: %#v", row)
	}
}

func TestPostgresTemporalFormat(t *testing.T) {
	timeValue := time.Date(2026, 10, 6, 12, 30, 0, 120000000, time.UTC)
	for _, tc := range []struct {
		oid  uint32
		want string
	}{{pgtype.DateOID, "2026-10-06"}, {pgtype.TimestampOID, "2026-10-06T12:30:00.120000"}, {pgtype.TimestamptzOID, "2026-10-06T12:30:00.120000+00:00"}} {
		if got := postgresTime(timeValue, tc.oid); got != tc.want {
			t.Fatalf("%s != %s", got, tc.want)
		}
	}
}

func TestHTTPBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name          string
		status        int
		content, body string
		header        string
	}{
		{"ok", 200, "application/json", `[{"id":"P001","n":1.0}]`, ""},
		{"duplicate", 200, "application/json", `[{"id":"P001","id":"P002"}]`, ""},
		{"nan", 200, "application/json", `[{"id":"P001","n":NaN}]`, ""},
		{"overflow", 200, "application/json", `[{"id":"P001","n":1e9999}]`, ""},
		{"nonobject", 200, "application/json", `["P001"]`, ""},
		{"wrapper", 200, "application/json", `{"rows":[]}`, ""},
		{"empty", 200, "application/json", `[]`, ""},
		{"bad_json", 200, "application/json", `[{`, ""},
		{"content_type", 200, "text/plain", `[{"id":"P001"}]`, ""},
		{"link", 200, "application/json", `[{"id":"P001"}]`, "Link"},
		{"range", 200, "application/json", `[{"id":"P001"}]`, "Content-Range"},
		{"created", 201, "application/json", `[{"id":"P001"}]`, ""},
		{"partial", 206, "application/json", `[{"id":"P001"}]`, ""},
		{"redirect", 302, "application/json", `[{"id":"P001"}]`, "Location"},
		{"auth", 401, "application/json", `[{"id":"P001"}]`, ""},
		{"server", 500, "application/json", `[{"id":"P001"}]`, ""},
		{"oversize", 200, "application/json", `[{"id":"` + strings.Repeat("x", MaxBytes) + `"}]`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				if r.Header.Get("Authorization") != "Bearer synthetic-token" {
					t.Error("missing token")
				}
				w.Header().Set("Content-Type", tc.content)
				if tc.header != "" {
					w.Header().Set(tc.header, "/other")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer srv.Close()
			t.Setenv("AIVACT_TEST_TOKEN", "synthetic-token")
			t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
			s := Source{"kind": "http", "url": srv.URL, "allow_loopback_http": true, "token_env": "AIVACT_TEST_TOKEN"}
			_, e := Read(context.Background(), t.TempDir(), s)
			if (e == nil) != (tc.name == "ok") {
				t.Fatalf("%v", e)
			}
			if hits.Load() != 1 {
				t.Fatal("redirect followed")
			}
		})
	}
	for _, url := range []string{"http://example.invalid", "https://name:secret@example.invalid", "https://example.invalid?token=hidden", "https://example.invalid#fragment", "file:///etc/passwd"} {
		if _, e := Read(context.Background(), t.TempDir(), Source{"kind": "http", "url": url}); e == nil {
			t.Fatal("unsafe URL")
		}
	}
	if _, e := Read(context.Background(), t.TempDir(), Source{"kind": "http", "url": "https://example.invalid", "token_env": "AIVACT_NOT_SET"}); e == nil {
		t.Fatal("missing token")
	}
}

func TestHTTPSAndDeadline(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"id":"P001"}]`)
	}))
	defer srv.Close()
	srv.Config.ErrorLog = nil
	d := t.TempDir()
	s := Source{"kind": "http", "url": srv.URL}
	if _, e := Read(context.Background(), d, s); e == nil {
		t.Fatal("untrusted certificate accepted")
	}
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if e := os.WriteFile(filepath.Join(d, "ca.crt"), cert, 0600); e != nil {
		t.Fatal(e)
	}
	s["ca_file"] = "ca.crt"
	if _, e := Read(context.Background(), d, s); e != nil {
		t.Fatal(e)
	}
	stall := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[`)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer stall.Close()
	start := time.Now()
	_, e := Read(context.Background(), d, Source{"kind": "http", "url": stall.URL, "allow_loopback_http": true, "timeout_seconds": json.Number("0.1")})
	if e == nil || time.Since(start) > 2*time.Second {
		t.Fatal("deadline not enforced")
	}
}

func TestCSVLimits(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "data.csv")
	s := Source{"kind": "csv", "path": "data.csv"}
	for _, data := range []string{"id,name\n" + strings.Repeat("A,Name\n", MaxRows+1), "id,name\nA," + strings.Repeat("x", MaxBytes), string([]byte{'i', 'd', '\n', 0xff, '\n'})} {
		_ = os.WriteFile(p, []byte(data), 0600)
		if _, e := Read(context.Background(), d, s); e == nil {
			t.Fatal("accepted oversized/invalid file")
		}
	}
}

func TestCSVQuotedByteFidelity(t *testing.T) {
	for _, tc := range []struct{ cell, want string }{
		{`"a""b"`, `a"b`},
		{"\"a\r\nb\"", "a\r\nb"},
		{"\"a\x00r\r\nb\"", "a\x00r\r\nb"},
		{"a\x00r", "a\x00r"},
	} {
		d := t.TempDir()
		if e := os.WriteFile(filepath.Join(d, "data.csv"), []byte("id,name\r\nA,"+tc.cell+"\r\n"), 0600); e != nil {
			t.Fatal(e)
		}
		rows, e := Read(context.Background(), d, Source{"kind": "csv", "path": "data.csv"})
		if e != nil {
			t.Fatal(e)
		}
		if rows[0].(map[string]any)["name"] != tc.want {
			t.Fatalf("changed field bytes: %#v", rows)
		}
	}
}
func TestPostgresSecretRedaction(t *testing.T) {
	secret := "do-not-expose-this-value"
	t.Setenv("AIVACT_TEST_DSN", secret)
	_, e := Read(context.Background(), t.TempDir(), Source{"kind": "postgres", "dsn_env": "AIVACT_TEST_DSN", "table": "products", "columns": []any{"id"}})
	if e == nil || strings.Contains(e.Error(), secret) {
		t.Fatal("driver secret leaked")
	}
}
