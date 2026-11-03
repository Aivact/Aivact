package aivact

import (
	"context"
	"github.com/Aivact/Aivact/internal/testutil"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRecordOperations(t *testing.T) {
	cases := []struct {
		name                  string
		ops                   map[string]any
		before, after, status string
	}{
		{"insert_empty", map[string]any{"inserts": []any{map[string]any{"id": "P003", "price": "1", "name": "Third"}}}, "", "P003,1,Third\n", "passed"},
		{"insert_wrong", map[string]any{"inserts": []any{map[string]any{"id": "P003", "price": "1", "name": "Third"}}}, "", "P003,2,Third\n", "failed"},
		{"delete_all", map[string]any{"deletes": []any{"P001"}}, "P001,10,First\n", "", "passed"},
		{"delete_pending", map[string]any{"deletes": []any{"P001"}}, "P001,10,First\n", "P001,10,First\n", "failed"},
		{"rename", map[string]any{"renames": map[string]any{"P001": "P003"}}, "P001,10,First\n", "P003,10,First\n", "passed"},
		{"rename_extra_field_change", map[string]any{"renames": map[string]any{"P001": "P003"}}, "P001,10,First\n", "P003,10,Changed\n", "failed"},
		{"rename_old_remains", map[string]any{"renames": map[string]any{"P001": "P003"}}, "P001,10,First\n", "P001,10,First\nP003,10,First\n", "failed"},
		{"delete_unapproved", map[string]any{"deletes": []any{"P001"}}, "P001,10,First\nP002,20,Second\n", "", "failed"},
		{"mixed", map[string]any{"deletes": []any{"P001"}, "renames": map[string]any{"P002": "P004"}, "inserts": []any{map[string]any{"id": "P003", "price": "1", "name": "Third"}}}, "P001,10,First\nP002,20,Second\n", "P004,20,Second\nP003,1,Third\n", "passed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := testutil.New(t)
			r := map[string]any{"source": "products", "key": "id"}
			for k, x := range tc.ops {
				r[k] = x
			}
			f.Document["recipes"].(map[string]any)["update"] = r
			f.Save(t)
			f.Write(t, "id,price,name\n"+tc.before)
			v, id := prepare(t, f)
			f.Write(t, "id,price,name\n"+tc.after)
			report := verify(t, v, id, tc.status)
			if report["rule_version"] != RecordRuleVersion || report["status_code"] != StatusCode(tc.status) {
				t.Fatal(report)
			}
			// Repeated verification observes the same state without executing a write.
			verify(t, v, id, tc.status)
			f.Write(t, "id,id\nA,A\n")
			report = verify(t, v, id, "unknown")
			if report["status_code"] != StatusUnknown {
				t.Fatal(report)
			}
		})
	}
}
func TestRecordOperationRejections(t *testing.T) {
	for _, ops := range []map[string]any{
		{"inserts": []any{map[string]any{"id": "P001"}}},
		{"inserts": []any{map[string]any{"id": "P003"}, map[string]any{"id": "P003"}}},
		{"inserts": []any{map[string]any{"name": "missing key"}}},
		{"deletes": []any{"absent"}},
		{"renames": map[string]any{"P001": "P002"}},
		{"renames": map[string]any{"P001": "P003", "P002": "P003"}},
		{"renames": map[string]any{"P001": "P003"}, "deletes": []any{"P001"}},
		{"renames": map[string]any{"P001": "P003"}, "inserts": []any{map[string]any{"id": "P003"}}},
	} {
		f := testutil.New(t)
		r := map[string]any{"source": "products", "key": "id"}
		for k, x := range ops {
			r[k] = x
		}
		f.Document["recipes"].(map[string]any)["update"] = r
		f.Save(t)
		v, e := NewVerifier(f.Config, true)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = v.Prepare(context.Background(), "update"); e == nil {
			t.Fatalf("accepted %#v", ops)
		}
	}
}
func TestRecordSelectionRequiresDestinations(t *testing.T) {
	f := testutil.New(t)
	f.Source(map[string]any{"kind": "csv", "path": "products.csv", "selection": map[string]any{"key": "id", "values": []any{"P001"}}})
	f.Document["recipes"].(map[string]any)["update"] = map[string]any{"source": "products", "key": "id", "renames": map[string]any{"P001": "P003"}}
	f.Save(t)
	if ValidateConfig(f.Config) == nil {
		t.Fatal("rename escaped scope")
	}
}

func TestStatusCodesAndRecordCounts(t *testing.T) {
	f := testutil.New(t)
	r := map[string]any{"source": "products", "key": "id", "deletes": []any{"P001"}, "renames": map[string]any{"P002": "P003"}}
	f.Document["recipes"].(map[string]any)["update"] = r
	f.Save(t)
	v, id := prepare(t, f)
	report := verify(t, v, id, "failed")
	counts := report["record_operations"].(map[string]any)
	if counts["incomplete_deletes"] != 1 || counts["incomplete_renames"] != 1 || report["status_code"] != 1 {
		t.Fatal(report)
	}
	f.Write(t, "id,price,name\nP003,20.00,Second\n")
	report = verify(t, v, id, "passed")
	counts = report["record_operations"].(map[string]any)
	if counts["completed_deletes"] != 1 || counts["completed_renames"] != 1 || report["status_code"] != 0 {
		t.Fatal(report)
	}
	if StatusCode("unrecognized") != 2 {
		t.Fatal("unknown status did not fail closed")
	}
}

// FuzzRecordLifecycle checks acceptance and collateral-change rejection through
// real persisted contracts, including empty baselines and reordered records.
func FuzzRecordLifecycle(f *testing.F) {
	f.Add("Widget", uint8(0))
	f.Add("Ω", uint8(2))
	f.Add("empty", uint8(4))
	f.Add("delete-all", uint8(7))
	f.Fuzz(func(t *testing.T, value string, mode uint8) {
		if !utf8.ValidString(value) || len(value) > 256 || strings.ContainsAny(value, ",\r\n\"") {
			return
		}
		fx := testutil.New(t)
		recipe := map[string]any{"source": "products", "key": "id"}
		before := "P001,10," + value + "\n"
		after := ""
		switch mode % 3 {
		case 0:
			before = ""
			after = "P003,10," + value + "\n"
			recipe["inserts"] = []any{map[string]any{"id": "P003", "price": "10", "name": value}}
		case 1:
			recipe["deletes"] = []any{"P001"}
		case 2:
			recipe["renames"] = map[string]any{"P001": "P003"}
			after = "P003,10," + value + "\n"
		}
		fx.Document["recipes"].(map[string]any)["update"] = recipe
		fx.Save(t)
		keep := "KEEP,20,untouched\n"
		if mode&4 != 0 {
			keep = ""
		}
		fx.Write(t, "id,price,name\n"+before+keep)
		v, id := prepare(t, fx)
		verify(t, v, id, "failed")
		fx.Write(t, "id,price,name\n"+keep+after)
		verify(t, v, id, "passed")
		fx.Write(t, "id,price,name\nKEEP,20,changed\n"+after)
		verify(t, v, id, "failed")
	})
}
