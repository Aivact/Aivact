// release builds deterministic archives with embedded schemas, licenses and dependency inventory.
package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/Aivact/Aivact/internal/distribution"
	"github.com/Aivact/Aivact/internal/publication"
	"github.com/Aivact/Aivact/pkg/aivact"
)

func main() {
	targets := flag.String("targets", runtime.GOOS+"/"+runtime.GOARCH, "Comma-separated os/arch targets")
	out := flag.String("out", "dist", "Output directory")
	flag.Parse()
	if e := run(*targets, *out); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
func run(targets, out string) error {
	problems, e := publication.Git(".")
	if e != nil {
		return e
	}
	if len(problems) > 0 {
		return fmt.Errorf("publication check failed: %s", strings.Join(problems, "; "))
	}
	if e = os.MkdirAll(out, 0700); e != nil {
		return e
	}
	metadata, e := distribution.Metadata()
	if e != nil {
		return e
	}
	checksums := []string{}
	for _, target := range strings.Split(targets, ",") {
		parts := strings.Split(target, "/")
		if len(parts) != 2 {
			return fmt.Errorf("invalid target %q", target)
		}
		valid := map[string]bool{"linux/amd64": true, "linux/arm64": true, "darwin/amd64": true, "darwin/arm64": true, "windows/amd64": true, "windows/arm64": true}
		if !valid[target] {
			return fmt.Errorf("unsupported release target %q", target)
		}
		stage, e := os.MkdirTemp(out, ".release-")
		if e != nil {
			return e
		}
		e = func() error {
			defer os.RemoveAll(stage)
			files := map[string][]byte{}
			for k, v := range metadata {
				files[k] = v
			}
			for _, name := range []string{"aivact", "aivact-mcp", "aivact-api", "aivact-control"} {
				exe := name
				if parts[0] == "windows" {
					exe += ".exe"
				}
				dest := filepath.Join(stage, exe)
				cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -buildid=", "-o", dest, "./cmd/"+name)
				cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+parts[0], "GOARCH="+parts[1])
				if b, e := cmd.CombinedOutput(); e != nil {
					return fmt.Errorf("build %s: %v\n%s", target, e, b)
				}
				data, e := os.ReadFile(dest)
				if e != nil {
					return e
				}
				files[exe] = data
			}
			name := "aivact_" + aivact.Version + "_" + parts[0] + "_" + parts[1] + ".tar.gz"
			dest := filepath.Join(out, name)
			f, e := os.Create(dest)
			if e != nil {
				return e
			}
			gz := gzip.NewWriter(f)
			tw := tar.NewWriter(gz)
			keys := make([]string, 0, len(files))
			for k := range files {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				data := files[k]
				mode := int64(0644)
				if k == "aivact" || k == "aivact-mcp" || k == "aivact-api" || k == "aivact-control" || strings.HasSuffix(k, ".exe") {
					mode = 0755
				}
				if e = tw.WriteHeader(&tar.Header{Name: k, Mode: mode, Size: int64(len(data)), ModTime: time.Unix(0, 0), Format: tar.FormatPAX}); e != nil {
					f.Close()
					return e
				}
				if _, e = tw.Write(data); e != nil {
					f.Close()
					return e
				}
			}
			if e = tw.Close(); e != nil {
				f.Close()
				return e
			}
			if e = gz.Close(); e != nil {
				f.Close()
				return e
			}
			if e = f.Close(); e != nil {
				return e
			}
			if e = publication.Archive(dest); e != nil {
				return e
			}
			data, e := os.ReadFile(dest)
			if e != nil {
				return e
			}
			checksums = append(checksums, fmt.Sprintf("%x  %s", sha256.Sum256(data), name))
			fmt.Println("Built and inspected", name)
			return nil
		}()
		if e != nil {
			return e
		}
	}
	sort.Strings(checksums)
	return os.WriteFile(filepath.Join(out, "SHA256SUMS"), []byte(strings.Join(checksums, "\n")+"\n"), 0644)
}
