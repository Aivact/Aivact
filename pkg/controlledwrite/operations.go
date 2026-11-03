package controlledwrite

import (
	"context"
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

func operation(r Request) string {
	if r.Operation == "" {
		return "update"
	}
	return r.Operation
}

func validOperation(r Request) bool {
	if strings.ContainsRune(r.ID, 0) {
		return false
	}
	switch operation(r) {
	case "update", "insert":
		return r.NewID == "" && len(r.Changes) > 0
	case "delete":
		return r.NewID == "" && len(r.Changes) == 0
	case "rename":
		return len(r.Changes) == 0 && r.NewID != r.ID && len(r.NewID) > 0 && len(r.NewID) <= 1024 && utf8.ValidString(r.NewID) && !strings.ContainsRune(r.NewID, 0)
	}
	return false
}

func absent(ctx context.Context, c *connection, r Request, id string) error {
	var n int
	if e := c.QueryRowContext(ctx, "SELECT count(*) FROM "+c.table(r.Table)+" WHERE "+quote(r.Key)+" COLLATE BINARY = ?", id).Scan(&n); e != nil {
		return ErrUnavailable
	}
	if n != 0 {
		return ErrStale
	}
	return nil
}

// baseline binds destination absence as well as the complete source record.
func baseline(ctx context.Context, c *connection, r Request, cols []string) (map[string]string, int64, error) {
	if operation(r) == "insert" {
		if len(r.Changes) != len(cols)-2 {
			return nil, 0, ErrRequest
		}
		for _, col := range cols {
			if col != r.Key && col != r.Version {
				if _, ok := r.Changes[col]; !ok {
					return nil, 0, ErrRequest
				}
			}
		}
		return nil, 0, absent(ctx, c, r, r.ID)
	}
	if operation(r) == "rename" {
		if e := absent(ctx, c, r, r.NewID); e != nil {
			return nil, 0, e
		}
	}
	return observe(ctx, c, r, cols)
}

func identities(r Request) []string {
	ids := []string{r.ID}
	if operation(r) == "rename" {
		ids = append(ids, r.NewID)
	}
	return ids
}

// Generations survive deletion. Gateway-mediated delete/recreate and rename-back
// cannot revive an old approval even if values and row revision are identical.
func readGenerations(ctx context.Context, c *connection, r Request) (map[string]int64, error) {
	result := map[string]int64{}
	for _, id := range identities(r) {
		if _, e := c.ExecContext(ctx, "INSERT INTO _aivact_write_generations(table_name,record_id,generation) VALUES(?,?,0) ON CONFLICT(table_name,record_id) DO NOTHING", r.Table, id); e != nil {
			return nil, ErrUnavailable
		}
		var n int64
		if e := c.QueryRowContext(ctx, "SELECT generation FROM _aivact_write_generations WHERE table_name=? AND record_id=?", r.Table, id).Scan(&n); e != nil {
			return nil, ErrUnavailable
		}
		if n < 0 || n == math.MaxInt64 {
			return nil, ErrRequest
		}
		result[id] = n
	}
	return result, nil
}

func sameGenerations(a, b map[string]int64) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func advanceGenerations(ctx context.Context, c *connection, r Request, generations map[string]int64) error {
	for _, id := range identities(r) {
		res, e := c.ExecContext(ctx, "UPDATE _aivact_write_generations SET generation=generation+1 WHERE table_name=? AND record_id=? AND generation=?", r.Table, id, generations[id])
		if e != nil {
			return ErrUnavailable
		}
		if n, e := res.RowsAffected(); e != nil || n != 1 {
			return ErrStale
		}
	}
	return nil
}

func mutate(ctx context.Context, c *connection, r Request, cols []string, before map[string]string, rev int64) (int64, error) {
	var q string
	args := []any{}
	next := rev + 1
	where := " WHERE " + quote(r.Key) + " COLLATE BINARY = ? AND " + quote(r.Version) + " = ?"
	switch operation(r) {
	case "insert":
		next = 0
		fields, values := []string{}, []string{}
		before = map[string]string{r.Key: r.ID}
		for _, col := range cols {
			fields = append(fields, quote(col))
			values = append(values, "?")
			switch col {
			case r.Key:
				args = append(args, r.ID)
			case r.Version:
				args = append(args, next)
			default:
				args = append(args, r.Changes[col])
				before[col] = r.Changes[col]
			}
		}
		verb := "INSERT OR ABORT INTO "
		if c.postgres {
			verb = "INSERT INTO "
		}
		q = verb + c.table(r.Table) + " (" + strings.Join(fields, ",") + ") VALUES (" + strings.Join(values, ",") + ")"
	case "delete":
		q = "DELETE FROM " + c.table(r.Table) + where
		args = append(args, r.ID, rev)
	case "rename":
		q = c.update() + c.table(r.Table) + " SET " + quote(r.Key) + "=?," + quote(r.Version) + "=?" + where
		args = append(args, r.NewID, next, r.ID, rev)
		before[r.Key] = r.NewID
	case "update":
		keys := make([]string, 0, len(r.Changes))
		for k := range r.Changes {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		sets := []string{}
		for _, k := range keys {
			sets = append(sets, quote(k)+"=?")
			args = append(args, r.Changes[k])
			before[k] = r.Changes[k]
		}
		sets = append(sets, quote(r.Version)+"=?")
		args = append(args, next, r.ID, rev)
		q = c.update() + c.table(r.Table) + " SET " + strings.Join(sets, ",") + where
	default:
		return 0, ErrRequest
	}
	res, e := c.ExecContext(ctx, q, args...)
	if e != nil {
		return 0, ErrUnavailable
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return 0, ErrStale
	}
	if operation(r) == "delete" {
		return next, absent(ctx, c, r, r.ID)
	}
	if operation(r) == "rename" {
		if e := absent(ctx, c, r, r.ID); e != nil {
			return 0, e
		}
		r.ID = r.NewID
	}
	after, revision, e := observe(ctx, c, r, cols)
	if e != nil {
		return 0, e
	}
	if revision != next || !equal(after, before) {
		return 0, ErrStale
	}
	return next, nil
}
