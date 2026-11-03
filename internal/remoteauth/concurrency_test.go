package remoteauth

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Aivact/Aivact/internal/testutil"
	"github.com/Aivact/Aivact/pkg/aivact"
)

func TestIntrospectionBackpressureAndCancellation(t *testing.T) {
	fixture := testutil.New(t)
	verifier, err := aivact.NewVerifier(fixture.Config, true)
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := verifier.Prepare(context.Background(), "update")
	if err != nil {
		t.Fatal(err)
	}
	task := prepared["task_id"].(string)
	entered := make(chan struct{}, 16)
	release := make(chan struct{})
	cancelled := make(chan struct{}, 16)
	var issuer string
	idp := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		entered <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
			cancelled <- struct{}{}
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"active": true, "sub": "subject", "iss": issuer, "aud": "https://verify.example/mcp", "scope": "aivact:verify", "exp": time.Now().Unix() + 60})
	}))
	defer idp.Close()
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	issuer = idp.URL
	ca := filepath.Join(fixture.Dir, "ca.pem")
	if err = os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: idp.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AIVACT_CONCURRENCY_SECRET", "synthetic")
	h, err := New(verifier, Policy{Resource: "https://verify.example/mcp", Issuer: issuer, IntrospectionURL: issuer, ClientID: "test", SecretEnv: "AIVACT_CONCURRENCY_SECRET", CAFile: ca, Tasks: map[string][]string{"subject": {task}}})
	if err != nil {
		t.Fatal(err)
	}
	call := func(ctx context.Context) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "https://verify.example/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"verify_task","arguments":{"task_id":"`+task+`"}}}`)).WithContext(ctx)
		req.Header.Set("Authorization", "Bearer synthetic")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	waitEntered := func() {
		t.Helper()
		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("introspection did not start")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); call(ctx) }()
	waitEntered()
	cancel()
	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("cancel was not propagated")
	}
	<-done
	var wg sync.WaitGroup
	results := make(chan int, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- call(context.Background()).Code }()
	}
	for i := 0; i < 8; i++ {
		waitEntered()
	}
	busy := call(context.Background())
	if busy.Code != 503 || busy.Header().Get("Retry-After") != "1" {
		t.Fatalf("unbounded introspection: %d", busy.Code)
	}
	close(release)
	wg.Wait()
	close(results)
	for code := range results {
		if code != 200 {
			t.Fatalf("authorized request returned %d", code)
		}
	}
	if w := call(context.Background()); w.Code != 200 {
		t.Fatalf("capacity did not recover: %d", w.Code)
	}
}
