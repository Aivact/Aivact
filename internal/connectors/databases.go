package connectors

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Aivact/Aivact/internal/jsonutil"
	"github.com/Aivact/Aivact/internal/storage"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"modernc.org/sqlite"
)

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,62}$`)

func query(s Source) (string, []string, error) {
	table := s.String("table")
	if !identifier.MatchString(table) {
		return "", nil, ErrObservation
	}
	cols, ok := s["columns"].([]any)
	if !ok || len(cols) < 1 || len(cols) > 100 {
		return "", nil, ErrObservation
	}
	names := []string{}
	quoted := []string{}
	seen := map[string]bool{}
	for _, v := range cols {
		name, ok := v.(string)
		if !ok || !identifier.MatchString(name) || seen[name] {
			return "", nil, ErrObservation
		}
		seen[name] = true
		names = append(names, name)
		quoted = append(quoted, `target."`+name+`"`)
	}
	return `SELECT ` + strings.Join(quoted, ",") + ` FROM "` + table + `" AS target LIMIT 10001`, names, nil
}

func addRow(rows *[]any, cols []string, values []any, total *int) error {
	row := map[string]any{}
	for i, k := range cols {
		row[k] = values[i]
	}
	b, e := jsonutil.Canonical(row)
	if e != nil {
		return ErrObservation
	}
	*total += len(b) + 1
	if *total > MaxBytes || len(*rows) >= MaxRows {
		return ErrLimit
	}
	*rows = append(*rows, row)
	return nil
}

func readSQLite(ctx context.Context, root string, s Source) ([]any, error) {
	path, e := storage.DatabasePath(root, s.String("path"))
	if e != nil {
		return nil, ErrObservation
	}
	q, cols, e := query(s)
	if e != nil {
		return nil, e
	}
	// Unary + is a SQLite value-preserving expression. Removing declared-type
	// metadata prevents driver date coercion from hiding changes to stored text.
	q = strings.ReplaceAll(q, `target."`, `+target."`)
	q, args, e := sqliteSelectionQuery(q, cols, s)
	if e != nil {
		return nil, e
	}
	db, e := sql.Open("sqlite", sqliteFileURI(path))
	if e != nil {
		return nil, ErrObservation
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, e := db.Conn(ctx)
	if e != nil {
		return nil, ErrObservation
	}
	defer conn.Close()
	// SQLITE_LIMIT_LENGTH includes an entire row, bounding allocation inside SQLite.
	if _, e = sqlite.Limit(conn, 0, MaxBytes); e != nil {
		return nil, ErrObservation
	}
	r, e := conn.QueryContext(ctx, q, args...)
	if e != nil {
		return nil, ErrObservation
	}
	defer r.Close()
	rows := []any{}
	total := 2
	for r.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if e = r.Scan(ptrs...); e != nil {
			return nil, ErrObservation
		}
		for i, v := range vals {
			if _, ok := v.([]byte); ok {
				return nil, ErrObservation
			}
			if t, ok := v.(time.Time); ok {
				vals[i] = t.Format(time.RFC3339Nano)
			}
		}
		if e = addRow(&rows, cols, vals, &total); e != nil {
			return nil, e
		}
	}
	if r.Err() != nil {
		return nil, ErrObservation
	}
	return rows, nil
}

func sqliteFileURI(path string) string {
	path = filepath.ToSlash(path)
	// A drive-letter path must be absolute in the URI, not its authority.
	// SQLite recognises /C:/... as a Windows volume path.
	if len(path) >= 3 && path[1] == ':' && path[2] == '/' &&
		((path[0] >= 'A' && path[0] <= 'Z') || (path[0] >= 'a' && path[0] <= 'z')) {
		path = "/" + path
	}
	u := url.URL{Scheme: "file", Path: path}
	u.RawQuery = url.Values{"mode": {"ro"}, "_pragma": {"query_only(1)", "busy_timeout(5000)"}}.Encode()
	return u.String()
}

func readPostgres(ctx context.Context, s Source) ([]any, error) {
	dsn := os.Getenv(s.String("dsn_env"))
	if dsn == "" {
		return nil, ErrObservation
	}
	q, cols, e := query(s)
	if e != nil {
		return nil, e
	}
	q, args, e := postgresSelectionQuery(q, cols, s)
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	config, e := pgx.ParseConfig(dsn)
	if e != nil {
		return nil, ErrObservation
	}
	config.ConnectTimeout = 5 * time.Second
	// Prevent driver-controlled tracing or notices from exposing connection/data values.
	config.Tracer = nil
	config.OnNotice = nil
	c, e := pgx.ConnectConfig(ctx, config)
	if e != nil {
		return nil, ErrObservation
	}
	defer c.Close(context.Background())
	registerJSON(c.TypeMap())
	tx, e := c.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return nil, ErrObservation
	}
	defer tx.Rollback(context.Background())
	if _, e = tx.Exec(ctx, "SET LOCAL statement_timeout = '5000ms'"); e != nil {
		return nil, ErrObservation
	}
	r, e := tx.Query(ctx, q, args...)
	if e != nil {
		return nil, ErrObservation
	}
	defer r.Close()
	rows := []any{}
	total := 2
	for r.Next() {
		rawSize := 0
		for _, raw := range r.RawValues() {
			rawSize += len(raw)
			if rawSize > MaxBytes {
				return nil, ErrLimit
			}
		}
		vals, e := r.Values()
		if e != nil {
			return nil, ErrObservation
		}
		fields := r.FieldDescriptions()
		for i, value := range vals {
			field := fields[i]
			typ, known := c.TypeMap().TypeForOID(field.DataTypeOID)
			if known && r.RawValues()[i] != nil {
				if codec, ok := typ.Codec.(*pgtype.ArrayCodec); ok {
					var array pgtype.Array[any]
					if e = c.TypeMap().Scan(field.DataTypeOID, field.Format, r.RawValues()[i], &array); e != nil {
						return nil, ErrObservation
					}
					value, e = postgresArray(array, codec.ElementType.OID)
					if e != nil {
						return nil, e
					}
				}
			}
			vals[i], e = postgresValue(value, field.DataTypeOID)
			if e != nil {
				return nil, e
			}
		}
		if e = addRow(&rows, cols, vals, &total); e != nil {
			return nil, e
		}
	}
	if r.Err() != nil {
		return nil, ErrObservation
	}
	return rows, nil
}

func postgresTime(t time.Time, oid uint32) string {
	if oid == pgtype.DateOID {
		return t.Format("2006-01-02")
	}
	s := t.Format("2006-01-02T15:04:05")
	if t.Nanosecond() != 0 {
		s += fmt.Sprintf(".%06d", t.Nanosecond()/1000)
	}
	if oid != pgtype.TimestampOID {
		s += t.Format("-07:00")
	}
	return s
}

// PostgreSQL JSON is decoded with the same strict number and Unicode policy as HTTP.
func registerJSON(m *pgtype.Map) {
	unmarshal := func(b []byte, dst any) error {
		if len(b) > MaxBytes {
			return ErrLimit
		}
		v, e := jsonutil.Decode(b)
		if e != nil {
			return e
		}
		p, ok := dst.(*any)
		if !ok {
			return ErrObservation
		}
		*p = v
		return nil
	}
	jt := &pgtype.Type{Name: "json", OID: pgtype.JSONOID, Codec: &pgtype.JSONCodec{Marshal: json.Marshal, Unmarshal: unmarshal}}
	jb := &pgtype.Type{Name: "jsonb", OID: pgtype.JSONBOID, Codec: &pgtype.JSONBCodec{Marshal: json.Marshal, Unmarshal: unmarshal}}
	m.RegisterType(jt)
	m.RegisterType(jb)
	m.RegisterType(&pgtype.Type{Name: "_json", OID: pgtype.JSONArrayOID, Codec: &pgtype.ArrayCodec{ElementType: jt}})
	m.RegisterType(&pgtype.Type{Name: "_jsonb", OID: pgtype.JSONBArrayOID, Codec: &pgtype.ArrayCodec{ElementType: jb}})
}
func postgresValue(v any, oid uint32) (any, error) {
	switch x := v.(type) {
	case pgtype.Numeric:
		b, e := x.MarshalJSON()
		if e != nil || string(b) == `"NaN"` || strings.Contains(string(b), "Infinity") {
			return nil, ErrObservation
		}
		return string(b), nil
	case time.Time:
		return postgresTime(x, oid), nil
	case int16, int32, int64:
		return json.Number(fmt.Sprint(x)), nil
	case float32:
		return float64(x), nil
	case nil, bool, string, float64, json.Number, map[string]any, []any:
		return x, nil
	default:
		return nil, ErrObservation
	}
}

// pgx's generic array decoder flattens multidimensional arrays. Retain dimensions
// so an unrequested shape change is observable, matching the Python prototype.
func postgresArray(a pgtype.Array[any], oid uint32) (any, error) {
	if !a.Valid {
		return nil, nil
	}
	if len(a.Dims) == 0 {
		return []any{}, nil
	}
	if len(a.Dims) > 64 {
		return nil, ErrObservation
	}
	offset := 0
	var build func(int) (any, error)
	build = func(depth int) (any, error) {
		n := int(a.Dims[depth].Length)
		if n < 0 || n > MaxBytes {
			return nil, ErrObservation
		}
		out := make([]any, 0, n)
		for i := 0; i < n; i++ {
			var value any
			var e error
			if depth+1 < len(a.Dims) {
				value, e = build(depth + 1)
			} else {
				if offset >= len(a.Elements) {
					return nil, ErrObservation
				}
				value, e = postgresValue(a.Elements[offset], oid)
				offset++
			}
			if e != nil {
				return nil, e
			}
			out = append(out, value)
		}
		return out, nil
	}
	result, e := build(0)
	if e != nil || offset != len(a.Elements) {
		return nil, ErrObservation
	}
	return result, nil
}
