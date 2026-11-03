// Package controlledwrite provides an opt-in, trusted database execution boundary.
// Keep this process and its database inaccessible to the acting agent. The
// existing aivact verifier remains read-only and independently checks results.
package controlledwrite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Aivact/Aivact/internal/storage"
	"modernc.org/sqlite"
)

var (
	ErrRequest     = errors.New("unsupported controlled-write request")
	ErrDenied      = errors.New("approval unavailable, expired, revoked or already consumed")
	ErrStale       = errors.New("approved record or schema has changed")
	ErrUnavailable = errors.New("controlled-write storage unavailable; reconcile before retrying")
)
var approvalID = regexp.MustCompile(`^[a-f0-9]{32}$`)
var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,62}$`)

const ledger = "_aivact_write_grants"

// Store is for trusted application code only. It holds write access. Never give
// the agent its handle, database file, SQL connection or approval methods.
type Store struct {
	db       *sql.DB
	postgres bool
}

// Request authorises one record operation. An omitted Operation means update. Key and Version must
// name, respectively, a TEXT primary key and an INTEGER NOT NULL revision.
// Every other column must be TEXT NOT NULL. No triggers, generated columns or
// foreign keys are supported. Changes cannot include Key or Version.
type Request struct {
	Operation string            `json:"operation,omitempty"`
	NewID     string            `json:"new_id,omitempty"`
	Table     string            `json:"table"`
	Key       string            `json:"key"`
	ID        string            `json:"id"`
	Version   string            `json:"version"`
	Changes   map[string]string `json:"changes,omitempty"`
}
type grant struct {
	Format      int               `json:"format"`
	Request     Request           `json:"request"`
	Before      map[string]string `json:"before"`
	Revision    int64             `json:"revision"`
	Schema      string            `json:"schema"`
	Generations map[string]int64  `json:"generations"`
}

// Receipt confirms transaction commit, not independent verification or agent identity.
type Receipt struct {
	ApprovalID string `json:"approval_id"`
	Revision   int64  `json:"revision"`
	Operation  string `json:"operation"`
}

// Open opens an existing, operator-controlled database and installs an approval
// ledger. Protect the database, journal/WAL files and parent directory with OS
// permissions. Backups must preserve business data and this ledger together.
func Open(path string) (*Store, error) {
	p, e := filepath.Abs(path)
	if e != nil {
		return nil, ErrUnavailable
	}
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() {
		return nil, ErrUnavailable
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(p)}
	if len(u.Path) > 2 && u.Path[1] == ':' {
		u.Path = "/" + u.Path
	}
	u.RawQuery = url.Values{"mode": {"rw"}, "_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "synchronous(FULL)"}}.Encode()
	db, e := sql.Open("sqlite", u.String())
	if e != nil {
		return nil, ErrUnavailable
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	e = s.transaction(ctx, func(c *connection) error {
		_, e := c.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS "`+ledger+`" (id TEXT PRIMARY KEY, payload TEXT NOT NULL, expires INTEGER NOT NULL, state TEXT NOT NULL CHECK(state IN ('approved','revoked','consumed'))) STRICT`)
		if e != nil {
			return e
		}
		_, e = c.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS "_aivact_write_events" (sequence INTEGER PRIMARY KEY, approval_id TEXT NOT NULL,event TEXT NOT NULL,occurred_ns INTEGER NOT NULL) STRICT`)
		if e != nil {
			return e
		}
		_, e = c.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS "_aivact_write_generations" (table_name TEXT NOT NULL, record_id TEXT NOT NULL, generation INTEGER NOT NULL, PRIMARY KEY(table_name,record_id)) STRICT`)
		return e
	})
	if e != nil {
		db.Close()
		return nil, ErrUnavailable
	}
	return s, nil
}
func (s *Store) Close() error { return s.db.Close() }
func quote(s string) string   { return `"` + s + `"` }
func valid(r Request) bool {
	if !identifier.MatchString(r.Table) || !identifier.MatchString(r.Key) || !identifier.MatchString(r.Version) || strings.HasPrefix(strings.ToLower(r.Table), "sqlite_") || strings.HasPrefix(strings.ToLower(r.Table), "_aivact_") || strings.EqualFold(r.Key, r.Version) || len(r.ID) == 0 || len(r.ID) > 1024 || !utf8.ValidString(r.ID) || len(r.Changes) > 98 {
		return false
	}
	if !validOperation(r) {
		return false
	}
	total := 0
	for k, v := range r.Changes {
		if !identifier.MatchString(k) || strings.EqualFold(k, r.Key) || strings.EqualFold(k, r.Version) {
			return false
		}
		if !utf8.ValidString(v) {
			return false
		}
		total += len(v)
	}
	return total <= 1_000_000
}
func (s *Store) transaction(ctx context.Context, f func(*connection) error) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	raw, e := s.db.Conn(ctx)
	if e != nil {
		return ErrUnavailable
	}
	c := &connection{Conn: raw, postgres: s.postgres}
	defer c.Close()
	if !s.postgres {
		if _, e = sqlite.Limit(raw, 0, 3_000_000); e != nil {
			return ErrUnavailable
		}
	}
	begin := "BEGIN IMMEDIATE"
	if s.postgres {
		begin = "BEGIN"
	}
	if _, e = c.ExecContext(ctx, begin); e != nil {
		return ErrUnavailable
	}
	defer c.ExecContext(context.Background(), "ROLLBACK")
	if s.postgres {
		if _, e = c.ExecContext(ctx, `SET LOCAL synchronous_commit=on; SET LOCAL statement_timeout='5000ms'; SET LOCAL lock_timeout='5000ms'; LOCK TABLE "_aivact_write_grants" IN SHARE ROW EXCLUSIVE MODE`); e != nil {
			return ErrUnavailable
		}
	}
	if e = f(c); e != nil {
		return e
	}
	if _, e = c.ExecContext(ctx, "COMMIT"); e != nil {
		return ErrUnavailable
	}
	return nil
}

