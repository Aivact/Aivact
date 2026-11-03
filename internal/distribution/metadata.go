// Package distribution assembles reviewed license texts and a pinned module inventory.
package distribution

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Aivact/Aivact/pkg/aivact"
)

type module struct {
	Path, Version, Sum, Dir string
	Main                    bool
}

func Metadata() (map[string][]byte, error) {
	// The inventory covers the selected module graph, including lazy/test modules.
	// Fetch pinned archives as well as go.mod files so their actual notices are present.
	if b, e := exec.Command("go", "mod", "download", "all").CombinedOutput(); e != nil {
		return nil, fmt.Errorf("module download failed: %w\n%s", e, b)
	}
	metadata := map[string][]byte{}
	for _, n := range []string{"LICENSE", "NOTICE", "README.md", "THIRD_PARTY_NOTICES.md"} {
		b, e := os.ReadFile(n)
		if e != nil {
			return nil, e
		}
		metadata[n] = b
	}
	cmd := exec.Command("go", "list", "-m", "-json", "all")
	b, e := cmd.Output()
	if e != nil {
		return nil, fmt.Errorf("dependency inventory failed: %w", e)
	}
	d := json.NewDecoder(bytes.NewReader(b))
	inventory := []map[string]string{}
	for {
		var m module
		e = d.Decode(&m)
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		if m.Main {
			continue
		}
		inventory = append(inventory, map[string]string{"module": m.Path, "version": m.Version, "sum": m.Sum})
		if m.Dir == "" {
			return nil, fmt.Errorf("module %s unavailable; run go mod download", m.Path)
		}
		entries, e := os.ReadDir(m.Dir)
		if e != nil {
			return nil, e
		}
		found := false
		for _, entry := range entries {
			upper := strings.ToUpper(entry.Name())
			if entry.IsDir() || !(strings.HasPrefix(upper, "LICENSE") || strings.HasPrefix(upper, "COPYING") || strings.HasPrefix(upper, "NOTICE")) {
				continue
			}
			data, e := os.ReadFile(filepath.Join(m.Dir, entry.Name()))
			if e != nil {
				return nil, e
			}
			metadata["LICENSES/"+strings.ReplaceAll(m.Path, "/", "_")+"@"+m.Version+"/"+entry.Name()] = data
			found = true
		}
		if !found {
			return nil, fmt.Errorf("no license file found for %s", m.Path)
		}
	}
	// Go's runtime is linked into every executable and has its own BSD license.
	cmd = exec.Command("go", "env", "GOROOT")
	b, e = cmd.Output()
	if e != nil {
		return nil, e
	}
	b, e = os.ReadFile(filepath.Join(strings.TrimSpace(string(b)), "LICENSE"))
	if e != nil {
		return nil, e
	}
	metadata["LICENSES/Go/LICENSE"] = b
	metadata["dependencies.json"], e = json.MarshalIndent(map[string]any{"aivact": aivact.Version, "toolchain": runtime.Version(), "modules": inventory}, "", "  ")
	if e != nil {
		return nil, e
	}
	return metadata, nil
}
