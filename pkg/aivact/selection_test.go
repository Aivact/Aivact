package aivact

import (
	"context"
	"encoding/json"
	"github.com/Aivact/Aivact/internal/testutil"
	"os"
	"testing"
)

func TestScopedVerification(t *testing.T) {
	f := testutil.New(t)
	b, e := os.ReadFile(f.Config)
	if e != nil {
		t.Fatal(e)
	}
	var c map[string]any
	if e = json.Unmarshal(b, &c); e != nil {
		t.Fatal(e)
	}
	sources := c["sources"].(map[string]any)
	recipe := c["recipes"].(map[string]any)["update"].(map[string]any)
	src := sources[recipe["source"].(string)].(map[string]any)
	src["selection"] = map[string]any{"key": "id", "values": []any{"P001"}}
	save := func() {
		b, _ := json.Marshal(c)
		if e := os.WriteFile(f.Config, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	save()
	v, id := prepare(t, f)
	f.Write(t, "id,price,name\nP001,49.90,First\nP002,99.00,Concurrent change\n")
	verify(t, v, id, "passed")
	f.Write(t, "id,price,name\nP002,99.00,Concurrent change\n")
	verify(t, v, id, "failed")
	f.Write(t, "id,price,name\nP001,49.90,First\nP001,49.90,First\n")
	verify(t, v, id, "unknown")
	src["selection"] = map[string]any{"key": "id", "values": []any{"P001", "P002"}}
	save()
	changed, e := NewVerifier(f.Config, false)
	if e != nil {
		t.Fatal(e)
	}
	r, e := changed.Verify(context.Background(), id, nil)
	if e != nil || r["status"] != "unknown" {
		t.Fatalf("scope change accepted: %v %v", r, e)
	}
	src["selection"] = map[string]any{"key": "id", "values": []any{"P002"}}
	save()
	if ValidateConfig(f.Config) == nil {
		t.Fatal("out of scope recipe accepted")
	}
}