// layout rejects features with implicit side effects and binds all schema DDL.
func layout(ctx context.Context, c *connection, r Request) ([]string, string, error) {
	if c.postgres {
		return postgresLayout(ctx, c, r)
	}
	var n int
	var schema int64
	if e := c.QueryRowContext(ctx, "PRAGMA schema_version").Scan(&schema); e != nil {
		return nil, "", ErrUnavailable
	}
	if e := c.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE type='trigger'").Scan(&n); e != nil {
		return nil, "", ErrUnavailable
	}
	if n != 0 {
		return nil, "", ErrRequest
	}
	var typ, ddl string
	if e := c.QueryRowContext(ctx, "SELECT type, sql FROM sqlite_schema WHERE name=?", r.Table).Scan(&typ, &ddl); e != nil || typ != "table" || strings.Contains(strings.ToUpper(ddl), "VIRTUAL") {
		return nil, "", ErrRequest
	}
	rows, e := c.QueryContext(ctx, "PRAGMA table_xinfo("+c.table(r.Table)+")")
	if e != nil {
		return nil, "", ErrUnavailable
	}
	cols := []string{}
	keyOK, versionOK := false, false
	for rows.Next() {
		var cid, nn, pk, hidden int
		var name, t string
		var def any
		if rows.Scan(&cid, &name, &t, &nn, &def, &pk, &hidden) != nil {
			rows.Close()
			return nil, "", ErrRequest
		}
		if !identifier.MatchString(name) || hidden != 0 {
			rows.Close()
			return nil, "", ErrRequest
		}
		if name == r.Key {
			keyOK = t == "TEXT" && pk == 1 && nn == 1
		} else if name == r.Version {
			versionOK = t == "INTEGER" && pk == 0 && nn == 1
		} else if t != "TEXT" || pk != 0 || nn != 1 {
			rows.Close()
			return nil, "", ErrRequest
		}
		cols = append(cols, name)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, "", ErrUnavailable
	}
	if !keyOK || !versionOK || len(cols) > 100 {
		return nil, "", ErrRequest
	}
	for k := range r.Changes {
		found := false
		for _, col := range cols {
			if k == col {
				found = true
			}
		}
		if !found {
			return nil, "", ErrRequest
		}
	}
	rows, e = c.QueryContext(ctx, "PRAGMA foreign_key_list("+c.table(r.Table)+")")
	if e != nil {
		return nil, "", ErrUnavailable
	}
	hasFK := rows.Next()
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, "", ErrUnavailable
	}
	if hasFK {
		return nil, "", ErrRequest
	}
	if e := c.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_schema s, pragma_foreign_key_list(s.name) f WHERE s.type='table' AND f."table"=? COLLATE NOCASE`, r.Table).Scan(&n); e != nil {
		return nil, "", ErrUnavailable
	}
	if n != 0 {
		return nil, "", ErrRequest
	}
	return cols, strconv.FormatInt(schema, 10), nil
}
func observe(ctx context.Context, c *connection, r Request, cols []string) (map[string]string, int64, error) {
	qs := make([]string, len(cols))
	for i, col := range cols {
		qs[i] = "+" + quote(col)
		if c.postgres {
			qs[i] = quote(col)
		}
	}
	if c.postgres {
		parts := []string{}
		for _, col := range cols {
			if col != r.Version {
				parts = append(parts, "octet_length("+quote(col)+")::bigint")
			}
		}
		var size int64
		e := c.QueryRowContext(ctx, "SELECT "+strings.Join(parts, "+")+" FROM "+c.table(r.Table)+" WHERE "+quote(r.Key)+" COLLATE BINARY = ?", r.ID).Scan(&size)
		if e == sql.ErrNoRows {
			return nil, 0, ErrStale
		}
		if e != nil {
			return nil, 0, ErrUnavailable
		}
		if size > 1_000_000 {
			return nil, 0, ErrRequest
		}
	}
	rows, e := c.QueryContext(ctx, "SELECT "+strings.Join(qs, ",")+" FROM "+c.table(r.Table)+" WHERE "+quote(r.Key)+" COLLATE BINARY = ? LIMIT 2", r.ID)
	if e != nil {
		return nil, 0, ErrUnavailable
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, 0, ErrStale
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if rows.Scan(ptrs...) != nil {
		return nil, 0, ErrUnavailable
	}
	result := map[string]string{}
	var revision int64
	total := 0
	for i, col := range cols {
		if col == r.Version {
			v, ok := vals[i].(int64)
			if !ok || v < 0 || v == math.MaxInt64 {
				return nil, 0, ErrRequest
			}
			revision = v
		} else {
			v, ok := vals[i].(string)
			if !ok {
				return nil, 0, ErrRequest
			}
			total += len(v)
			result[col] = v
		}
	}
	if total > 1_000_000 || rows.Next() {
		return nil, 0, ErrRequest
	}
	if rows.Err() != nil {
		return nil, 0, ErrUnavailable
	}
	return result, revision, nil
}

// Approve snapshots a record and stores an immutable request under a fresh ID.
// Only a separate trusted approval path may call it. TTL is at most 24 hours.
func (s *Store) Approve(ctx context.Context, r Request, ttl time.Duration) (string, error) {
	if !valid(r) || ttl < time.Second || ttl > 24*time.Hour {
		return "", ErrRequest
	}
	// Copy the request so later caller mutation cannot alter persisted authority.
	b, e := json.Marshal(r)
	if e != nil {
		return "", ErrRequest
	}
	var frozen Request
	if json.Unmarshal(b, &frozen) != nil {
		return "", ErrRequest
	}
	r = frozen
	id := storage.ID()
	e = s.transaction(ctx, func(c *connection) error {
		cols, schema, e := layout(ctx, c, r)
		if e != nil {
			return e
		}
		before, rev, e := baseline(ctx, c, r, cols)
		if e != nil {
			return e
		}
		generations, e := readGenerations(ctx, c, r)
		if e != nil {
			return e
		}
		payload, e := json.Marshal(grant{Format: 2, Request: r, Before: before, Revision: rev, Schema: schema, Generations: generations})
		if e != nil || len(payload) > 3_000_000 {
			return ErrRequest
		}
		_, e = c.ExecContext(ctx, "INSERT INTO "+quote(ledger)+" VALUES (?,?,?,'approved')", id, string(payload), time.Now().Add(ttl).UnixNano())
		if e != nil {
			return ErrUnavailable
		}
		return event(ctx, c, id, "approved")
	})
	if e != nil {
		return "", e
	}
	return id, nil
}

// Revoke serialises with execution. If execution committed first, revocation
// returns ErrDenied; it cannot undo a completed business transaction.
func (s *Store) Revoke(ctx context.Context, id string) error {
	if !approvalID.MatchString(id) {
		return ErrDenied
	}
	return s.transaction(ctx, func(c *connection) error {
		res, e := c.ExecContext(ctx, "UPDATE "+quote(ledger)+" SET state='revoked' WHERE id=? AND state='approved'", id)
		if e != nil {
			return ErrUnavailable
		}
		n, e := res.RowsAffected()
		if e != nil {
			return ErrUnavailable
		}
		if n != 1 {
			return ErrDenied
		}
		return event(ctx, c, id, "revoked")
	})
}

// Execute accepts only an approval ID. It cannot accept replacement values,
// a destination or SQL from the actor. The ID is a bearer capability; authenticate
// and bind the caller to its task in the embedding service before calling this.
func (s *Store) Execute(ctx context.Context, id string) (Receipt, error) {
	if !approvalID.MatchString(id) {
		return Receipt{}, ErrDenied
	}
	receipt := Receipt{}
	e := s.transaction(ctx, func(c *connection) error {
		var payload, state string
		var expires int64
		if e := c.QueryRowContext(ctx, "SELECT payload,expires,state FROM "+quote(ledger)+" WHERE id=?", id).Scan(&payload, &expires, &state); e != nil {
			if e == sql.ErrNoRows {
				return ErrDenied
			}
			return ErrUnavailable
		}
		if state != "approved" || time.Now().UnixNano() >= expires {
			return ErrDenied
		}
		var g grant
		if len(payload) > 3_000_000 || json.Unmarshal([]byte(payload), &g) != nil || !valid(g.Request) || g.Format != 2 {
			return ErrRequest
		}
		r := g.Request
		cols, schema, e := layout(ctx, c, r)
		if e != nil {
			return e
		}
		if schema != g.Schema {
			return ErrStale
		}
		before, rev, e := baseline(ctx, c, r, cols)
		if e != nil {
			return e
		}
		if rev != g.Revision || !equal(before, g.Before) {
			return ErrStale
		}
		generations, e := readGenerations(ctx, c, r)
		if e != nil {
			return e
		}
		if !sameGenerations(generations, g.Generations) {
			return ErrStale
		}
		next, e := mutate(ctx, c, r, cols, before, rev)
		if e != nil {
			return e
		}
		if e = advanceGenerations(ctx, c, r, generations); e != nil {
			return e
		}
		// Recheck expiry after doing the work; an expired transaction is rolled back.
		if time.Now().UnixNano() >= expires {
			return ErrDenied
		}
		_, e = c.ExecContext(ctx, "UPDATE "+quote(ledger)+" SET state='consumed' WHERE id=?", id)
		if e != nil {
			return ErrUnavailable
		}
		receipt = Receipt{ApprovalID: id, Revision: next, Operation: operation(r)}
		return event(ctx, c, id, "committed")
	})
	if e != nil {
		return Receipt{}, e
	}
	return receipt, nil
}
func equal(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		w, ok := b[k]
		if !ok || v != w {
			return false
		}
	}
	return true
}
