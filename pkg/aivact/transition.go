package aivact

import "github.com/Aivact/Aivact/internal/jsonutil"

// transitionSummary describes observed differences, never actor attribution.
// Counts contain no source identifiers, field names or values.
func transitionSummary(baseline []any, expected map[string]any, observed []any, key string) map[string]any {
	before, _ := index(baseline, key)
	after, _ := index(observed, key)
	counts := map[string]any{"completed_fields": 0, "pending_fields": 0, "already_satisfied_fields": 0, "unexpected_fields": 0, "missing_records": 0, "extra_records": 0, "attribution": "not_established"}
	inc := func(name string) { counts[name] = counts[name].(int) + 1 }
	for id, want := range expected {
		got, exists := after[id]
		if !exists {
			inc("missing_records")
			continue
		}
		oldRecord, existed := before[id]
		if !existed {
			continue
		} // Inserted and renamed records have separate operation counters.
		old := oldRecord.row
		w := want.(map[string]any)
		for _, field := range sortedUnion(w, got.row) {
			target, targetExists := w[field]
			actual, actualExists := got.row[field]
			if !targetExists || !actualExists {
				inc("unexpected_fields")
			} else if jsonutil.Equal(old[field], target) {
				if jsonutil.Equal(actual, target) {
					inc("already_satisfied_fields")
				} else {
					inc("unexpected_fields")
				}
			} else if jsonutil.Equal(actual, target) {
				inc("completed_fields")
			} else if jsonutil.Equal(actual, old[field]) {
				inc("pending_fields")
			} else {
				inc("unexpected_fields")
			}
		}
	}
	for id := range after {
		if _, exists := expected[id]; !exists {
			inc("extra_records")
		}
	}
	return counts
}
