package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Aivact/Aivact/pkg/aivact"
)

func TestRejectsChangedArchiveBeforeWritingPackages(t *testing.T) {
	dir := t.TempDir()
	name := "aivact_" + aivact.Version + "_darwin_amd64.tar.gz"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(checksum([]byte("original"))+"  "+name+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "output")
	err := prepare(dir, out)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected mismatch, got %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("invalid input created output")
	}
}

func TestRejectsDuplicateChecksums(t *testing.T) {
	dir := t.TempDir()
	line := checksum(nil) + "  file.tar.gz\n"
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(line+line), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := checkedArchives(dir); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate rejection, got %v", err)
	}
}

func TestWindowsZIPPreservesContentsDeterministically(t *testing.T) {
	dir := t.TempDir()
	files := map[string][]byte{"aivact.exe": {0x4d, 0x5a, 0, 1}, "LICENSES/dependency.txt": []byte("license text"), "NOTICE": []byte("notice")}
	a, b := filepath.Join(dir, "a.zip"), filepath.Join(dir, "b.zip")
	if err := makeZip(a, files); err != nil {
		t.Fatal(err)
	}
	if err := makeZip(b, files); err != nil {
		t.Fatal(err)
	}
	aa, _ := os.ReadFile(a)
	bb, _ := os.ReadFile(b)
	if !bytes.Equal(aa, bb) {
		t.Fatal("ZIP output is not reproducible")
	}
	r, err := zip.OpenReader(a)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if len(r.File) != len(files) {
		t.Fatal("missing entries")
	}
	for _, entry := range r.File {
		reader, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(content, files[entry.Name]) {
			t.Fatalf("changed %s", entry.Name)
		}
	}
}

func TestFormulaPinsEverySupportedArchive(t *testing.T) {
	hashes := map[string]string{}
	for _, target := range targets {
		hashes[target] = checksum([]byte(target))
	}
	output := formula("https://example.invalid/", hashes)
	for _, target := range []string{"darwin_arm64", "darwin_amd64", "linux_arm64", "linux_amd64"} {
		if !strings.Contains(output, target+".tar.gz") || !strings.Contains(output, hashes[target]) {
			t.Fatalf("missing target or hash: %s", target)
		}
	}
	if strings.Contains(output, "windows_") {
		t.Fatal("Windows in Homebrew formula")
	}
}

func TestLauncherRejectsMissingAndInvalidNativePackages(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node.js is needed for launcher tests")
	}
	output, err := exec.Command(node, "-p", "process.platform+'-'+process.arch").Output()
	if err != nil {
		t.Fatal(err)
	}
	target := strings.TrimSpace(string(output))
	root := t.TempDir()
	wrapper := filepath.Join(root, "node_modules", "@aivact", "cli")
	native := filepath.Join(root, "node_modules", "@aivact", "cli-"+target)
	if err := write(filepath.Join(wrapper, "bin", "aivact.cjs"), []byte(launcher), 0755); err != nil {
		t.Fatal(err)
	}
	if err := jsonFile(filepath.Join(wrapper, "package.json"), map[string]string{"version": aivact.Version}); err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		out, err := exec.Command(node, filepath.Join(wrapper, "bin", "aivact.cjs"), "--version").CombinedOutput()
		ee, ok := err.(*exec.ExitError)
		if !ok || ee.ExitCode() != 2 || !strings.Contains(string(out), want) {
			t.Fatalf("expected exit 2 and %q, got %v: %s", want, err, out)
		}
	}
	check("native package is missing")
	if err := jsonFile(filepath.Join(native, "package.json"), map[string]string{"version": "0.0.0"}); err != nil {
		t.Fatal(err)
	}
	check("version mismatch")
	if err := jsonFile(filepath.Join(native, "package.json"), map[string]string{"version": aivact.Version}); err != nil {
		t.Fatal(err)
	}
	check("incomplete or unreadable")
	binary := "aivact"
	if strings.HasPrefix(target, "win32-") {
		binary += ".exe"
	}
	if err := write(filepath.Join(native, "bin", binary), []byte("changed"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := jsonFile(filepath.Join(native, "binary-sha256.json"), map[string]string{binary: checksum([]byte("original"))}); err != nil {
		t.Fatal(err)
	}
	check("checksum mismatch")
}
