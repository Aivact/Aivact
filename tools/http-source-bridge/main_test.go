package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Aivact/Aivact/pkg/aivact"
)

const baseline = `[{"id":"P001","price":"10.00","name":"Desk"},{"id":"P002","price":"20.00","name":"Chair"}]`
const testToken = "synthetic-example-token-only-32-bytes"

func write(t *testing.T, p, s string) {
	t.Helper()
	if e := os.WriteFile(p, []byte(s), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestBoundary(t *testing.T) {
	p := filepath.Join(t.TempDir(), "products.json")
	write(t, p, baseline)
	h := bridge(p, testToken)
	cases := []struct {
		name, method, path, token, body string
		status                          int
	}{
		{"complete", "GET", "/verification/products", testToken, "", 200},
		{"missing credential", "GET", "/verification/products", "", "", 401},
		{"wrong credential", "GET", "/verification/products", "wrong", "", 401},
		{"write blocked", "POST", "/verification/products", testToken, "", 405},
		{"query blocked", "GET", "/verification/products?sql=drop", testToken, "", 400},
		{"body blocked", "GET", "/verification/products", testToken, "{}", 400},
		{"no file route", "GET", "/products.json", testToken, "", 404},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
			if c.token != "" {
				r.Header.Set("Authorization", "Bearer "+c.token)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != c.status {
				t.Fatalf("got %d want %d", w.Code, c.status)
			}
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("missing no-store")
			}
		})
	}
}
func TestIncompleteObservationsFailClosed(t *testing.T) {
	p := filepath.Join(t.TempDir(), "products.json")
	cases := []string{`{"items":[]}`, `null`, `[] []`, `[{"id":"P001"}]`, `[{"id":"A","price":"1","name":"a"},{"id":"A","price":"2","name":"b"}]`, strings.Repeat(" ", maxBytes+1)}
	for _, data := range cases {
		write(t, p, data)
		r := httptest.NewRequest("GET", "/verification/products", nil)
		r.Header.Set("Authorization", "Bearer "+testToken)
		w := httptest.NewRecorder()
		bridge(p, testToken).ServeHTTP(w, r)
		if w.Code != 503 {
			t.Fatalf("invalid observation returned %d", w.Code)
		}
	}
}
func TestVerifierThroughBridge(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "products.json")
	write(t, p, baseline)
	server := httptest.NewServer(bridge(p, testToken))
	defer server.Close()
	t.Setenv("AIVACT_BRIDGE_TOKEN", testToken)
	config := map[string]any{"root": ".", "state": "state", "sources": map[string]any{"products": map[string]any{"kind": "http", "url": server.URL + "/verification/products", "allow_loopback_http": true, "token_env": "AIVACT_BRIDGE_TOKEN"}}, "recipes": map[string]any{"price-update": map[string]any{"source": "products", "key": "id", "updates": map[string]any{"P001": map[string]any{"price": "49.90"}}}}}
	b, _ := json.Marshal(config)
	path := filepath.Join(root, "config.json")
	write(t, path, string(b))
	v, e := aivact.NewVerifier(path, true)
	if e != nil {
		t.Fatal(e)
	}
	prepared, e := v.Prepare(context.Background(), "price-update")
	if e != nil {
		t.Fatal(e)
	}
	id := prepared["task_id"].(string)
	assert := func(want string) {
		t.Helper()
		report, e := v.Verify(context.Background(), id, nil)
		if e != nil {
			t.Fatal(e)
		}
		if report["status"] != want {
			t.Fatalf("want %s: %v", want, report)
		}
	}
	assert("failed")
	updated := strings.Replace(baseline, "10.00", "49.90", 1)
	write(t, p, updated)
	assert("passed")
	write(t, p, strings.Replace(updated, "Chair", "Unexpected", 1))
	assert("failed")
	write(t, p, "truncated[")
	assert("unknown")
	write(t, p, updated)
	t.Setenv("AIVACT_BRIDGE_TOKEN", "wrong")
	assert("unknown")
	t.Setenv("AIVACT_BRIDGE_TOKEN", testToken)
	server.Close()
	assert("unknown")
}
