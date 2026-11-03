// Package storage bounds filesystem access and publishes private contracts atomically.
package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

const MaxStateBytes = 32_000_000

var ErrFile = errors.New("File is unavailable, changed, outside the source root or exceeds its limit")

func ID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic("random source unavailable")
	}
	return hex.EncodeToString(b)
}

func Read(rootPath, name string, limit int64) ([]byte, error) {
	root, e := os.OpenRoot(rootPath)
	if e != nil {
		return nil, ErrFile
	}
	defer root.Close()
	if filepath.IsAbs(name) {
		name, e = filepath.Rel(rootPath, name)
		if e != nil {
			return nil, ErrFile
		}
	}
	before, e := root.Lstat(name)
	if e != nil || !before.Mode().IsRegular() {
		return nil, ErrFile
	}
	f, e := root.OpenFile(name, os.O_RDONLY|safeFlags, 0)
	if e != nil {
		return nil, ErrFile
	}
	defer f.Close()
	a, e := f.Stat()
	if e != nil || !a.Mode().IsRegular() || !os.SameFile(before, a) || a.Size() > limit {
		return nil, ErrFile
	}
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil || int64(len(b)) > limit {
		return nil, ErrFile
	}
	z, e := f.Stat()
	if e != nil || !os.SameFile(a, z) || a.Size() != z.Size() || !a.ModTime().Equal(z.ModTime()) {
		return nil, ErrFile
	}
	return b, nil
}

func State(path string, create bool) error {
	if create {
		if e := os.MkdirAll(path, 0700); e != nil {
			return ErrFile
		}
	}
	s, e := os.Stat(path)
	if e != nil || !s.IsDir() {
		return errors.New("Prepared state directory is unavailable")
	}
	if runtime.GOOS != "windows" && s.Mode().Perm()&0077 != 0 {
		return errors.New("State directory must be accessible only to its owner")
	}
	return nil
}

// Publish never replaces an existing task. The directory must be operator-controlled.
func Publish(dir, name string, data []byte) error {
	if len(data) > MaxStateBytes {
		return ErrFile
	}
	if filepath.Base(name) != name {
		return ErrFile
	}
	r, e := os.OpenRoot(dir)
	if e != nil {
		return ErrFile
	}
	defer r.Close()
	tmp := ".preparing-" + ID()
	f, e := r.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return ErrFile
	}
	defer r.Remove(tmp)
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil || ce != nil {
		return ErrFile
	}
	if e = r.Link(tmp, name); e != nil {
		return ErrFile
	}
	// Directory sync is unsupported on some platforms; file data is already synced.
	if d, e := r.Open("."); e == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// DatabasePath validates a SQLite filename before its driver opens it. Operators must
// keep the directory tree immutable to untrusted writers for the duration of the read.
func DatabasePath(root, name string) (string, error) {
	var err error
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", ErrFile
	}
	if !filepath.IsAbs(name) {
		name = filepath.Join(root, name)
	}
	info, e := os.Lstat(name)
	if e != nil || !info.Mode().IsRegular() {
		return "", ErrFile
	}
	real, e := filepath.EvalSymlinks(name)
	if e != nil {
		return "", ErrFile
	}
	rel, e := filepath.Rel(root, real)
	if e != nil || !filepath.IsLocal(rel) {
		return "", ErrFile
	}
	return real, nil
}
