// Package testutil contains synthetic fixtures only. It never accesses the private lab.
package testutil

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type Fixture struct {
	Dir, Config, CSV, State string
	Document                map[string]any
}

func New(t testing.TB) *Fixture {
	t.Helper()
	d := t.TempDir()
	f := &Fixture{Dir: d, Config: filepath.Join(d, "config.json"), CSV: filepath.Join(d, "products.csv"), State: filepath.Join(d, "state")}
	f.Document = map[string]any{"root": ".", "state": "state", "sources": map[string]any{"products": map[string]any{"kind": "csv", "path": "products.csv"}}, "recipes": map[string]any{"update": map[string]any{"source": "products", "key": "id", "updates": map[string]any{"P001": map[string]any{"price": "49.90"}}}}}
	f.Save(t)
	f.Write(t, "id,price,name\nP001,10.00,First\nP002,20.00,Second\n")
	return f
}
func (f *Fixture) Save(t testing.TB) {
	t.Helper()
	b, e := json.Marshal(f.Document)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(f.Config, b, 0600); e != nil {
		t.Fatal(e)
	}
}
func (f *Fixture) Write(t testing.TB, data string) {
	t.Helper()
	if e := os.WriteFile(f.CSV, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
}
func (f *Fixture) Source(s map[string]any) { f.Document["sources"].(map[string]any)["products"] = s }
