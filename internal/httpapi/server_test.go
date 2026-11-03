package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Aivact/Aivact/internal/testutil"
	"github.com/Aivact/Aivact/pkg/aivact"
)

const testToken = "synthetic-local-test-token-32-characters"

func TestHTTPService(t *testing.T) {
	f := testutil.New(t)
	f.Document["include_evidence_values"] = true
	f.Save(t)
	v, e := aivact.NewVerifier(f.Config, true)
	if e != nil {
		t.Fatal(e)
	}
	p, e := v.Prepare(context.Background(), "update")
	if e != nil {
		t.Fatal(e)
	}
	id := p["task_id"].(string)
	var logs bytes.Buffer
	h, e := New(v, testToken, 2, &logs)
	if e != nil {
		t.Fatal(e)
	}
	request := func(method, path, token, body string, code int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		if w.Header().Get("Cache-Control") != "no-store" || len(w.Header().Get("X-Request-ID")) != 32 || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatal("missing security headers")
		}
		return w.Body.String()
	}
	request("GET", "/health/live", "", "", 200)
	request("GET", "/health/ready", "", "", 200)
	for _, path := range []string{"/metrics", "/v1/openapi.json"} {
		request("GET", path, "", "", 401)
		request("GET", path, "wrong", "", 401)
		request("GET", path, testToken, "", 200)
	}
	path := "/v1/tasks/" + id + "/verify"
	request("POST", path, "", "", 401)
	b := request("POST", path, testToken, "", 200)
	for _, s := range []string{"49.90", "P001", "price", "First", "full"} {
		if strings.Contains(b, s) || strings.Contains(logs.String(), s) {
			t.Fatalf("privacy leak %s", s)
		}
	}
	var report map[string]any
	if json.Unmarshal([]byte(b), &report) != nil {
		t.Fatal("invalid report")
	}
	transition, ok := report["transition"].(map[string]any)
	if !ok || transition["pending_fields"] != float64(1) || transition["attribution"] != "not_established" {
		t.Fatalf("HTTP transition missing: %s", b)
	}
	request("POST", path, testToken, `{"secret":"input"}`, 413)
	request("POST", "/v1/tasks/private-value/verify", testToken, "", 422)
	request("POST", "/v1/tasks/"+strings.Repeat("0", 32)+"/verify", testToken, "", 200)
	request("GET", "/docs", "", "", 404)
	request("POST", "/v1/tasks/prepare", testToken, "", 404)
	metrics := request("GET", "/metrics", testToken, "", 200)
	if !strings.Contains(metrics, `status="failed"} 1`) || !strings.Contains(metrics, `status="unknown"} 1`) {
		t.Fatal(metrics)
	}
	var doc map[string]any
	if json.Unmarshal([]byte(request("GET", "/v1/openapi.json", testToken, "", 200)), &doc) != nil || doc["openapi"] != "3.1.0" {
		t.Fatal("invalid OpenAPI")
	}
	if e = os.Rename(f.State, f.State+"-away"); e != nil {
		t.Fatal(e)
	}
	request("GET", "/health/ready", "", "", 503)
}

type fakeVerifier struct {
	start   chan struct{}
	release chan struct{}
	once    sync.Once
	err     error
}

