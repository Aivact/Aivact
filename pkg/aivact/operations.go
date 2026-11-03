package aivact

import (
	"errors"
	"github.com/Aivact/Aivact/internal/connectors"
	"github.com/Aivact/Aivact/internal/jsonutil"
)

const RecordRuleVersion = "exact-records/1"

func recordOperations(r map[string]any) bool {
	for _, k := range []string{"inserts", "deletes", "renames"} {
		if _, ok := r[k]; ok {
			return true
		}
	}
	return false
}
func object(r map[string]any, key string) map[string]any { x, _ := r[key].(map[string]any); return x }

// operationScope requires every affected identity, including rename destinations,
// to belong to the configured observation. Selection is not an access control.
func operationScope(r, source map[string]any) error {
	raw, selected := source["selection"]
	if !selected {
		return nil
	}
	sel := raw.(map[string]any)
	if sel["key"] != r["key"] {
		return ErrConfig
	}
	allowed := map[string]bool{}
	for _, x := range sel["values"].([]any) {
		allowed[x.(string)] = true
	}
	for id := range object(r, "updates") {
		if !allowed[id] {
			return ErrConfig
		}
	}
	for id, dest := range object(r, "renames") {
		if !allowed[id] || !allowed[dest.(string)] {
			return ErrConfig
		}
	}
	if xs, ok := r["deletes"].([]any); ok {
		for _, id := range xs {
			if !allowed[id.(string)] {
				return ErrConfig
			}
		}
	}
	if xs, ok := r["inserts"].([]any); ok {
		for _, x := range xs {
			id, ok := x.(map[string]any)[r["key"].(string)].(string)
			if !ok || !allowed[id] {
				return ErrConfig
			}
		}
	}
	return nil
}

// expectedRecords uses disjoint operations. Renames preserve all non-key fields;
// a rename cannot also be updated, deleted, swapped or reused by an insert.
func expectedRecords(baseline []any, r map[string]any) (map[string]any, error) {
	key := r["key"].(string)
	before, err := index(baseline, key)
	if err != nil {
		return nil, err
	}
	expected := map[string]any{}
	for id, rec := range before {
		x, e := jsonutil.Clone(rec.row)
		if e != nil {
			return nil, e
		}
		expected[id] = x
	}
	bad := errors.New("Record operations require distinct identities, existing targets and absent destinations")
	used := map[string]bool{}
	reserve := func(id string) bool {
		if id == "" || used[id] {
			return false
		}
		used[id] = true
		return true
	}
	for id, x := range object(r, "updates") {
		row, ok := expected[id].(map[string]any)
		if !ok || !reserve(id) {
			return nil, bad
		}
		for field, value := range x.(map[string]any) {
			if _, ok := row[field]; !ok || field == key {
				return nil, errors.New("Updates cannot change keys or introduce fields")
			}
			row[field] = value
		}
	}
	if ids, ok := r["deletes"].([]any); ok {
		for _, x := range ids {
			id := x.(string)
			if _, exists := before[id]; !exists || !reserve(id) {
				return nil, bad
			}
			delete(expected, id)
		}
	}
	for id, x := range object(r, "renames") {
		dest := x.(string)
		rec, exists := before[id]
		_, collision := before[dest]
		if !exists || collision || !reserve(id) || !reserve(dest) {
			return nil, bad
		}
		row, e := jsonutil.Clone(rec.row)
		if e != nil {
			return nil, e
		}
		row.(map[string]any)[key] = dest
		delete(expected, id)
		expected[dest] = row
	}
	if rows, ok := r["inserts"].([]any); ok {
		for _, x := range rows {
			row := x.(map[string]any)
			id, ok := row[key].(string)
			_, exists := before[id]
			if !ok || exists || !reserve(id) {
				return nil, bad
			}
			clone, e := jsonutil.Clone(row)
			if e != nil {
				return nil, e
			}
			expected[id] = clone
		}
	}
	if len(expected) > connectors.MaxRows {
		return nil, connectors.ErrLimit
	}
	b, e := jsonutil.Canonical(expected)
	if e != nil || len(b) > connectors.MaxBytes {
		return nil, connectors.ErrLimit
	}
	return expected, nil
}

func recordOperationSummary(baseline []any, expected map[string]any, observed []any, r map[string]any) map[string]any {
	actual, _ := index(observed, r["key"].(string))
	c := map[string]any{}
	for _, k := range []string{"inserts", "deletes", "renames"} {
		c["completed_"+k] = 0
		c["incomplete_"+k] = 0
	}
	add := func(kind string, done bool) {
		prefix := "incomplete_"
		if done {
			prefix = "completed_"
		}
		k := prefix + kind
		c[k] = c[k].(int) + 1
	}
	if rows, ok := r["inserts"].([]any); ok {
		for _, x := range rows {
			id := x.(map[string]any)[r["key"].(string)].(string)
			got, ok := actual[id]
			add("inserts", ok && jsonutil.Equal(got.row, expected[id]))
		}
	}
	if ids, ok := r["deletes"].([]any); ok {
		for _, x := range ids {
			_, exists := actual[x.(string)]
			add("deletes", !exists)
		}
	}
	for old, dest := range object(r, "renames") {
		_, oldExists := actual[old]
		got, ok := actual[dest.(string)]
		add("renames", !oldExists && ok && jsonutil.Equal(got.row, expected[dest.(string)]))
	}
	return c
}
