package connectors

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Aivact/Aivact/internal/jsonutil"
	"github.com/Aivact/Aivact/internal/storage"
	mysql "github.com/go-sql-driver/mysql"
)

// mysqlConfig deliberately accepts only connection identity and tls=true/false.
// DSN session variables, arbitrary driver switches, and TLS downgrade modes are
// rejected instead of allowing them to change observation semantics.
func mysqlConfig(root string, s Source, dsn string) (*mysql.Config, error) {
	if dsn == "" {
		return nil, ErrObservation
	}
	if pos := strings.LastIndex(dsn, "?"); pos >= 0 {
		params, e := url.ParseQuery(dsn[pos+1:])
		if e != nil {
			return nil, ErrObservation
		}
		for k, values := range params {
			if k != "tls" || len(values) != 1 || (values[0] != "true" && values[0] != "false") {
				return nil, ErrObservation
			}
		}
	}
	parsed, e := mysql.ParseDSN(dsn)
	if e != nil || parsed.User == "" || parsed.DBName == "" || len(parsed.Params) != 0 {
		return nil, ErrObservation
	}
	cfg := mysql.NewConfig()
	cfg.User, cfg.Passwd, cfg.Net, cfg.Addr, cfg.DBName = parsed.User, parsed.Passwd, parsed.Net, parsed.Addr, parsed.DBName
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = 5*time.Second, 5*time.Second, 5*time.Second
	cfg.MaxAllowedPacket = MaxBytes
	cfg.Logger = log.New(io.Discard, "", 0)
	cfg.ParseTime = false
	cfg.Params = map[string]string{"time_zone": "'+00:00'"}
	if cfg.Net == "tcp" {
		host, _, e := net.SplitHostPort(cfg.Addr)
		if e != nil {
			return nil, ErrObservation
		}
		allow, _ := s["allow_loopback_plaintext"].(bool)
		ip := net.ParseIP(host)
		loop := ip != nil && ip.IsLoopback()
		if parsed.TLSConfig == "false" || parsed.TLSConfig == "" {
			if !allow || !loop || s.String("ca_file") != "" {
				return nil, ErrObservation
			}
		} else if parsed.TLSConfig == "true" {
			cfg.TLS = &tls.Config{MinVersion: tls.VersionTLS12, ServerName: host}
			if s.String("ca_file") != "" {
				pem, e := storage.Read(root, s.String("ca_file"), MaxBytes)
				if e != nil {
					return nil, ErrObservation
				}
				pool := x509.NewCertPool()
				if !pool.AppendCertsFromPEM(pem) {
					return nil, ErrObservation
				}
				cfg.TLS.RootCAs = pool
			}
		} else {
			return nil, ErrObservation
		}
	} else if cfg.Net != "unix" || !strings.HasPrefix(cfg.Addr, "/") || s.String("ca_file") != "" {
		return nil, ErrObservation
	}
	return cfg, nil
}

func mysqlQuery(s Source) (string, []string, error) {
	_, cols, e := query(s)
	if e != nil {
		return "", nil, e
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = "target.`" + c + "`"
	}
	return "SELECT " + strings.Join(quoted, ",") + " FROM `" + s.String("table") + "` AS target LIMIT 10001", cols, nil
}

func readMySQL(ctx context.Context, root string, s Source) ([]any, error) {
	q, cols, e := mysqlQuery(s)
	if e != nil {
		return nil, e
	}
	cfg, e := mysqlConfig(root, s, os.Getenv(s.String("dsn_env")))
	if e != nil {
		return nil, e
	}
	connector, e := mysql.NewConnector(cfg)
	if e != nil {
		return nil, ErrObservation
	}
	db := sql.OpenDB(connector)
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, e := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if e != nil {
		return nil, ErrObservation
	}
	defer tx.Rollback()
	// Nontransactional engines and views cannot promise an InnoDB snapshot.
	var engine string
	e = tx.QueryRowContext(ctx, "SELECT ENGINE FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND TABLE_TYPE = 'BASE TABLE'", s.String("table")).Scan(&engine)
	if e != nil || !strings.EqualFold(engine, "InnoDB") {
		return nil, ErrObservation
	}
	r, e := tx.QueryContext(ctx, q)
	if e != nil {
		return nil, ErrObservation
	}
	defer r.Close()
	types, e := r.ColumnTypes()
	if e != nil || len(types) != len(cols) {
		return nil, ErrObservation
	}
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
			vals[i], e = mysqlValue(v, types[i].DatabaseTypeName())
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

func mysqlValue(v any, typ string) (any, error) {
	if v == nil {
		return nil, nil
	}
	var text string
	switch x := v.(type) {
	case []byte:
		if len(x) > MaxBytes {
			return nil, ErrLimit
		}
		if !utf8.Valid(x) {
			return nil, ErrObservation
		}
		text = string(x)
	case string:
		text = x
	case int64:
		text = strconv.FormatInt(x, 10)
	case uint64:
		text = strconv.FormatUint(x, 10)
	case float64:
		text = strconv.FormatFloat(x, 'g', -1, 64)
	default:
		return nil, ErrObservation
	}
	switch strings.TrimPrefix(typ, "UNSIGNED ") {
	case "TINYINT", "SMALLINT", "MEDIUMINT", "INT", "BIGINT", "YEAR", "FLOAT", "DOUBLE":
		value, e := jsonutil.Decode([]byte(text))
		if e != nil {
			return nil, ErrObservation
		}
		if _, ok := value.(json.Number); !ok {
			return nil, ErrObservation
		}
		return value, nil
	case "DECIMAL", "NEWDECIMAL", "CHAR", "VARCHAR", "TEXT", "TINYTEXT", "MEDIUMTEXT", "LONGTEXT", "ENUM", "SET", "DATE", "DATETIME", "TIMESTAMP", "TIME":
		return text, nil
	case "JSON":
		value, e := jsonutil.Decode([]byte(text))
		if e != nil {
			return nil, ErrObservation
		}
		return value, nil
	default:
		return nil, ErrObservation
	}
}