func (f *fakeVerifier) Ready() bool { return true }
func (f *fakeVerifier) Verify(context.Context, string, *bool) (aivact.Report, error) {
	if f.start != nil {
		f.once.Do(func() { close(f.start) })
		<-f.release
	}
	if f.err != nil {
		return nil, f.err
	}
	return aivact.Report{"status": "passed"}, nil
}
func TestCapacityAndErrors(t *testing.T) {
	f := &fakeVerifier{start: make(chan struct{}), release: make(chan struct{})}
	h, _ := New(f, testToken, 1, nil)
	call := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/v1/tasks/"+strings.Repeat("a", 32)+"/verify", nil)
		r.Header.Set("Authorization", "Bearer "+testToken)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- call() }()
	<-f.start
	w := call()
	if w.Code != 503 || w.Header().Get("Retry-After") != "1" {
		t.Fatal("capacity unbounded")
	}
	close(f.release)
	if (<-done).Code != 200 {
		t.Fatal("first failed")
	}
	f.start = nil
	f.err = errors.New("PRIVATE database details")
	w = call()
	if w.Code != 503 || strings.Contains(w.Body.String(), "PRIVATE") {
		t.Fatal("error leaked")
	}
}
func TestTokens(t *testing.T) {
	for _, s := range []string{"short", strings.Repeat("a", 513), strings.Repeat("a", 32) + "\n", strings.Repeat("a", 32) + " ", strings.Repeat("é", 32)} {
		if _, e := New(&fakeVerifier{}, s, 2, nil); e == nil {
			t.Fatal("bad token accepted")
		}
	}
	for _, n := range []int{0, 9} {
		if _, e := New(&fakeVerifier{}, testToken, n, nil); e == nil {
			t.Fatal("bad capacity")
		}
	}
	t.Setenv("AIVACT_API_TOKEN", "")
	t.Setenv("AIVACT_API_TOKEN_FILE", "")
	if _, e := TokenFromEnv(); e == nil {
		t.Fatal("missing token")
	}
	t.Setenv("AIVACT_API_TOKEN", testToken)
	if v, e := TokenFromEnv(); e != nil || v != testToken {
		t.Fatal(e)
	}
	file := filepath.Join(t.TempDir(), "token")
	_ = os.WriteFile(file, []byte(testToken+"\n"), 0600)
	t.Setenv("AIVACT_API_TOKEN_FILE", file)
	if _, e := TokenFromEnv(); e == nil {
		t.Fatal("ambiguous source")
	}
	t.Setenv("AIVACT_API_TOKEN", "")
	if v, e := TokenFromEnv(); e != nil || v != testToken {
		t.Fatal(e)
	}
	link := filepath.Join(filepath.Dir(file), "projected-token")
	if e := os.Symlink(file, link); e == nil {
		t.Setenv("AIVACT_API_TOKEN_FILE", link)
		if v, e := TokenFromEnv(); e != nil || v != testToken {
			t.Fatal("projected secret rejected", e)
		}
	}
	_ = os.WriteFile(file, []byte(strings.Repeat("a", 1025)), 0600)
	if _, e := TokenFromEnv(); e == nil {
		t.Fatal("oversized token")
	}
}
func TestChunkedBodyAndDuplicateAuthorization(t *testing.T) {
	h, _ := New(&fakeVerifier{}, testToken, 1, nil)
	s := httptest.NewServer(h)
	defer s.Close()
	r, _ := http.NewRequest("POST", s.URL+"/v1/tasks/"+strings.Repeat("a", 32)+"/verify", io.NopCloser(strings.NewReader("secret")))
	r.ContentLength = -1
	r.Header.Set("Authorization", "Bearer "+testToken)
	resp, e := s.Client().Do(r)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 413 {
		t.Fatal(resp.StatusCode)
	}
	r = httptest.NewRequest("GET", "/metrics", nil)
	r.Header.Add("Authorization", "Bearer "+testToken)
	r.Header.Add("Authorization", "Bearer "+testToken)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal("duplicate auth accepted")
	}
}

func TestRejectionMetricsPrivacy(t *testing.T) {
	h, err := New(nil, testToken, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/private-source-name", "/metrics"} {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Authorization", "Bearer secret-do-not-export")
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
	r := httptest.NewRequest("GET", "/metrics", nil)
	r.Header.Set("Authorization", "Bearer "+testToken)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	body := w.Body.String()
	for _, want := range []string{`aivact_requests_rejected_total{reason="not_found"} 1`, `aivact_requests_rejected_total{reason="unauthorized"} 1`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing metric: %s", want)
		}
	}
	for _, secret := range []string{"private-source-name", "secret-do-not-export", testToken} {
		if strings.Contains(body, secret) {
			t.Fatal("request data leaked in metrics")
		}
	}
}
