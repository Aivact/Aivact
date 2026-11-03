package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Aivact/Aivact/internal/testutil"
)

func TestCLI(t *testing.T) {
	f := testutil.New(t)
	var out, errout bytes.Buffer
	run := func(want int, args ...string) map[string]any {
		t.Helper()
		out.Reset()
		errout.Reset()
		code := Run(context.Background(), args, &out, &errout)
		if code != want {
			t.Fatalf("code %d: %s %s", code, out.String(), errout.String())
		}
		var r map[string]any
		_ = json.Unmarshal(out.Bytes(), &r)
		return r
	}
	run(0, "--version")
	if !strings.Contains(out.String(), "alpha") {
		t.Fatal("version")
	}
	run(0, "--help")
	run(2)
	run(2, "--config", f.Config, "bogus")
	run(0, "--config", f.Config, "validate-config")
	p := run(0, "--config", f.Config, "prepare", "update")
	id := p["task_id"].(string)
	run(1, "--config", f.Config, "verify", id)
	run(1, "--config", f.Config, "verify", id, "--include-values")
	f.Write(t, "id,price,name\nP001,49.90,First\nP002,20.00,Second\n")
	run(0, "--config", f.Config, "verify", id)
	run(2, "--config", f.Config, "verify", strings.Repeat("0", 32))
	run(2, "--config", f.Config, "prepare", "missing")
	run(2, "--config", f.Config, "verify", "../bad")
}

// Help must remain usable with missing/unreadable runtime configuration, and must
// never treat --help as a recipe name or task identifier.
func TestHelpWithoutRuntimeConfiguration(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"help"}, {"help", "prepare"}, {"prepare", "--help"}, {"verify", "-h"}, {"validate-config", "--help"}, {"--config", "/does/not/exist", "verify", "--help"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, errout bytes.Buffer
			if code := Run(context.Background(), args, &out, &errout); code != 0 {
				t.Fatalf("exit %d: %s", code, errout.String())
			}
			if out.Len() != 0 || !strings.Contains(errout.String(), "Usage:") {
				t.Fatalf("unexpected help output: stdout=%q stderr=%q", out.String(), errout.String())
			}
		})
	}
	for _, args := range [][]string{{"help", "unknown"}, {"help", "verify", "extra"}, {"unknown", "--help"}} {
		var out, errout bytes.Buffer
		if code := Run(context.Background(), args, &out, &errout); code != 2 {
			t.Fatalf("%v returned %d", args, code)
		}
	}
}
