package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadLimits(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "data")
	_ = os.WriteFile(p, []byte("12345"), 0600)
	if _, e := Read(d, "data", 4); e == nil {
		t.Fatal("limit ignored")
	}
	if _, e := Read(d, ".", 10); e == nil {
		t.Fatal("directory accepted")
	}
	if _, e := Read(d, "data", 5); e != nil {
		t.Fatal(e)
	}
	if e := Publish(d, "../escape", nil); e == nil {
		t.Fatal("escape")
	}
	if e := Publish(d, "big", make([]byte, MaxStateBytes+1)); e == nil {
		t.Fatal("oversize")
	}
}
