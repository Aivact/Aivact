package aivact

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/Aivact/Aivact/internal/jsonutil"
	"github.com/Aivact/Aivact/internal/storage"
	"github.com/Aivact/Aivact/internal/testutil"
	"github.com/Aivact/Aivact/schemas"
)

func prepare(t testing.TB, f *testutil.Fixture) (*Verifier, string) {
	t.Helper()
	v, e := NewVerifier(f.Config, true)
	if e != nil {
		t.Fatal(e)
	}
	p, e := v.Prepare(context.Background(), "update")
	if e != nil {
		t.Fatal(e)
	}
	return v, p["task_id"].(string)
}
func verify(t testing.TB, v *Verifier, id, want string) Report {
	t.Helper()
	r, e := v.Verify(context.Background(), id, nil)
	if e != nil {
		t.Fatal(e)
	}
	if r["status"] != want {
		t.Fatalf("wanted %s: %#v", want, r)
	}
	b, _ := json.Marshal(r)
	x, _ := jsonutil.Decode(b)
	if e = schemas.Validate("report", x); e != nil {
		t.Fatal(e)
	}
	return r
}

func TestExactUpdate(t *testing.T) {
	cases := []struct{ name, rows, status string }{
		{"unchanged", "P001,10.00,First\nP002,20.00,Second\n", "failed"},
		{"correct_reordered", "P002,20.00,Second\nP001,49.90,First\n", "passed"},
		{"wrong_value", "P001,49.91,First\nP002,20.00,Second\n", "failed"},
		{"unrequested_change", "P001,49.90,Changed\nP002,20.00,Second\n", "failed"},
		{"missing", "P001,49.90,First\n", "failed"},
		{"extra", "P001,49.90,First\nP002,20.00,Second\nP003,1,Third\n", "failed"},
		{"duplicate", "P001,49.90,First\nP001,20.00,Second\n", "unknown"},
		{"empty_key", ",49.90,First\n", "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := testutil.New(t)
			v, id := prepare(t, f)
			f.Write(t, "id,price,name\n"+tc.rows)
			verify(t, v, id, tc.status)
		})
	}
}
func TestMalformedObservations(t *testing.T) {
	for _, s := range []string{"", "id,id\nA,B\n", "id,,name\nA,B,C\n", "id,price,name\nP001,49.90\n", "id,price,name\nP001,49.90,First,Extra\n", "id,price,name\nP001,\"bad,First\n", "id,price,name\n"} {
		t.Run(fmt.Sprint(len(s), s[:min(4, len(s))]), func(t *testing.T) {
			f := testutil.New(t)
			v, id := prepare(t, f)
			f.Write(t, s)
			verify(t, v, id, "unknown")
		})
	}
}
func TestPrivacyAndFrozenRecipe(t *testing.T) {
	f := testutil.New(t)
	v, id := prepare(t, f)
	r := verify(t, v, id, "failed")
	b, _ := json.Marshal(r)
	for _, s := range []string{"P001", "49.90", "First", "price"} {
		if strings.Contains(string(b), s) {
			t.Fatalf("summary leaked %s", s)
		}
	}
	yes := true
	r, e := v.Verify(context.Background(), id, &yes)
	if e != nil {
		t.Fatal(e)
	}
	b, _ = json.Marshal(r)
	if !strings.Contains(string(b), "49.90") {
		t.Fatal("full evidence missing")
	}
	f.Document["recipes"].(map[string]any)["update"].(map[string]any)["updates"] = map[string]any{"P001": map[string]any{"price": "1"}}
	f.Save(t)
	v, e = NewVerifier(f.Config, false)
	if e != nil {
		t.Fatal(e)
	}
	f.Write(t, "id,price,name\nP001,49.90,First\nP002,20.00,Second\n")
	verify(t, v, id, "passed")
}
func TestContractRejection(t *testing.T) {
	for _, tc := range []string{"tamper", "version", "canonicalization", "schema", "id", "missing", "source", "root", "duplicate_json"} {
		t.Run(tc, func(t *testing.T) {
			f := testutil.New(t)
			v, id := prepare(t, f)
			path := filepath.Join(f.State, id+".json")
			b, _ := os.ReadFile(path)
			x, _ := jsonutil.Decode(b)
			env := x.(map[string]any)
			task := env["task"].(map[string]any)
			switch tc {
			case "tamper":
				task["expected"].(map[string]any)["P001"].(map[string]any)["price"] = "99"
			case "version":
				task["schema_version"] = 1
				env["sha256"], _ = jsonutil.Hash(task)
			case "canonicalization":
				task["canonicalization"] = "other"
				env["sha256"], _ = jsonutil.Hash(task)
			case "schema":
				task["extra"] = true
				env["sha256"], _ = jsonutil.Hash(task)
			case "id":
				task["id"] = strings.Repeat("a", 32)
				env["sha256"], _ = jsonutil.Hash(task)
			case "missing":
				id = strings.Repeat("0", 32)
			case "source":
				v.config["sources"].(map[string]any)["products"] = map[string]any{"kind": "csv", "path": "else.csv"}
			case "root":
				v.root = t.TempDir()
			}
			b, _ = jsonutil.Canonical(env)
			if tc == "duplicate_json" {
				b = []byte(`{"task":{},"task":{}}`)
			}
			if e := os.WriteFile(path, b, 0600); e != nil {
				t.Fatal(e)
			}
			verify(t, v, id, "unknown")
		})
	}
	f := testutil.New(t)
	v, id := prepare(t, f)
	for _, bad := range []string{"../secret", "ABC", id + "\n"} {
		if _, e := v.Verify(context.Background(), bad, nil); e != ErrTaskID {
			t.Fatal("invalid ID accepted")
		}
	}
}
func TestConfigAndUpdates(t *testing.T) {
	for _, tc := range []string{"unknown_field", "wrong_bool", "no_source", "bad_timeout", "empty_updates", "empty_changes", "change_key", "new_field", "missing_record"} {
		t.Run(tc, func(t *testing.T) {
			f := testutil.New(t)
			r := f.Document["recipes"].(map[string]any)["update"].(map[string]any)
			switch tc {
			case "unknown_field":
				f.Document["private-secret"] = "hidden"
			case "wrong_bool":
				f.Document["include_evidence_values"] = "yes"
			case "no_source":
				r["source"] = "absent"
			case "bad_timeout":
				f.Source(map[string]any{"kind": "http", "url": "https://example.invalid", "timeout_seconds": 0})
			case "empty_updates":
				r["updates"] = map[string]any{}
			case "empty_changes":
				r["updates"] = map[string]any{"P001": map[string]any{}}
			case "change_key":
				r["updates"] = map[string]any{"P001": map[string]any{"id": "new"}}
			case "new_field":
				r["updates"] = map[string]any{"P001": map[string]any{"extra": "new"}}
			case "missing_record":
				r["updates"] = map[string]any{"missing": map[string]any{"price": "2"}}
			}
			f.Save(t)
			v, e := NewVerifier(f.Config, true)
			if tc == "change_key" || tc == "new_field" || tc == "missing_record" {
				if e != nil {
					t.Fatal(e)
				}
				_, e = v.Prepare(context.Background(), "update")
			} else {
				if _, se := os.Stat(f.State); !os.IsNotExist(se) {
					t.Fatal("invalid config created state")
				}
			}
			if e == nil {
				t.Fatal("accepted invalid input")
			}
			if strings.Contains(e.Error(), "hidden") {
				t.Fatal("error leaked config")
			}
		})
	}
	f := testutil.New(t)
	if e := ValidateConfig(f.Config); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(f.State); !os.IsNotExist(e) {
		t.Fatal("validation created state")
	}
}

