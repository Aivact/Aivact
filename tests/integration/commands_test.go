package integration_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Aivact/Aivact/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func build(t *testing.T, name string) string {
	t.Helper()
	if dir := os.Getenv("AIVACT_TEST_BIN_DIR"); dir != "" {
		exe := name
		if runtime.GOOS == "windows" {
			exe += ".exe"
		}
		binary := filepath.Join(dir, exe)
		if info, e := os.Stat(binary); e != nil || !info.Mode().IsRegular() {
			t.Fatal("installed command unavailable")
		}
		return binary
	}
	root, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	exe := name
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	binary := filepath.Join(t.TempDir(), exe)
	cmd := exec.Command("go", "build", "-trimpath", "-o", binary, "./cmd/"+name)
	cmd.Dir = root
	b, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatalf("build: %v %s", e, b)
	}
	return binary
}
func TestInstalledCommandsAndMCP(t *testing.T) {
	cli := build(t, "aivact")
	mcpBinary := build(t, "aivact-mcp")
	f := testutil.New(t)
	cmd := exec.Command(cli, "--config", f.Config, "prepare", "update")
	cmd.Dir = t.TempDir()
	b, e := cmd.Output()
	if e != nil {
		t.Fatal(e)
	}
	var p map[string]any
	if json.Unmarshal(b, &p) != nil {
		t.Fatal("invalid JSON")
	}
	id := p["task_id"].(string)
	f.Write(t, "id,price,name\nP001,49.90,First\nP002,20.00,Second\n")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "aivact-integration", Version: "1"}, nil)
	command := exec.Command(mcpBinary, "--config", f.Config)
	command.Dir = t.TempDir()
	session, e := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer session.Close()
	if session.InitializeResult().ServerInfo.Name != "Aivact" {
		t.Fatal("wrong server")
	}
	list, e := session.ListTools(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	if len(list.Tools) != 1 || list.Tools[0].Name != "verify_task" || !list.Tools[0].Annotations.ReadOnlyHint {
		t.Fatal("wrong tool surface")
	}
	result, e := session.CallTool(ctx, &mcp.CallToolParams{Name: "verify_task", Arguments: map[string]any{"task_id": id}})
	if e != nil || result.IsError {
		t.Fatalf("MCP failed %v %#v", e, result)
	}
	b, _ = json.Marshal(result.StructuredContent)
	var r map[string]any
	_ = json.Unmarshal(b, &r)
	if r["status"] != "passed" {
		t.Fatalf("%s", b)
	}
	transition, ok := r["transition"].(map[string]any)
	if !ok || transition["completed_fields"] != float64(1) || transition["attribution"] != "not_established" {
		t.Fatalf("MCP transition evidence missing: %s", b)
	}
	cliReport, err := exec.Command(cli, "--config", f.Config, "verify", id).Output()
	if err != nil {
		t.Fatal(err)
	}
	var cr map[string]any
	if json.Unmarshal(cliReport, &cr) != nil {
		t.Fatal("invalid CLI report")
	}
	ct, _ := json.Marshal(cr["transition"])
	mt, _ := json.Marshal(r["transition"])
	if string(ct) != string(mt) {
		t.Fatalf("CLI/MCP transition mismatch: %s %s", ct, mt)
	}
	result, e = session.CallTool(ctx, &mcp.CallToolParams{Name: "verify_task", Arguments: map[string]any{"task_id": "../../private"}})
	if e == nil && !result.IsError {
		t.Fatal("bad task accepted")
	}
}
func TestHTTPExecutable(t *testing.T) {
	bin := build(t, "aivact-api")
	f := testutil.New(t)
	if e := os.Mkdir(f.State, 0700); e != nil {
		t.Fatal(e)
	}
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	port := strings.Split(listener.Addr().String(), ":")[1]
	listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "--config", f.Config, "--port", port)
	cmd.Env = append(os.Environ(), "AIVACT_API_TOKEN=synthetic-integration-secret-at-least-32", "AIVACT_API_TOKEN_FILE=")
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	url := "http://127.0.0.1:" + port + "/health/ready"
	client := &http.Client{Timeout: time.Second}
	ready := false
	for start := time.Now(); time.Since(start) < 10*time.Second; {
		resp, e := client.Get(url)
		if e == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				ready = true
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !ready {
		t.Fatal("service not ready")
	}
	if b, e := exec.Command(bin, "--healthcheck", url).CombinedOutput(); e != nil {
		t.Fatalf("healthcheck: %v %s", e, b)
	}
}
