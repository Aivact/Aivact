package publication

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAllowlistAndSecrets(t *testing.T) {
	for _, n := range []string{"Formula/other.rb", "bucket/other.json", "Formula/private/key.rb", "bucket/../.env", "docs/website/index.html", "docs/website/styles.css", "docs/website/app.js", "docs/website/README.md", ".env", "private/x.go", "internal/token.pem", "docs/x.local.md", "docs/unreviewed.html", "docs/website/unreviewed.html", "docs/website/other.js", "docs/website/private/secret.md", "docs/brand/unreviewed.svg", "docs/walkthrough/other.js", "assets/../README.md", "/README.md", "../README.md", ".migration/code.go", "go.sum/../.env", "scratch.go", "Dockerfile", "deploy/other/Dockerfile", "pkg/aivact/private/data.go", "reports/coverage/coverage.out"} {
		if Allowed(n) {
			t.Fatal(n)
		}
	}
	for _, n := range []string{"Formula/aivact.rb", "bucket/aivact.json", "go.mod", "go.sum", "examples/controlled-write/main.go", "pkg/aivact/verifier.go", "internal/cli/cli.go", "tests/integration/commands_test.go", "schemas/report.schema.json", "docs/guides/installation.md", "docs/brand/aivact-logo.svg", "docs/walkthrough/index.html", "docs/walkthrough/architecture.svg", "docs/walkthrough/walkthrough.css", "docs/walkthrough/walkthrough.js", "deploy/docker/Dockerfile", "deploy/docker/gateway.Dockerfile"} {
		if !Allowed(n) {
			t.Fatal(n)
		}
	}
	if Content([]byte("ghp_"+strings.Repeat("a", 40))) == nil {
		t.Fatal("secret not detected")
	}
}
func TestStagedAndForcedFiles(t *testing.T) {
	d := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = d
		if b, e := c.CombinedOutput(); e != nil {
			t.Fatalf("%v %s", e, b)
		}
	}
	git("init", "--quiet")
	p := filepath.Join(d, "README.md")
	_ = os.WriteFile(p, []byte("ghp_"+strings.Repeat("a", 40)), 0600)
	git("add", "README.md")
	_ = os.WriteFile(p, []byte("clean"), 0600)
	_ = os.WriteFile(filepath.Join(d, ".gitignore"), []byte("private/\n"), 0600)
	_ = os.Mkdir(filepath.Join(d, "private"), 0700)
	_ = os.WriteFile(filepath.Join(d, "private", "x.go"), []byte("private"), 0600)
	git("add", "-f", "private/x.go")
	problems, e := Git(d)
	if e != nil {
		t.Fatal(e)
	}
	joined := strings.Join(problems, "\n")
	if !strings.Contains(joined, "staged possible credential") || !strings.Contains(joined, "outside publication allowlist") {
		t.Fatal(joined)
	}
}
func TestUnsafeArchives(t *testing.T) {
	for _, name := range []string{"../secret", ".env", "private/data", "aivact"} {
		var b bytes.Buffer
		gz := gzip.NewWriter(&b)
		tw := tar.NewWriter(gz)
		data := []byte("ghp_" + strings.Repeat("a", 40))
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(data))})
		_, _ = tw.Write(data)
		tw.Close()
		gz.Close()
		p := filepath.Join(t.TempDir(), "bad.tar.gz")
		_ = os.WriteFile(p, b.Bytes(), 0600)
		if Archive(p) == nil {
			t.Fatal("unsafe archive accepted")
		}
	}
}
