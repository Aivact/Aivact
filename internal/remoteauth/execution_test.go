package remoteauth

import (
	"context"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Aivact/Aivact/pkg/controlledwrite"
)

func TestExecutionAuthorization(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "db")
	db, e := sql.Open("sqlite", path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(`CREATE TABLE records(id TEXT NOT NULL PRIMARY KEY,revision INTEGER NOT NULL,value TEXT NOT NULL);INSERT INTO records VALUES('one',0,'private-before')`); e != nil {
		t.Fatal(e)
	}
	s, e := controlledwrite.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	id, e := s.Approve(context.Background(), controlledwrite.Request{Table: "records", Key: "id", ID: "one", Version: "revision", Changes: map[string]string{"value": "private-after"}}, time.Hour)
	if e != nil {
		t.Fatal(e)
	}
	const resource = "https://control.example/execute"
	var issuer string
	idp := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != "client" || p != "synthetic" {
			w.WriteHeader(401)
			return
		}
		_ = r.ParseForm()
		token := r.Form.Get("token")
		c := map[string]any{"active": true, "sub": "actor", "iss": issuer, "aud": resource, "scope": "aivact:execute", "exp": time.Now().Unix() + 60}
		switch token {
		case "valid":
		case "other":
			c["sub"] = "other"
		case "verify":
			c["scope"] = "aivact:verify"
		case "wrong-audience":
			c["aud"] = "https://control.example/mcp"
		case "expired":
			c["exp"] = time.Now().Unix() - 1
		case "outage":
			w.WriteHeader(503)
			return
		default:
			c["active"] = false
		}
		_ = json.NewEncoder(w).Encode(c)
	}))
	defer idp.Close()
	issuer = idp.URL
	ca := filepath.Join(dir, "ca.pem")
	if e = os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: idp.Certificate().Raw}), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("AIVACT_EXEC_TEST_SECRET", "synthetic")
	h, e := NewExecution(s, Policy{Resource: resource, Issuer: issuer, IntrospectionURL: issuer, ClientID: "client", SecretEnv: "AIVACT_EXEC_TEST_SECRET", CAFile: ca, Tasks: map[string][]string{"actor": {id}}})
	if e != nil {
		t.Fatal(e)
	}
	body := `{"approval_id":"` + id + `"}`
	call := func(token, method, url, body, origin string, duplicate bool) int {
		t.Helper()
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if duplicate {
			r.Header.Add("Authorization", "Bearer valid")
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if strings.Contains(w.Body.String(), "private-") {
			t.Fatal("source disclosure")
		}
		return w.Code
	}
	for _, c := range []struct {
		token string
		want  int
	}{{"", 401}, {"inactive", 401}, {"expired", 401}, {"wrong-audience", 401}, {"outage", 401}, {"verify", 403}, {"other", 403}} {
		if got := call(c.token, "POST", resource, body, "", false); got != c.want {
			t.Fatalf("%s: %d", c.token, got)
		}
	}
	for _, c := range []struct {
		method, url, body, origin string
		duplicate                 bool
		want                      int
	}{
		{"POST", resource, `{"approval_id":"00000000000000000000000000000000"}`, "", false, 403},
		{"POST", resource, body[:len(body)-1] + `,"changes":{}}`, "", false, 400},
		{"POST", resource, body[:len(body)-1] + `,"approval_id":"x"}`, "", false, 400},
		{"POST", resource, strings.Repeat("x", 257), "", false, 400},
		{"POST", resource + "?override=1", body, "", false, 404},
		{"GET", resource, "", "", false, 405},
		{"POST", resource, body, "https://browser.example", false, 403},
		{"POST", resource, body, "", true, 401},
		{"POST", "https://wrong.example/execute", body, "", false, 403},
	} {
		if got := call("valid", c.method, c.url, c.body, c.origin, c.duplicate); got != c.want {
			t.Fatalf("%+v: %d", c, got)
		}
	}
	var value string
	if e = db.QueryRow("SELECT value FROM records").Scan(&value); e != nil || value != "private-before" {
		t.Fatal(value, e)
	}
	if got := call("valid", "POST", resource, body, "", false); got != 200 {
		t.Fatal(got)
	}
	if got := call("valid", "POST", resource, body, "", false); got != 409 {
		t.Fatal(got)
	}
	if e = db.QueryRow("SELECT value FROM records").Scan(&value); e != nil || value != "private-after" {
		t.Fatal(value, e)
	}
}
