package connectors

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"math"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	mssql "github.com/microsoft/go-mssqldb"
	"github.com/microsoft/go-mssqldb/msdsn"
)

// sqlServerConfig deliberately accepts a small URL grammar: driver options that
// change passwords, log traffic, select alternate protocols or bypass TLS cannot
// be smuggled through the operator's connection secret.
func sqlServerConfig(dsn string) (msdsn.Config, error) {
	bad := msdsn.Config{}
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme != "sqlserver" || u.Hostname() == "" || u.User == nil || u.User.Username() == "" || u.Path != "" || u.Fragment != "" {
		return bad, ErrObservation
	}
	p, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return bad, ErrObservation
	}
	seen := map[string]bool{}
	for key, values := range p {
		k := strings.ToLower(key)
		if seen[k] || len(values) != 1 {
			return bad, ErrObservation
		}
		seen[k] = true
		switch k {
		case "database", "encrypt", "trustservercertificate", "certificate", "hostnameincertificate":
		default:
			return bad, ErrObservation
		}
	}
	cfg, err := msdsn.Parse(dsn)
	if err != nil || cfg.Database == "" || cfg.TLSConfig == nil || cfg.TLSConfig.InsecureSkipVerify || (cfg.Encryption != msdsn.EncryptionRequired && cfg.Encryption != msdsn.EncryptionStrict) {
		return bad, ErrObservation
	}
	cfg.TLSConfig.MinVersion = tls.VersionTLS12
	cfg.LogFlags = 0
	cfg.DialTimeout = 5 * time.Second
	cfg.ConnTimeout = 5 * time.Second
	cfg.DisableRetry = true
	cfg.AppName = "aivact"
	return cfg, nil
}

func sqlServerQuery(s Source) (string, []string, error) {
	// Reuse the strict identifier and duplicate-column validation.
	_, cols, err := query(s)
	if err != nil {
		return "", nil, err
	}
	schema := s.String("schema")
	if schema == "" {
		schema = "dbo"
	}
	if !identifier.MatchString(schema) {
		return "", nil, ErrObservation
	}
	quoted := make([]string, len(cols))
	for i, col := range cols {
		quoted[i] = "target.[" + col + "]"
	}
	return "SELECT TOP (10001) " + strings.Join(quoted, ",") + " FROM [" + schema + "].[" + s.String("table") + "] AS target", cols, nil
}

func readSQLServer(ctx context.Context, s Source) ([]any, error) {
	cfg, err := sqlServerConfig(os.Getenv(s.String("dsn_env")))
	if err != nil {
		return nil, err
	}
	q, cols, err := sqlServerQuery(s)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	db := sql.OpenDB(mssql.NewConnectorConfig(cfg))
	defer db.Close()
	db.SetMaxOpenConns(1)
	// SQL Server rejects ReadOnly=true. Enforce SELECT-only credentials at the
	// database boundary. Snapshot provides a consistent view without dirty reads.
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSnapshot})
	if err != nil {
		return nil, ErrObservation
	}
	defer tx.Rollback()
	r, err := tx.QueryContext(ctx, q)
	if err != nil {
		return nil, ErrObservation
	}
	defer r.Close()
	types, err := r.ColumnTypes()
	if err != nil || len(types) != len(cols) {
		return nil, ErrObservation
	}
	rows := []any{}
	total := 2
	for r.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if r.Scan(ptrs...) != nil {
			return nil, ErrObservation
		}
		for i := range values {
			values[i], err = sqlServerValue(values[i], types[i].DatabaseTypeName())
			if err != nil {
				return nil, err
			}
		}
		if err = addRow(&rows, cols, values, &total); err != nil {
			return nil, err
		}
	}
	if r.Err() != nil {
		return nil, ErrObservation
	}
	return rows, nil
}

func sqlServerValue(v any, typ string) (any, error) {
	typ = strings.ToLower(strings.SplitN(typ, "(", 2)[0])
	switch typ {
	case "decimal", "numeric", "money", "smallmoney":
		if v == nil {
			return nil, nil
		}
		if b, ok := v.([]byte); ok {
			return string(b), nil
		}
	case "char", "varchar", "nchar", "nvarchar", "text", "ntext":
		if v == nil {
			return nil, nil
		}
		if s, ok := v.(string); ok {
			return s, nil
		}
	case "tinyint", "smallint", "int", "bigint":
		if v == nil {
			return nil, nil
		}
		if n, ok := v.(int64); ok {
			return json.Number(strconv.FormatInt(n, 10)), nil
		}
	case "bit":
		if v == nil {
			return nil, nil
		}
		if b, ok := v.(bool); ok {
			return b, nil
		}
	case "real", "float":
		if v == nil {
			return nil, nil
		}
		if n, ok := v.(float64); ok && !math.IsNaN(n) && !math.IsInf(n, 0) {
			return n, nil
		}
	case "date", "time", "datetime", "datetime2", "smalldatetime", "datetimeoffset":
		if v == nil {
			return nil, nil
		}
		if t, ok := v.(time.Time); ok {
			switch typ {
			case "date":
				return t.Format("2006-01-02"), nil
			case "time":
				return t.Format("15:04:05.999999999"), nil
			case "datetimeoffset":
				return t.Format(time.RFC3339Nano), nil
			default:
				return t.Format("2006-01-02T15:04:05.999999999"), nil
			}
		}
	}
	// Binary, uniqueidentifier, spatial, variant and XML require explicit future
	// representations; never silently stringify or normalize unsupported values.
	return nil, ErrObservation
}
