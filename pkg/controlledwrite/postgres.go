package controlledwrite

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// OpenPostgres installs control tables in public on a dedicated operator-owned
// database. Remote connections require hostname-verified TLS without fallbacks.
// Plaintext is permitted only to a literal loopback IP when explicitly requested.
func OpenPostgres(dsn string, allowLoopbackPlaintext bool) (*Store, error) {
	cfg, e := pgx.ParseConfig(dsn)
	if e != nil || cfg.Database == "" || len(cfg.Fallbacks) != 0 {
		return nil, ErrRequest
	}
	if cfg.TLSConfig == nil {
		ip := net.ParseIP(cfg.Host)
		if !allowLoopbackPlaintext || ip == nil || !ip.IsLoopback() {
			return nil, ErrRequest
		}
	} else if cfg.TLSConfig.InsecureSkipVerify || cfg.TLSConfig.ServerName == "" {
		return nil, ErrRequest
	}
	if cfg.TLSConfig != nil {
		cfg.TLSConfig.MinVersion = tls.VersionTLS12
	}
	cfg.ConnectTimeout = 5 * time.Second
	cfg.Tracer = nil
	cfg.OnNotice = nil
	cfg.RuntimeParams = map[string]string{"search_path": "pg_catalog,public", "application_name": "aivact-control"}
	db := stdlib.OpenDB(*cfg)
	db.SetMaxOpenConns(8)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, e = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS public."_aivact_write_grants" (id TEXT PRIMARY KEY,payload TEXT NOT NULL,expires BIGINT NOT NULL,state TEXT NOT NULL CHECK(state IN ('approved','revoked','consumed')));
 CREATE TABLE IF NOT EXISTS public."_aivact_write_events" (sequence BIGSERIAL PRIMARY KEY,approval_id TEXT NOT NULL,event TEXT NOT NULL,occurred_ns BIGINT NOT NULL);
 CREATE TABLE IF NOT EXISTS public."_aivact_write_generations" (table_name TEXT NOT NULL,record_id TEXT NOT NULL,generation BIGINT NOT NULL,PRIMARY KEY(table_name,record_id))`)
	if e != nil {
		db.Close()
		return nil, ErrUnavailable
	}
	return &Store{db: db, postgres: true}, nil
}

type connection struct {
	*sql.Conn
	postgres bool
}

func sqlFor(pg bool, q string) string {
	if !pg {
		return q
	}
	q = strings.ReplaceAll(q, quote(ledger), `public.`+quote(ledger))
	q = strings.ReplaceAll(q, "_aivact_write_events", `public._aivact_write_events`)
	q = strings.ReplaceAll(q, "_aivact_write_generations", `public._aivact_write_generations`)
	q = strings.ReplaceAll(q, " COLLATE BINARY", ` COLLATE "C"`)
	var b strings.Builder
	n := 0
	for _, r := range q {
		if r == '?' {
			n++
			fmt.Fprintf(&b, "$%d", n)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
func (c *connection) ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error) {
	return c.Conn.ExecContext(ctx, sqlFor(c.postgres, q), args...)
}
func (c *connection) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	return c.Conn.QueryContext(ctx, sqlFor(c.postgres, q), args...)
}
func (c *connection) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	return c.Conn.QueryRowContext(ctx, sqlFor(c.postgres, q), args...)
}
func (c *connection) table(name string) string {
	if c.postgres {
		return "public." + quote(name)
	}
	return quote(name)
}
func (c *connection) update() string {
	if c.postgres {
		return "UPDATE "
	}
	return "UPDATE OR ABORT "
}
func postgresLayout(ctx context.Context, c *connection, r Request) ([]string, string, error) {
	// Coarse locking is intentional for this initial profile: all target writes and
	// DDL must wait until the authority check and mutation complete.
	table := c.table(r.Table)
	if _, e := c.ExecContext(ctx, "LOCK TABLE "+table+" IN SHARE ROW EXCLUSIVE MODE"); e != nil {
		return nil, "", ErrUnavailable
	}
	var oid int64
	var kind string
	var partition, rls bool
	if e := c.QueryRowContext(ctx, "SELECT oid,relkind,relispartition,relrowsecurity FROM pg_class WHERE oid=to_regclass(?)", table).Scan(&oid, &kind, &partition, &rls); e != nil {
		return nil, "", ErrUnavailable
	}
	if kind != "r" || partition || rls {
		return nil, "", ErrRequest
	}
	var n int
	if e := c.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM pg_trigger WHERE tgrelid=?)+(SELECT count(*) FROM pg_inherits WHERE inhrelid=? OR inhparent=?)+(SELECT count(*) FROM pg_rewrite WHERE ev_class=?)+(SELECT count(*) FROM pg_constraint WHERE conrelid=? AND contype NOT IN ('p','u'))", oid, oid, oid, oid, oid).Scan(&n); e != nil {
		return nil, "", ErrUnavailable
	}
	if n != 0 {
		return nil, "", ErrRequest
	}
	rows, e := c.QueryContext(ctx, "SELECT attname,atttypid::regtype::text,attnotnull,attgenerated,attidentity FROM pg_attribute WHERE attrelid=? AND attnum>0 AND NOT attisdropped ORDER BY attnum", oid)
	if e != nil {
		return nil, "", ErrUnavailable
	}
	cols := []string{}
	var signature strings.Builder
	fmt.Fprintf(&signature, "%d", oid)
	keyOK, versionOK := false, false
	for rows.Next() {
		var name, typ, generated, identity string
		var nn bool
		if rows.Scan(&name, &typ, &nn, &generated, &identity) != nil {
			rows.Close()
			return nil, "", ErrUnavailable
		}
		if !identifier.MatchString(name) || !nn || generated != "" || identity != "" {
			rows.Close()
			return nil, "", ErrRequest
		}
		if name == r.Version {
			versionOK = typ == "bigint"
			if !versionOK {
				rows.Close()
				return nil, "", ErrRequest
			}
		} else if typ != "text" {
			rows.Close()
			return nil, "", ErrRequest
		}
		if name == r.Key {
			keyOK = true
		}
		cols = append(cols, name)
		fmt.Fprintf(&signature, "|%s:%s", name, typ)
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
			if col == k {
				found = true
			}
		}
		if !found {
			return nil, "", ErrRequest
		}
	}
	if e = c.QueryRowContext(ctx, "SELECT count(*) FROM pg_index WHERE indrelid=? AND indisprimary AND indnkeyatts=1 AND indkey[0]=(SELECT attnum FROM pg_attribute WHERE attrelid=? AND attname=?)", oid, oid, r.Key).Scan(&n); e != nil {
		return nil, "", ErrUnavailable
	}
	if n != 1 {
		return nil, "", ErrRequest
	}
	rows, e = c.QueryContext(ctx, "SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid=? ORDER BY oid", oid)
	if e != nil {
		return nil, "", ErrUnavailable
	}
	for rows.Next() {
		var def string
		if rows.Scan(&def) != nil {
			rows.Close()
			return nil, "", ErrUnavailable
		}
		signature.WriteString("|" + def)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, "", ErrUnavailable
	}
	sum := sha256.Sum256([]byte(signature.String()))
	return cols, hex.EncodeToString(sum[:]), nil
}
