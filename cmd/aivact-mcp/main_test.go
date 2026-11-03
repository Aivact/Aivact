package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestHelpBeforeRuntimeValidation(t *testing.T) {
	t.Setenv("AIVACT_CONFIG", "/does/not/exist")
	t.Setenv("AIVACT_PORT", "invalid-port")
	t.Setenv("AIVACT_API_TOKEN", "")
	t.Setenv("AIVACT_API_TOKEN_FILE", "/does/not/exist")
	oldArgs, oldStderr := os.Args, os.Stderr
	defer func() { os.Args, os.Stderr = oldArgs, oldStderr }()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	os.Args = []string{"aivact-mcp", "--help"}
	os.Stderr = w
	code := run()
	w.Close()
	output, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 || !strings.Contains(string(output), "Usage:") || !strings.Contains(string(output), "Exit codes:") {
		t.Fatalf("exit %d: %s", code, output)
	}
}