func TestProjectedConfiguration(t *testing.T) {
	f := testutil.New(t)
	link := filepath.Join(f.Dir, "projected.json")
	if e := os.Symlink(f.Config, link); e != nil {
		t.Skip(e)
	}
	if e := ValidateConfig(link); e != nil {
		t.Fatal("projected ConfigMap rejected", e)
	}
}
func TestPrivateAtomicState(t *testing.T) {
	f := testutil.New(t)
	v, _ := prepare(t, f)
	var wg sync.WaitGroup
	ids := make(chan string, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, e := v.Prepare(context.Background(), "update")
			if e != nil {
				t.Error(e)
				return
			}
			ids <- p["task_id"].(string)
		}()
	}
	wg.Wait()
	close(ids)
	seen := map[string]bool{}
	for id := range ids {
		if seen[id] {
			t.Fatal("duplicate")
		}
		seen[id] = true
		verify(t, v, id, "failed")
	}
	if len(seen) != 12 {
		t.Fatal("missing contracts")
	}
	entries, _ := os.ReadDir(f.State)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".preparing") {
			t.Fatal("temporary leaked")
		}
		if runtime.GOOS != "windows" {
			s, _ := e.Info()
			if s.Mode().Perm() != 0600 {
				t.Fatal("insecure contract")
			}
		}
	}
	p := filepath.Join(f.State, "collision.json")
	if e := storage.Publish(f.State, "collision.json", []byte("one")); e != nil {
		t.Fatal(e)
	}
	if e := storage.Publish(f.State, "collision.json", []byte("two")); e == nil {
		t.Fatal("overwrote")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "one" {
		t.Fatal("corrupted")
	}
	if runtime.GOOS != "windows" {
		if e := os.Chmod(f.State, 0755); e != nil {
			t.Fatal(e)
		}
		if _, e := NewVerifier(f.Config, false); e == nil {
			t.Fatal("accepted insecure state")
		}
	}
}
func TestPathsAndCancellation(t *testing.T) {
	for _, tc := range []string{"escape", "absolute_escape", "symlink", "state_symlink"} {
		t.Run(tc, func(t *testing.T) {
			f := testutil.New(t)
			v, id := prepare(t, f)
			outside := filepath.Join(t.TempDir(), "secret.csv")
			_ = os.WriteFile(outside, []byte("id,price,name\nP001,49.90,First\n"), 0600)
			if tc == "state_symlink" {
				p := filepath.Join(f.State, id+".json")
				_ = os.Remove(p)
				if e := os.Symlink(outside, p); e != nil {
					t.Skip(e)
				}
				verify(t, v, id, "unknown")
				return
			}
			path := outside
			if tc == "escape" {
				path, _ = filepath.Rel(f.Dir, outside)
			}
			if tc == "symlink" {
				path = "link.csv"
				if e := os.Symlink(outside, filepath.Join(f.Dir, path)); e != nil {
					t.Skip(e)
				}
			}
			f.Source(map[string]any{"kind": "csv", "path": path})
			f.Save(t)
			v, e := NewVerifier(f.Config, true)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = v.Prepare(context.Background(), "update"); e == nil {
				t.Fatal("escaped root")
			}
		})
	}
	f := testutil.New(t)
	v, id := prepare(t, f)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r, e := v.Verify(ctx, id, nil)
	if e != nil || r["status"] != "unknown" {
		t.Fatal("cancel ignored")
	}
}
func FuzzExactUpdate(f *testing.F) {
	f.Add("First", "Second", uint8(3))
	f.Add("Ω <é>", "🚀", uint8(10))
	f.Add("\xd4", "\x94", uint8(0)) // Separate invalid strings can form valid UTF-8 when joined.
	f.Fuzz(func(t *testing.T, a, b string, n uint8) {
		if !utf8.ValidString(a) || !utf8.ValidString(b) || strings.ContainsAny(a+b, ",\r\n\"") || len(a+b) > 1024 {
			return
		}
		fx := testutil.New(t)
		count := int(n)%25 + 2
		var before, after strings.Builder
		before.WriteString("id,price,name\n")
		after.WriteString("id,price,name\n")
		for i := 1; i <= count; i++ {
			name := a
			if i > 1 {
				name = b
			}
			fmt.Fprintf(&before, "P%03d,10.00,%s\n", i, name)
		}
		fx.Write(t, before.String())
		v, id := prepare(t, fx)
		for i := count; i >= 1; i-- {
			price := "10.00"
			if i == 1 {
				price = "49.90"
			}
			name := a
			if i > 1 {
				name = b
			}
			fmt.Fprintf(&after, "P%03d,%s,%s\n", i, price, name)
		}
		fx.Write(t, after.String())
		verify(t, v, id, "passed")
		fx.Write(t, strings.Replace(after.String(), "49.90", "WRONG", 1))
		verify(t, v, id, "failed")
	})
}
func TestCSVEmbeddedNewlinePreservation(t *testing.T) {
	f := testutil.New(t)
	f.Write(t, "id,price,name\r\nP001,10.00,\"First\r\nName\"\r\nP002,20.00,Second\r\n")
	v, id := prepare(t, f)
	f.Write(t, "id,price,name\r\nP001,49.90,\"First\r\nName\"\r\nP002,20.00,Second\r\n")
	verify(t, v, id, "passed")
	f.Write(t, "id,price,name\nP001,49.90,\"First\nName\"\nP002,20.00,Second\n")
	verify(t, v, id, "failed")
}

func BenchmarkVerify10000(b *testing.B) {
	f := testutil.New(b)
	var rows strings.Builder
	rows.WriteString("id,price,name\n")
	for i := 1; i <= 10000; i++ {
		fmt.Fprintf(&rows, "P%03d,10.00,Product\n", i)
	}
	f.Write(b, rows.String())
	v, id := prepare(b, f)
	f.Write(b, strings.Replace(rows.String(), "P001,10.00", "P001,49.90", 1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r, e := v.Verify(context.Background(), id, nil)
		if e != nil || r["status"] != "passed" {
			b.Fatal("verification failed", e)
		}
	}
}
