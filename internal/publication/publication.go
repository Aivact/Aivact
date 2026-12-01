// Package publication enforces an explicit publication allowlist and scans likely secrets.
package publication

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var rootFiles = map[string]bool{"README.md": true, "LICENSE": true, "NOTICE": true, "SECURITY.md": true, "CONTRIBUTING.md": true, "THIRD_PARTY_NOTICES.md": true, "CHANGELOG.md": true, "go.mod": true, "go.sum": true, ".gitignore": true, ".gitattributes": true, ".pre-commit-config.yaml": true, ".dockerignore": true, "Makefile": true}
var denied = map[string]bool{"private": true, "tmp": true, "temp": true, "reports": true, "assets": true, ".venv": true, ".aivact": true, ".migration": true, ".tools": true, "bin": true, "dist": true}
var secretPatterns = []*regexp.Regexp{regexp.MustCompile(`-----BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY-----`), regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{36,}`), regexp.MustCompile(`github_pat_[A-Za-z0-9_]{50,}`), regexp.MustCompile(`AKIA[0-9A-Z]{16}`), regexp.MustCompile(`sk-(proj-)?[A-Za-z0-9_-]{32,}`)}

func Allowed(name string) bool {
	if name == "" || strings.Contains(name, `\`) || path.IsAbs(name) || path.Clean(name) != name {
		return false
	}
	parts := strings.Split(name, "/")
	for _, p := range parts {
		if p == ".." || p == "." || denied[p] || strings.HasPrefix(p, ".env") {
			return false
		}
	}
	if strings.Contains(name, ".local.") {
		return false
	}
	if rootFiles[name] || name == "Formula/aivact.rb" || name == "bucket/aivact.json" {
		return true
	}
	ext := path.Ext(name)
	if len(parts) == 1 {
		return false
	}
	switch parts[0] {
	case "cmd", "pkg", "internal", "tools", "tests":
		return ext == ".go"
	case "schemas":
		return ext == ".go" || ext == ".json"
	case "docs":
		if strings.HasPrefix(name, "docs/website/") {
			return false
		}
		return ext == ".md" || name == "docs/brand/aivact-logo.svg" || name == "docs/walkthrough/architecture.svg" || name == "docs/walkthrough/aivact-in-action.gif" || name == "docs/walkthrough/integration-read.gif" || name == "docs/walkthrough/integration-create.gif" || name == "docs/walkthrough/integration-update.gif" || name == "docs/walkthrough/integration-delete.gif" || name == "docs/walkthrough/integration-external.gif" || name == "docs/walkthrough/index.html" || name == "docs/walkthrough/walkthrough.css" || name == "docs/walkthrough/walkthrough.js"
	case "examples":
		return name == "examples/controlled-write/main.go" || ext == ".json" || ext == ".csv" || ext == ".md"
	case "deploy":
		return name == "deploy/docker/Dockerfile" || name == "deploy/docker/gateway.Dockerfile" || ext == ".yaml" || ext == ".yml" || ext == ".json" || ext == ".md"
	case ".github":
		return ext == ".yaml" || ext == ".yml" || ext == ".md"
	}
	return false
}
func Content(data []byte) error {
	if len(data) > 2_000_000 {
		return errors.New("file exceeds publication limit")
	}
	return secrets(data)
}
func secrets(data []byte) error {
	for _, p := range secretPatterns {
		if p.Match(data) {
			return errors.New("possible credential (value suppressed)")
		}
	}
	return nil
}
func Git(root string) ([]string, error) {
	cmd := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd.Dir = root
	b, e := cmd.Output()
	if e != nil {
		return nil, errors.New("Cannot enumerate Git publication candidates")
	}
	names := map[string]bool{}
	for _, n := range strings.Split(string(b), "\x00") {
		if n != "" {
			names[n] = true
		}
	}
	problems := []string{}
	for name := range names {
		if !Allowed(name) {
			problems = append(problems, name+": outside publication allowlist")
			continue
		}
		info, e := os.Lstat(filepath.Join(root, filepath.FromSlash(name)))
		if e == nil {
			if !info.Mode().IsRegular() {
				problems = append(problems, name+": nonregular file")
			} else if info.Size() > 2_000_000 {
				problems = append(problems, name+": oversized file")
			} else if b, e := os.ReadFile(filepath.Join(root, name)); e != nil {
				problems = append(problems, name+": unreadable file")
			} else if e = Content(b); e != nil {
				problems = append(problems, name+": "+e.Error())
			}
		} else if !os.IsNotExist(e) {
			problems = append(problems, name+": unreadable path")
		}
		cmd = exec.Command("git", "ls-files", "--stage", "--", name)
		cmd.Dir = root
		if mode, e := cmd.Output(); e != nil {
			return nil, e
		} else if len(mode) > 0 && !strings.HasPrefix(string(mode), "100644 ") && !strings.HasPrefix(string(mode), "100755 ") {
			problems = append(problems, name+": nonregular index entry")
		}
		cmd = exec.Command("git", "show", ":"+name)
		cmd.Dir = root
		if b, e := cmd.Output(); e == nil {
			if e = Content(b); e != nil {
				problems = append(problems, name+": staged "+e.Error())
			}
		}
	}
	sort.Strings(problems)
	return problems, nil
}
func Archive(filename string) error {
	f, e := os.Open(filename)
	if e != nil {
		return e
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		return e
	}
	defer gz.Close()
	r := tar.NewReader(gz)
	seen := map[string]bool{}
	var total int64
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		name := h.Name
		if h.Typeflag != tar.TypeReg || path.Clean(name) != name || path.IsAbs(name) || strings.Contains(name, `\`) || strings.HasPrefix(name, "../") || seen[name] {
			return errors.New("unsafe archive entry")
		}
		seen[name] = true
		binary := name == "aivact" || name == "aivact-mcp" || name == "aivact-api" || name == "aivact-control" || name == "aivact-control.exe" || name == "aivact.exe" || name == "aivact-mcp.exe" || name == "aivact-api.exe"
		parts := strings.Split(name, "/")
		license := len(parts) == 3 && parts[0] == "LICENSES" && !strings.Contains(name, "..")
		if license {
			leaf := strings.ToUpper(parts[2])
			license = strings.HasPrefix(leaf, "LICENSE") || strings.HasPrefix(leaf, "COPYING") || strings.HasPrefix(leaf, "NOTICE")
		}
		legal := name == "LICENSE" || name == "NOTICE" || name == "THIRD_PARTY_NOTICES.md" || name == "README.md" || name == "dependencies.json" || license
		if !binary && !legal {
			return errors.New("unexpected distribution member")
		}
		limit := int64(2_000_000)
		if binary {
			limit = 100_000_000
		}
		total += h.Size
		if h.Size < 0 || h.Size > limit || total > 320_000_000 {
			return errors.New("oversized distribution")
		}
		b, e := io.ReadAll(io.LimitReader(r, limit+1))
		if e != nil {
			return e
		}
		if e = secrets(b); e != nil {
			return e
		}
	}
	// Consume the gzip footer (including CRC validation) and reject hidden trailing data.
	if tail, e := io.ReadAll(io.LimitReader(gz, 1025)); e != nil || len(tail) != 0 {
		return errors.New("invalid or trailing archive data")
	}
	for _, name := range []string{"LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md", "README.md", "dependencies.json"} {
		if !seen[name] {
			return errors.New("distribution missing required metadata")
		}
	}
	for _, name := range []string{"aivact", "aivact-mcp", "aivact-api", "aivact-control"} {
		if !seen[name] && !seen[name+".exe"] {
			return errors.New("distribution missing command")
		}
	}
	return nil
}
