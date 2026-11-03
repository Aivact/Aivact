package remoteauth

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"github.com/Aivact/Aivact/internal/testutil"
	"github.com/Aivact/Aivact/pkg/aivact"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRemoteAuthorization(t *testing.T) {
	f := testutil.New(t)
	f.Document["include_evidence_values"] = true
	f.Save(t)
	v, e := aivact.NewVerifier(f.Config, true)
	if e != nil {
		t.Fatal(e)
	}
	prepared, e := v.Prepare(context.Background(), "update")
	if e != nil {
		t.Fatal(e)
	}
	id := prepared["task_id"].(string)
	const resource = "https://verify.example/mcp"
	var issuer string
	idp := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		if !ok || user != "client" || password != "synthetic-secret" {
			w.WriteHeader(401)
			return
		}
		_ = r.ParseForm()
		token := r.Form.Get("token")
		c := map[string]any{"active": true, "sub": "actor", "iss": issuer, "aud": resource, "scope": "aivact:verify", "exp": time.Now().Unix() + 60}
		switch token {
		case "valid":
		case "inactive":
			c["active"] = false
		case "expired":
			c["exp"] = time.Now().Unix() - 1
		case "future":
			c["nbf"] = time.Now().Unix() + 60
		case "issuer":
			c["iss"] = "https://wrong.example"
		case "audience":
			c["aud"] = "https://other.example"
		case "scope":
			c["scope"] = "other"
		case "other-subject":
			c["sub"] = "other"
		case "missing-exp":
			delete(c, "exp")
		case "duplicate":
			w.Write([]byte(`{"active":false,"active":true}`))
			return
		case "unavailable":
			w.WriteHeader(503)
			return
		case "oversize":
			w.Write([]byte(strings.Repeat("x", 65537)))
			return
		case "redirect":
			http.Redirect(w, r, "https://elsewhere.invalid", 302)
			return
		default:
			c["active"] = false
		}
		_ = json.NewEncoder(w).Encode(c)
	}))
	defer idp.Close()
	issuer = idp.URL
	ca := filepath.Join(f.Dir, "issuer.pem")
	if e = os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: idp.Certificate().Raw}), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("AIVACT_TEST_IDP_SECRET", "synthetic-secret")
	policy := Policy{Resource: resource, Issuer: issuer, IntrospectionURL: issuer + "/introspect", ClientID: "client", SecretEnv: "AIVACT_TEST_IDP_SECRET", CAFile: ca, Tasks: map[string][]string{"actor": {id}}}
	h, e := New(v, policy)
	if e != nil {
		t.Fatal(e)
	}
	call := func(token, task string) (int, string) {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "verify_task", "arguments": map[string]string{"task_id": task}}})
		r := httptest.NewRequest("POST", resource, strings.NewReader(string(b)))
		r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081}))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("MCP-Protocol-Version", "2025-11-25")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	for _, token := range []string{"", "inactive", "expired", "future", "issuer", "audience", "missing-exp", "duplicate", "unavailable", "oversize", "redirect"} {
		t.Run(token, func(t *testing.T) {
			code, body := call(token, id)
			if code != 401 {
				t.Fatalf("expected unauthorized, got %d", code)
			}
			if strings.Contains(body, "synthetic-secret") {
				t.Fatal("secret leak")
			}
		})
	}
	t.Run("scope", func(t *testing.T) {
		code, _ := call("scope", id)
		if code != 403 {
			t.Fatalf("got %d", code)
		}
	})
	for _, c := range []struct{ token, task string }{{"other-subject", id}, {"valid", strings.Repeat("b", 32)}} {
		code, body := call(c.token, c.task)
		if code != 200 || !strings.Contains(body, "Task access denied") {
			t.Fatalf("task policy bypass or wrong response: %d %s", code, body)
		}
	}
	code, body := call("valid", id)
	if code != 200 || !strings.Contains(body, `"status":"failed"`) {
		t.Fatalf("authorized call failed: %d %s", code, body)
	}
	if strings.Contains(body, "49.90") || strings.Contains(body, "10.00") {
		t.Fatal("remote response disclosed source values")
	}
	for _, kind := range []string{"origin", "host", "duplicate-auth"} {
		r := httptest.NewRequest("POST", resource, strings.NewReader(`{}`))
		r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081}))
		r.Header.Set("Authorization", "Bearer valid")
		switch kind {
		case "origin":
			r.Header.Set("Origin", "https://evil.example")
		case "host":
			r.Host = "evil.example"
		case "duplicate-auth":
			r.Header.Add("Authorization", "Bearer valid")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 401 && w.Code != 403 {
			t.Fatalf("accepted %s", kind)
		}
	}
	policy.CAFile = ""
	bad, e := New(v, policy)
	if e != nil {
		t.Fatal(e)
	}
	r := httptest.NewRequest("POST", resource, strings.NewReader(`{}`))
	r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081}))
	r.Header.Set("Authorization", "Bearer valid")
	w := httptest.NewRecorder()
	bad.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal("untrusted issuer certificate accepted")
	}
}
