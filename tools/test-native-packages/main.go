// Command test-native-packages qualifies local candidate installation without publishing.
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var checks []string
var root, fixture string
var commands = []string{"aivact", "aivact-api", "aivact-mcp", "aivact-control"}

func command(exe string, args ...string) (string, error) {
	c := exec.Command(exe, args...)
	c.Dir = fixture
	b, e := c.CombinedOutput()
	if e != nil {
		return string(b), fmt.Errorf("%s failed: %w\n%s", filepath.Base(exe), e, b)
	}
	return string(b), nil
}
func must(exe string, args ...string) string {
	s, e := command(exe, args...)
	if e != nil {
		panic(e)
	}
	return strings.TrimSpace(s)
}
func read(p string) []byte {
	b, e := os.ReadFile(p)
	if e != nil {
		panic(e)
	}
	return b
}
func write(p string, b []byte) {
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		panic(e)
	}
	if e := os.WriteFile(p, b, 0600); e != nil {
		panic(e)
	}
}
func check(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}
func executable(dir, n string) string {
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return filepath.Join(dir, n)
}
func verify(exe, config, task string, code int, status string) {
	c := exec.Command(exe, "--config", config, "verify", task)
	c.Dir = fixture
	b, e := c.Output()
	actual := 0
	if e != nil {
		if x, ok := e.(*exec.ExitError); ok {
			actual = x.ExitCode()
		} else {
			panic(e)
		}
	}
	check(actual == code, fmt.Sprintf("verdict exit %d expected %d: %s", actual, code, b))
	var r map[string]any
	check(json.Unmarshal(b, &r) == nil && r["status"] == status, "wrong verdict")
}
func hashes(dir string) string {
	var b strings.Builder
	e := filepath.Walk(dir, func(p string, i os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if !i.IsDir() {
			fmt.Fprintf(&b, "%s:%x\n", strings.TrimPrefix(p, dir), sha256.Sum256(read(p)))
		}
		return nil
	})
	if e != nil {
		panic(e)
	}
	check(b.Len() > 0, "empty protected state")
	return b.String()
}
func scenario(exe, label string, reinstall func()) string {
	work := filepath.Join(fixture, label)
	os.MkdirAll(work, 0700)
	csv := filepath.Join(work, "products.csv")
	cfg := filepath.Join(work, "config.json")
	write(csv, []byte("id,price\nP001,10.00\n"))
	b, _ := json.Marshal(map[string]any{"root": work, "state": "state", "sources": map[string]any{"products": map[string]string{"kind": "csv", "path": "products.csv"}}, "recipes": map[string]any{"change": map[string]any{"source": "products", "key": "id", "updates": map[string]any{"P001": map[string]string{"price": "12.00"}}}}})
	write(cfg, b)
	var prepared map[string]any
	check(json.Unmarshal([]byte(must(exe, "--config", cfg, "prepare", "change")), &prepared) == nil, "prepare JSON")
	task, _ := prepared["task_id"].(string)
	check(task != "", "missing task")
	verify(exe, cfg, task, 1, "failed")
	write(csv, []byte("id,price\nP001,12.00\n"))
	verify(exe, cfg, task, 0, "passed")
	if reinstall != nil {
		before := hashes(filepath.Join(work, "state"))
		reinstall()
		check(before == hashes(filepath.Join(work, "state")), "reinstall changed protected state")
		verify(exe, cfg, task, 0, "passed")
		checks = append(checks, label+": reinstall preserves original contract and task")
	}
	if e := os.Rename(csv, csv+".retained"); e != nil {
		panic(e)
	}
	verify(exe, cfg, task, 2, "unknown")
	checks = append(checks, label+": failed/1, passed/0, unknown/2")
	return csv + ".retained"
}
func extract(archive, dest string) {
	os.MkdirAll(dest, 0700)
	put := func(name string, b []byte) {
		check(filepath.IsLocal(name), "unsafe archive path")
		p := filepath.Join(dest, name)
		write(p, b)
		if e := os.Chmod(p, 0755); e != nil {
			panic(e)
		}
	}
	if strings.HasSuffix(archive, ".zip") {
		z, e := zip.OpenReader(archive)
		if e != nil {
			panic(e)
		}
		defer z.Close()
		for _, f := range z.File {
			if f.FileInfo().IsDir() {
				continue
			}
			check(f.Mode().IsRegular(), "nonregular ZIP entry")
			r, e := f.Open()
			if e != nil {
				panic(e)
			}
			b, e := io.ReadAll(r)
			r.Close()
			if e != nil {
				panic(e)
			}
			put(f.Name, b)
		}
		return
	}
	f, e := os.Open(archive)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer gz.Close()
	t := tar.NewReader(gz)
	for {
		h, e := t.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		if h.Typeflag == tar.TypeDir {
			continue
		}
		check(h.Typeflag == tar.TypeReg, "nonregular tar entry")
		b, e := io.ReadAll(t)
		if e != nil {
			panic(e)
		}
		put(h.Name, b)
	}
}
func npmCheck() {
	platform := runtime.GOOS
	if platform == "windows" {
		platform = "win32"
	}
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x64"
	}
	target := platform + "-" + arch
	check(must("node", "-p", "process.platform+'-'+process.arch") == target, "Node architecture differs from native target")
	npm, e := exec.LookPath("npm")
	if e != nil {
		panic(e)
	}
	if runtime.GOOS == "windows" {
		npm = filepath.Join(filepath.Dir(npm), "node_modules", "npm", "bin", "npm-cli.js")
	} else {
		npm, e = filepath.EvalSymlinks(npm)
		if e != nil {
			panic(e)
		}
	}
	run := func(args ...string) string { return must("node", append([]string{npm}, args...)...) }
	os.Setenv("npm_config_cache", filepath.Join(fixture, "npm-cache"))
	var packs []string
	for _, name := range []string{"cli", "cli-" + target} {
		var result []struct {
			Filename string `json:"filename"`
		}
		b := run("pack", "--offline", "--ignore-scripts", "--json", "--pack-destination", fixture, filepath.Join(root, "packages", "npm", name))
		check(json.Unmarshal([]byte(b), &result) == nil && len(result) == 1, "npm pack result")
		packs = append(packs, filepath.Join(fixture, result[0].Filename))
	}
	prefix := filepath.Join(fixture, "npm")
	install := func() {
		args := []string{"install", "--offline", "--ignore-scripts", "--no-audit", "--no-fund", "--prefix", prefix}
		run(append(args, packs...)...)
	}
	install()
	bin := filepath.Join(prefix, "node_modules", ".bin")
	for _, n := range commands {
		if runtime.GOOS == "windows" {
			must("cmd.exe", "/d", "/c", filepath.Join(bin, n+".cmd"), "--version")
		} else {
			must(filepath.Join(bin, n), "--version")
		}
	}
	// Exercise the exact installed native executable; command shims were checked above.
	exe := executable(filepath.Join(prefix, "node_modules", "@aivact", "cli-"+target, "bin"), "aivact")
	retained := scenario(exe, "npm", install)
	run("uninstall", "--offline", "--ignore-scripts", "--no-audit", "--no-fund", "--prefix", prefix, "@aivact/cli", "@aivact/cli-"+target)
	check(len(read(retained)) > 0, "npm removed data")
	_, e = os.Stat(exe)
	check(os.IsNotExist(e), "npm executable retained")
	checks = append(checks, "npm: four shims, uninstall and external-data preservation")
}
func brewCheck(base string) {
	os.Setenv("HOMEBREW_NO_AUTO_UPDATE", "1")
	os.Setenv("HOMEBREW_NO_INSTALL_CLEANUP", "1")
	os.Setenv("HOMEBREW_NO_AUTOREMOVE", "1")
	os.Setenv("HOMEBREW_NO_ANALYTICS", "1")
	repo := must("brew", "--repository")
	tap := filepath.Join(repo, "Library", "Taps", "local", "homebrew-aivact-native-check")
	_, e := os.Stat(tap)
	check(os.IsNotExist(e), "test tap already exists")
	formula := strings.ReplaceAll(string(read(filepath.Join(root, "packages", "homebrew", "aivact.rb"))), "class Aivact < Formula", "class AivactNativeCheck < Formula")
	formula = strings.ReplaceAll(formula, "https://github.com/Aivact/Aivact/releases/download/v0.1.0-alpha.2/", base+"/archives/")
	write(filepath.Join(tap, "Formula", "aivact-native-check.rb"), []byte(formula))
	installed := false
	defer func() {
		if installed {
			command("brew", "uninstall", "--formula", "aivact-native-check")
		}
		command("brew", "untap", "local/aivact-native-check")
	}()
	must("brew", "install", "--formula", "local/aivact-native-check/aivact-native-check")
	installed = true
	must("brew", "test", "local/aivact-native-check/aivact-native-check")
	prefix := must("brew", "--prefix", "aivact-native-check")
	for _, n := range commands {
		must(filepath.Join(prefix, "bin", n), "--version")
	}
	retained := scenario(filepath.Join(prefix, "bin", "aivact"), "brew", func() { must("brew", "reinstall", "--formula", "local/aivact-native-check/aivact-native-check") })
	must("brew", "uninstall", "--formula", "aivact-native-check")
	installed = false
	must("brew", "untap", "local/aivact-native-check")
	check(len(read(retained)) > 0, "brew removed data")
	_, e = os.Stat(filepath.Join(prefix, "bin", "aivact"))
	check(os.IsNotExist(e), "brew executable retained")
	checks = append(checks, "Homebrew: lifecycle and cleanup passed")
}
func scoopCheck(base string) {
	scoop := os.Getenv("SCOOP")
	check(scoop != "", "isolated SCOOP root required")
	script := filepath.Join(scoop, "apps", "scoop", "current", "bin", "scoop.ps1")
	manager := func(args ...string) {
		fmt.Println(must("pwsh", append([]string{"-NoProfile", "-File", script}, args...)...))
	}
	manifest := strings.ReplaceAll(string(read(filepath.Join(root, "packages", "scoop", "aivact.json"))), "https://github.com/Aivact/Aivact/releases/download/v0.1.0-alpha.2/", base+"/packages/windows/")
	m := filepath.Join(fixture, "aivact.json")
	write(m, []byte(manifest))
	app := filepath.Join(scoop, "apps", "aivact")
	_, e := os.Stat(app)
	check(os.IsNotExist(e), "existing Scoop app")
	defer func() {
		if _, e := os.Stat(app); e == nil {
			command("pwsh", "-NoProfile", "-File", script, "uninstall", "aivact")
		}
	}()
	manager("install", "--no-update-scoop", m)
	for _, n := range commands {
		must(executable(filepath.Join(scoop, "shims"), n), "--version")
	}
	retained := scenario(executable(filepath.Join(scoop, "shims"), "aivact"), "scoop", nil)
	manager("uninstall", "aivact")
	check(len(read(retained)) > 0, "Scoop removed data")
	_, e = os.Stat(app)
	check(os.IsNotExist(e), "Scoop app retained")
	checks = append(checks, "Scoop: installation, shims, verdicts, removal and data preservation")
}
func main() {
	input := flag.String("root", "dist", "Candidate root with archives/ and packages/")
	manager := flag.String("manager", "none", "none, brew or scoop")
	expected := flag.String("expected", "", "Expected native os/arch")
	report := flag.String("report", "native-package-result.json", "Report destination")
	flag.Parse()
	r := map[string]any{"status": "failed", "os": runtime.GOOS, "arch": runtime.GOARCH}
	defer func() {
		if e := recover(); e != nil {
			r["error"] = fmt.Sprint(e)
		}
		r["checks"] = checks
		if fixture != "" {
			e := os.RemoveAll(fixture)
			r["fixture_removed"] = e == nil
			if e != nil {
				r["status"] = "failed"
			}
		}
		b, _ := json.MarshalIndent(r, "", "  ")
		os.WriteFile(*report, append(b, '\n'), 0600)
		fmt.Println(string(b))
		if r["status"] != "passed" {
			os.Exit(1)
		}
	}()
	check(*expected == runtime.GOOS+"/"+runtime.GOARCH, "unexpected host target")
	var e error
	root, e = filepath.Abs(*input)
	if e != nil {
		panic(e)
	}
	fixture, e = os.MkdirTemp("", "aivact-native-")
	if e != nil {
		panic(e)
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	server := &http.Server{Handler: http.FileServer(http.Dir(root))}
	defer server.Close()
	go server.Serve(l)
	base := "http://" + l.Addr().String()
	archive := filepath.Join(root, "archives", "aivact_0.1.0-alpha.2_"+runtime.GOOS+"_"+runtime.GOARCH+".tar.gz")
	if runtime.GOOS == "windows" {
		archive = filepath.Join(root, "packages", "windows", "aivact_0.1.0-alpha.2_windows_"+runtime.GOARCH+".zip")
	}
	manifest := filepath.Join(root, "archives", "SHA256SUMS")
	if runtime.GOOS == "windows" {
		manifest = filepath.Join(root, "packages", "windows", "SHA256SUMS")
	}
	matched := false
	for _, line := range strings.Split(string(read(manifest)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == filepath.Base(archive) {
			check(fmt.Sprintf("%x", sha256.Sum256(read(archive))) == fields[0], "archive checksum mismatch")
			matched = true
		}
	}
	check(matched, "archive absent from checksum manifest")
	dest := filepath.Join(fixture, "archive")
	extract(archive, dest)
	for _, n := range commands {
		must(executable(dest, n), "--version")
	}
	retained := scenario(executable(dest, "aivact"), "archive-data", nil)
	os.RemoveAll(dest)
	check(len(read(retained)) > 0, "archive removal changed data")
	checks = append(checks, "native archive: four commands and removal preserve data")
	npmCheck()
	switch *manager {
	case "none":
	case "brew":
		brewCheck(base)
	case "scoop":
		scoopCheck(base)
	default:
		panic("unknown manager")
	}
	r["status"] = "passed"
}
