package connectors

import (
	"strconv"
	"strings"
)

// sqliteSelectionQuery bounds the observation at the database boundary. Values
// are parameters; identifiers are validated independently. It never batches reads
// into different snapshots or silently truncates an oversized matching set.
func sqliteSelectionQuery(q string, columns []string, s Source) (string, []any, error) {
	raw, present := s["selection_read"]
	if !present {
		return q, nil, nil
	}
	if raw != "query" {
		return "", nil, ErrObservation
	}
	sel, ok := s["selection"].(map[string]any)
	if !ok {
		return "", nil, ErrObservation
	}
	key, ok := sel["key"].(string)
	if !ok || !identifier.MatchString(key) {
		return "", nil, ErrObservation
	}
	found := false
	for _, col := range columns {
		if col == key {
			found = true
		}
	}
	if !found {
		return "", nil, ErrObservation
	}
	values, ok := sel["values"].([]any)
	if !ok || len(values) == 0 || len(values) > MaxRows {
		return "", nil, ErrObservation
	}
	seen := map[string]bool{}
	args := make([]any, 0, len(values))
	marks := make([]string, 0, len(values))
	for _, value := range values {
		id, ok := value.(string)
		if !ok || id == "" || len(id) > 1024 || seen[id] {
			return "", nil, ErrObservation
		}
		seen[id] = true
		args = append(args, id)
		marks = append(marks, "?")
	}
	// BINARY equality avoids case-insensitive source collation broadening scope.
	// No unary + here: that would prevent SQLite using the identity index.
	predicate := ` WHERE target."` + key + `" COLLATE BINARY IN (` + strings.Join(marks, ",") + `)`
	return strings.TrimSuffix(q, " LIMIT 10001") + predicate + " LIMIT 10001", args, nil
}

// postgresSelectionQuery shares the validated scope and substitutes PostgreSQL
// parameters and bytewise text collation without interpolating identity values.
func postgresSelectionQuery(q string, columns []string, s Source) (string, []any, error) {
	q, args, e := sqliteSelectionQuery(q, columns, s)
	if e != nil {
		return "", nil, e
	}
	if len(args) == 0 {
		return q, nil, nil
	}
	q = strings.ReplaceAll(q, " COLLATE BINARY", ` COLLATE "C"`)
	var b strings.Builder
	n := 0
	for _, r := range q {
		if r == '?' {
			n++
			b.WriteString("$" + strconv.Itoa(n))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String(), args, nil
}
