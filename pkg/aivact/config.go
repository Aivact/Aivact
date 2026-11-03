package aivact

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/Aivact/Aivact/internal/jsonutil"
	"github.com/Aivact/Aivact/internal/storage"
	"github.com/Aivact/Aivact/schemas"
)

var ErrConfig = errors.New("Configuration does not match published schema or source references")

// ValidateConfig validates without creating a state directory or reading a source.
func ValidateConfig(path string) error { _, _, _, e := loadConfig(path); return e }

func loadConfig(path string) (map[string]any, string, string, error) {
	path, e := filepath.Abs(path)
	if e != nil {
		return nil, "", "", ErrConfig
	}
	// Operator configuration may be a Kubernetes projected ConfigMap symlink.
	path, e = filepath.EvalSymlinks(path)
	if e != nil {
		return nil, "", "", ErrConfig
	}
	b, e := storage.Read(filepath.Dir(path), filepath.Base(path), 1_000_000)
	if e != nil {
		return nil, "", "", ErrConfig
	}
	v, e := jsonutil.Decode(b)
	if e != nil || schemas.Validate("config", v) != nil {
		return nil, "", "", ErrConfig
	}
	c := v.(map[string]any)
	sources := c["sources"].(map[string]any)
	for _, r := range c["recipes"].(map[string]any) {
		recipe := r.(map[string]any)
		source, ok := sources[recipe["source"].(string)].(map[string]any)
		if !ok {
			return nil, "", "", ErrConfig
		}
		if operationScope(recipe, source) != nil {
			return nil, "", "", ErrConfig
		}
	}
	resolve := func(p string) (string, error) {
		if !filepath.IsAbs(p) {
			p = filepath.Join(filepath.Dir(path), p)
		}
		p = filepath.Clean(p)
		return resolveMissing(p)
	}
	root, e := resolve(c["root"].(string))
	if e != nil {
		return nil, "", "", ErrConfig
	}
	state, e := resolve(c["state"].(string))
	if e != nil {
		return nil, "", "", ErrConfig
	}
	return c, root, state, nil
}

// Resolve existing ancestors while permitting a not-yet-created state directory.
func resolveMissing(path string) (string, error) {
	p, e := filepath.EvalSymlinks(path)
	if e == nil {
		return p, nil
	}
	if !os.IsNotExist(e) {
		return "", e
	}
	parent := filepath.Dir(path)
	if parent == path {
		return "", e
	}
	p, e = resolveMissing(parent)
	if e != nil {
		return "", e
	}
	return filepath.Join(p, filepath.Base(path)), nil
}
