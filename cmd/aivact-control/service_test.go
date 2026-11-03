package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestControlServeHelper(t *testing.T) {
	if os.Getenv("AIVACT_CONTROL_HELPER") != "1" {
		return
	}
	os.Exit(run(strings.Split(os.Getenv("AIVACT_CONTROL_ARGS"), "\n"), os.Stdout, os.Stderr))
}
func TestExecutionServiceThroughTLS(t *testing.T) {
	dir := t.TempDir()
	database := filepath.Join(dir, "records.db")
	db, e := sql.Open("sqlite", database)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(`CREATE TABLE records(id TEXT NOT NULL PRIMARY KEY,revision INTEGER NOT NULL,value TEXT NOT NULL);INSERT INTO records VALUES('one',0,'before')`); e != nil {
		t.Fatal(e)
	}
	request := filepath.Join(dir, "request.json")
	if e = os.WriteFile(request, []byte(`{"table":"records","key":"id","id":"one","version":"revision","changes":{"value":"after"}}`), 0600); e != nil {
		t.Fatal(e)
	}
	var out, errout bytes.Buffer
	if run([]string{"--database", database, "--request", request, "approve"}, &out, &errout) != 0 {
		t.Fatal(errout.String())
	}
	var approval map[string]string
	if json.Unmarshal(out.Bytes(), &approval) != nil {
		t.Fatal("invalid approval")
	}
	const resource = "https://control.example/execute"
	var issuer string
	idp := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != "control" || p != "synthetic" {
			w.WriteHeader(401)
			return
		}
		_ = r.ParseForm()
		token := r.Form.Get("token")
		_ = json.NewEncoder(w).Encode(map[string]any{"active": token == "valid", "sub": "actor", "iss": issuer, "aud": resource, "scope": "aivact:execute", "exp": time.Now().Unix() + 60})
	}))
	defer idp.Close()
	issuer = idp.URL
	ca := filepath.Join(dir, "identity.pem")
	if e = os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: idp.Certificate().Raw}), 0600); e != nil {
		t.Fatal(e)
	}
	auth := map[string]any{"resource": resource, "issuer": issuer, "introspection_url": issuer, "client_id": "control", "client_secret_env": "AIVACT_CONTROL_PROCESS_SECRET", "ca_file": ca, "tasks": map[string][]string{"actor": {approval["approval_id"]}}}
	b, _ := json.Marshal(auth)
	policy := filepath.Join(dir, "auth.json")
	if e = os.WriteFile(policy, b, 0600); e != nil {
		t.Fatal(e)
	}
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	address := listener.Addr().String()
	listener.Close()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(exe, "-test.run=^TestControlServeHelper$")
	cmd.Env = append(os.Environ(), "AIVACT_CONTROL_HELPER=1", "AIVACT_CONTROL_PROCESS_SECRET=synthetic", "AIVACT_CONTROL_ARGS="+strings.Join([]string{"--database", database, "--auth-config", policy, "--listen", address, "serve"}, "\n"))
	var logs bytes.Buffer
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := false
	for i := 0; i < 100; i++ {
		c, e := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if e == nil {
			c.Close()
			ready = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !ready {
		t.Fatal("execution service did not become ready")
	}
	target, _ := url.Parse("http://" + address)
	proxy := httputil.NewSingleHostReverseProxy(target)
	original := proxy.Director
	proxy.Director = func(r *http.Request) { original(r); r.Host = "control.example" }
	gateway := httptest.NewTLSServer(proxy)
	defer gateway.Close()
	for i, want := range []int{401, 200, 409} {
		token := "invalid"
		if i > 0 {
			token = "valid"
		}
		req, e := http.NewRequest("POST", gateway.URL+"/execute", strings.NewReader(fmt.Sprintf(`{"approval_id":%q}`, approval["approval_id"])))
		if e != nil {
			t.Fatal(e)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		resp, e := gateway.Client().Do(req)
		if e != nil {
			t.Fatal(e)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatal(resp.StatusCode, want)
		}
	}
	var value string
	if e = db.QueryRow("SELECT value FROM records").Scan(&value); e != nil || value != "after" {
		t.Fatal(value, e)
	}
}
