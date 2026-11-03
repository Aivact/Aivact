package aivact

import (
	"github.com/Aivact/Aivact/internal/testutil"
	"testing"
)

func TestTransitionEvidence(t *testing.T) {
	cases := []struct {
		name, rows, status                                        string
		completed, pending, satisfied, unexpected, missing, extra int
	}{
		{"pending", "P001,10.00,First\nP002,20.00,Second\n", "failed", 0, 1, 5, 0, 0, 0},
		{"completed", "P002,20.00,Second\nP001,49.90,First\n", "passed", 1, 0, 5, 0, 0, 0},
		{"collateral", "P001,49.90,Changed\nP002,20.00,Second\n", "failed", 1, 0, 4, 1, 0, 0},
		{"wrong", "P001,99,First\nP002,20.00,Second\n", "failed", 0, 0, 5, 1, 0, 0},
		{"missing", "P002,20.00,Second\n", "failed", 0, 0, 3, 0, 1, 0},
		{"extra", "P001,49.90,First\nP002,20.00,Second\nP003,1,Third\n", "failed", 1, 0, 5, 0, 0, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := testutil.New(t)
			v, id := prepare(t, f)
			f.Write(t, "id,price,name\n"+tc.rows)
			r := verify(t, v, id, tc.status)
			got := r["transition"].(map[string]any)
			want := map[string]int{"completed_fields": tc.completed, "pending_fields": tc.pending, "already_satisfied_fields": tc.satisfied, "unexpected_fields": tc.unexpected, "missing_records": tc.missing, "extra_records": tc.extra}
			for k, w := range want {
				if got[k] != w {
					t.Fatalf("%s: got %v want %d", k, got[k], w)
				}
			}
			if got["attribution"] != "not_established" {
				t.Fatal("unsupported attribution")
			}
		})
	}
}
func TestTransitionAlreadyDoneAndUnknown(t *testing.T) {
	f := testutil.New(t)
	f.Write(t, "id,price,name\nP001,49.90,First\nP002,20.00,Second\n")
	v, id := prepare(t, f)
	r := verify(t, v, id, "passed")
	tr := r["transition"].(map[string]any)
	if tr["completed_fields"] != 0 || tr["already_satisfied_fields"] != 6 {
		t.Fatal(tr)
	}
	f.Write(t, "id,price,name\nP001,49.90,First\nP001,49.90,First\n")
	r = verify(t, v, id, "unknown")
	if _, exists := r["transition"]; exists {
		t.Fatal("unknown observation reported transitions")
	}
}

func TestTransitionFieldPresenceAndExactTypes(t *testing.T) {
	baseline := []any{map[string]any{"id": "R1", "value": "10", "preserved": nil}}
	expected := map[string]any{"R1": map[string]any{"id": "R1", "value": "20", "preserved": nil}}
	cases := []struct {
		name       string
		row        map[string]any
		unexpected int
	}{
		{"removed_null", map[string]any{"id": "R1", "value": "20"}, 1},
		{"added_null", map[string]any{"id": "R1", "value": "20", "preserved": nil, "extra": nil}, 1},
		{"number_not_string", map[string]any{"id": "R1", "value": 20, "preserved": nil}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := transitionSummary(baseline, expected, []any{tc.row}, "id")
			if got["unexpected_fields"] != tc.unexpected {
				t.Fatal(got)
			}
		})
	}
}
