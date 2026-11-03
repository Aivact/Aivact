// Command package-managers prepares offline-reviewable package-manager inputs.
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
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Aivact/Aivact/internal/publication"
	"github.com/Aivact/Aivact/pkg/aivact"
)

var commands = []string{"aivact", "aivact-api", "aivact-mcp", "aivact-control"}
var targets = []string{"darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64", "windows_amd64", "windows_arm64"}

func main() {
	archives := flag.String("archives", "dist", "Directory containing all six release archives and SHA256SUMS")
	out := flag.String("out", "dist/packages", "New output directory (must not exist)")
	flag.Parse()
	if err := prepare(*archives, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Prepared private npm packages, Homebrew formula and Scoop manifest in", *out)
}
func checksum(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func write(path string, b []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, b, mode)
}
func jsonFile(path string, value any) error {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return write(path, append(b, '\n'), 0644)
}
func checkedArchives(dir string) (map[string]string, error) {
	sums, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil {
		return nil, err
	}
	expected := map[string]string{}
	for _, line := range strings.Split(string(sums), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || len(fields[0]) != 64 {
			return nil, fmt.Errorf("invalid checksum line")
		}
		if _, ok := expected[fields[1]]; ok {
			return nil, fmt.Errorf("duplicate checksum name")
		}
		expected[fields[1]] = fields[0]
	}
	result := map[string]string{}
	for _, target := range targets {
		name := "aivact_" + aivact.Version + "_" + target + ".tar.gz"
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("nonregular archive: %s", name)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if expected[name] != checksum(b) {
			return nil, fmt.Errorf("checksum mismatch: %s", name)
		}
		if err = publication.Archive(path); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		result[target] = expected[name]
	}
	return result, nil
}
func readArchive(path string) (map[string][]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	files := map[string][]byte{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		files[h.Name] = b
	}
	return files, nil
}
func prepare(dir, out string) error {
	hashes, err := checkedArchives(dir)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(out); err == nil {
		return fmt.Errorf("output exists; choose a fresh directory")
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(out), ".packages-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	base := "https://github.com/Aivact/Aivact/releases/download/v" + aivact.Version + "/"
	deps := map[string]string{}
	windows := map[string]any{}
	var windowsSums strings.Builder
	for _, target := range targets {
		parts := strings.Split(target, "_")
		platform := parts[0]
		if platform == "windows" {
			platform = "win32"
		}
		cpu := parts[1]
		if cpu == "amd64" {
			cpu = "x64"
		}
		slug := "cli-" + platform + "-" + cpu
		name := "@aivact/" + slug
		deps[name] = aivact.Version
		archiveName := "aivact_" + aivact.Version + "_" + target + ".tar.gz"
		files, err := readArchive(filepath.Join(dir, archiveName))
		if err != nil {
			return err
		}
		packageDir := filepath.Join(stage, "npm", slug)
		integrity := map[string]string{}
		for filename, b := range files {
			mode := os.FileMode(0644)
			dest := filename
			for _, cmd := range commands {
				exe := cmd
				if platform == "win32" {
					exe += ".exe"
				}
				if filename == exe {
					mode = 0755
					dest = "bin/" + exe
					integrity[exe] = checksum(b)
				}
			}
			if err = write(filepath.Join(packageDir, filepath.FromSlash(dest)), b, mode); err != nil {
				return err
			}
		}
		if err = jsonFile(filepath.Join(packageDir, "binary-sha256.json"), integrity); err != nil {
			return err
		}
		pkg := map[string]any{"name": name, "version": aivact.Version, "private": true, "description": "Aivact native executables for " + platform + "/" + cpu, "os": []string{platform}, "cpu": []string{cpu}, "license": "Apache-2.0", "repository": "github:Aivact/Aivact", "files": []string{"bin/", "binary-sha256.json", "LICENSE", "LICENSES/", "NOTICE", "THIRD_PARTY_NOTICES.md", "dependencies.json", "README.md"}}
		if err = jsonFile(filepath.Join(packageDir, "package.json"), pkg); err != nil {
			return err
		}
		if platform == "win32" {
			zipName := strings.TrimSuffix(archiveName, ".tar.gz") + ".zip"
			zipPath := filepath.Join(stage, "windows", zipName)
			if err = makeZip(zipPath, files); err != nil {
				return err
			}
			b, err := os.ReadFile(zipPath)
			if err != nil {
				return err
			}
			key := "64bit"
			if cpu == "arm64" {
				key = "arm64"
			}
			windows[key] = map[string]string{"url": base + zipName, "hash": checksum(b)}
			fmt.Fprintf(&windowsSums, "%s  %s\n", checksum(b), zipName)
		}
	}
	if err = write(filepath.Join(stage, "windows", "SHA256SUMS"), []byte(windowsSums.String()), 0644); err != nil {
		return err
	}
	root := filepath.Join(stage, "npm", "cli")
	bin := map[string]string{}
	for _, cmd := range commands {
		bin[cmd] = "bin/" + cmd + ".cjs"
		if err = write(filepath.Join(root, "bin", cmd+".cjs"), []byte(launcher), 0755); err != nil {
			return err
		}
	}
	pkg := map[string]any{"name": "@aivact/cli", "version": aivact.Version, "private": true, "description": "Aivact native command launcher", "license": "Apache-2.0", "repository": "github:Aivact/Aivact", "homepage": "https://github.com/Aivact/Aivact", "engines": map[string]string{"node": ">=20"}, "bin": bin, "optionalDependencies": deps, "files": []string{"bin/", "LICENSE", "NOTICE", "README.md"}}
	if err = jsonFile(filepath.Join(root, "package.json"), pkg); err != nil {
		return err
	}
	for _, name := range []string{"LICENSE", "NOTICE"} {
		b, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		if err = write(filepath.Join(root, name), b, 0644); err != nil {
			return err
		}
	}
	if err = write(filepath.Join(root, "README.md"), []byte("# Aivact command launcher\n\nUnpublished package candidate. Scope: @aivact. Publisher access must be verified before release.\nInstalls the matching optional native package; no install hooks or runtime downloads.\nKeep optional dependencies enabled. All four commands run the Go implementation.\nSee https://github.com/Aivact/Aivact for configuration and supported scope.\n"), 0644); err != nil {
		return err
	}
	scoop := map[string]any{"version": aivact.Version, "description": "Verify agent data changes against explicit contracts", "homepage": "https://github.com/Aivact/Aivact", "license": "Apache-2.0", "architecture": windows, "bin": []string{"aivact.exe", "aivact-api.exe", "aivact-mcp.exe", "aivact-control.exe"}, "notes": "Unpublished release candidate. Installs executables only; no services or source data are created."}
	if err = jsonFile(filepath.Join(stage, "scoop", "aivact.json"), scoop); err != nil {
		return err
	}
	if err = write(filepath.Join(stage, "homebrew", "aivact.rb"), []byte(formula(base, hashes)), 0644); err != nil {
		return err
	}
	if err = write(filepath.Join(stage, "README.md"), []byte("# Unpublished package candidates\n\nAll npm manifests have private:true. Scope: @aivact. Publisher access must be verified before release.\nHomebrew and Scoop URLs target a planned release, not available downloads.\nRebuild from an approved immutable release revision before publication.\n"), 0644); err != nil {
		return err
	}
	return os.Rename(stage, out)
}
func makeZip(path string, files map[string][]byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(0644)
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err = w.Write(files[name]); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return f.Close()
}
func formula(base string, hashes map[string]string) string {
	var b strings.Builder
	b.WriteString("# Unpublished candidate: release URLs must be verified before distribution.\nrequire \"json\"\n\nclass Aivact < Formula\n  desc \"Verify agent data changes against explicit contracts\"\n  homepage \"https://github.com/Aivact/Aivact\"\n  version \"" + aivact.Version + "\"\n  license \"Apache-2.0\"\n")
	for _, osName := range []string{"darwin", "linux"} {
		block := "on_macos"
		if osName == "linux" {
			block = "on_linux"
		}
		fmt.Fprintf(&b, "  %s do\n", block)
		for _, arch := range []string{"arm64", "amd64"} {
			ab := "on_arm"
			if arch == "amd64" {
				ab = "on_intel"
			}
			t := osName + "_" + arch
			fmt.Fprintf(&b, "    %s do\n      url %q\n      sha256 %q\n    end\n", ab, base+"aivact_"+aivact.Version+"_"+t+".tar.gz", hashes[t])
		}
		b.WriteString("  end\n")
	}
	b.WriteString(`  def install
    bin.install "aivact", "aivact-api", "aivact-mcp", "aivact-control"
    pkgshare.install "LICENSES", "THIRD_PARTY_NOTICES.md", "dependencies.json", "NOTICE"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/aivact --version")
    (testpath/"products.csv").write("id,price\nP001,10.00\n")
    config = {root: ".", state: "state", sources: {products: {kind: "csv", path: "products.csv"}}, recipes: {change: {source: "products", key: "id", updates: {P001: {price: "12.00"}}}}}
    (testpath/"config.json").write(JSON.generate(config))
    task = JSON.parse(shell_output("#{bin}/aivact --config #{testpath}/config.json prepare change"))["task_id"]
    assert_equal "failed", JSON.parse(shell_output("#{bin}/aivact --config #{testpath}/config.json verify #{task}", 1))["status"]
    File.write(testpath/"products.csv", "id,price\nP001,12.00\n")
    assert_equal "passed", JSON.parse(shell_output("#{bin}/aivact --config #{testpath}/config.json verify #{task}"))["status"]
    File.delete(testpath/"products.csv")
    assert_equal "unknown", JSON.parse(shell_output("#{bin}/aivact --config #{testpath}/config.json verify #{task}", 2))["status"]
  end
end
`)
	return b.String()
}

const launcher = `#!/usr/bin/env node
'use strict';
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const {spawnSync} = require('node:child_process');
const {constants} = require('node:os');
const supported = new Set(['darwin-x64','darwin-arm64','linux-x64','linux-arm64','win32-x64','win32-arm64']);
const target = process.platform + '-' + process.arch;
const command = path.basename(__filename, '.cjs');
function fail(message) { console.error('Aivact: ' + message); process.exit(2); }
if (!supported.has(target)) fail('unsupported platform ' + target);
let native;
try { native = require.resolve('@aivact/cli-' + target + '/package.json'); }
catch { fail('matching native package is missing. Reinstall with optional dependencies enabled.'); }
try {
  const expectedVersion = require('../package.json').version;
  if (JSON.parse(fs.readFileSync(native, 'utf8')).version !== expectedVersion) fail('native package version mismatch');
} catch { fail('package version metadata is unreadable'); }
const executable = command + (process.platform === 'win32' ? '.exe' : '');
const root = path.dirname(native);
let binary;
try {
  binary = path.join(root, 'bin', executable);
  const sums = JSON.parse(fs.readFileSync(path.join(root, 'binary-sha256.json'), 'utf8'));
  const actual = crypto.createHash('sha256').update(fs.readFileSync(binary)).digest('hex');
  if (actual !== sums[executable]) fail('native executable checksum mismatch');
} catch { fail('native package is incomplete or unreadable'); }
const result = spawnSync(binary, process.argv.slice(2), {stdio: 'inherit', shell: false});
if (result.error) fail('could not start native executable');
process.exit(result.status === null ? 128 + (constants.signals[result.signal] || 1) : result.status);
`
