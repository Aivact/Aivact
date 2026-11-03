//go:build unix

package storage

import (
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestFIFODoesNotBlock(t *testing.T) {
	d := t.TempDir()
	if e := unix.Mkfifo(filepath.Join(d, "fifo"), 0600); e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	if _, e := Read(d, "fifo", 10); e == nil {
		t.Fatal("fifo accepted")
	}
	if time.Since(start) > time.Second {
		t.Fatal("blocked")
	}
}
