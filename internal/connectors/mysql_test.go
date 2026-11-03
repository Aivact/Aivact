package connectors

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestMySQLConfigPolicy(t *testing.T) {
	s := Source{"allow_loopback_plaintext": true}
	for _, dsn := range []string{"u:p@tcp(127.0.0.1:3306)/db", "u:p@tcp(db.example:3306)/db?tls=true", "u:p@unix(/tmp/mysql.sock)/db"} {
		c, e := mysqlConfig(t.TempDir(), s, dsn)
		if e != nil {
			t.Fatalf("valid connection rejected: %v", e)
		}
		if c.MultiStatements || c.AllowAllFiles || c.AllowCleartextPasswords || c.ParseTime || c.ReadTimeout == 0 {
			t.Fatal("unsafe driver config")
		}
	}
	for _, dsn := range []string{"", "u:p@tcp(db.example:3306)/db", "u:p@tcp(localhost:3306)/db", "u:p@tcp(127.0.0.1:3306)/db?tls=skip-verify", "u:p@tcp(127.0.0.1:3306)/db?tls=preferred", "u:p@tcp(127.0.0.1:3306)/db?multiStatements=true", "u:p@tcp(127.0.0.1:3306)/db?time_zone=SYSTEM", "u:p@tcp(127.0.0.1:3306)/db?parseTime=true", "u:p@tcp(127.0.0.1:3306)/db?tls=true&tls=false", "u:p@unix(relative)/db"} {
		if _, e := mysqlConfig(t.TempDir(), s, dsn); e != ErrObservation {
			t.Fatal("unsafe connection accepted")
		}
	}
	if _, e := mysqlConfig(t.TempDir(), Source{}, "u:p@tcp(127.0.0.1:3306)/db"); e != ErrObservation {
		t.Fatal("plaintext lacked opt-in")
	}
}
func TestMySQLQueryAndValues(t *testing.T) {
	s := Source{"table": "order", "columns": []any{"id", "select"}}
	q, _, e := mysqlQuery(s)
	if e != nil || q != "SELECT target.`id`,target.`select` FROM `order` AS target LIMIT 10001" {
		t.Fatalf("unsafe query: %s", q)
	}
	s["table"] = "x`; DROP TABLE users"
	if _, _, e = mysqlQuery(s); e != ErrObservation {
		t.Fatal("accepted SQL injection")
	}
	cases := []struct {
		v    any
		typ  string
		want any
	}{
		{[]byte("18446744073709551615"), "UNSIGNED BIGINT", json.Number("18446744073709551615")},
		{[]byte("49.90"), "DECIMAL", "49.90"}, {[]byte("2026-01-02 03:04:05.123456"), "DATETIME", "2026-01-02 03:04:05.123456"},
		{nil, "VARCHAR", nil}, {[]byte("hello"), "TEXT", "hello"}, {[]byte(`{"n":9007199254740993}`), "JSON", map[string]any{"n": json.Number("9007199254740993")}},
	}
	for _, c := range cases {
		got, e := mysqlValue(c.v, c.typ)
		if e != nil || !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%s: %v %v", c.typ, got, e)
		}
	}
	for _, typ := range []string{"BLOB", "BINARY", "VARBINARY", "BIT", "GEOMETRY", "VECTOR"} {
		if _, e := mysqlValue([]byte("x"), typ); e != ErrObservation {
			t.Fatalf("accepted %s", typ)
		}
	}
	if _, e := mysqlValue([]byte{0xff}, "TEXT"); e != ErrObservation {
		t.Fatal("invalid Unicode accepted")
	}
	if _, e := mysqlValue([]byte("NaN"), "DOUBLE"); e != ErrObservation {
		t.Fatal("invalid numeric accepted")
	}
}
func TestMySQLSanitizedFailure(t *testing.T) {
	t.Setenv("AIVACT_MYSQL_TEST_BAD", "secret-user:secret-password@tcp(127.0.0.1:1)/secret-db")
	_, e := readMySQL(context.Background(), t.TempDir(), Source{"dsn_env": "AIVACT_MYSQL_TEST_BAD", "table": "items", "columns": []any{"id"}, "allow_loopback_plaintext": true})
	if e != ErrObservation || strings.Contains(e.Error(), "secret") {
		t.Fatal("error not sanitized")
	}
}

// Explicit integration opt-in. The externally provisioned fixture must contain
// products(id VARCHAR, price DECIMAL(10,2), name VARCHAR), with one P001 row.
func TestMySQLLiveObservation(t *testing.T) {
	if os.Getenv("AIVACT_MYSQL_TEST_DSN") == "" {
		t.Skip("set AIVACT_MYSQL_TEST_DSN for a disposable MySQL/MariaDB fixture")
	}
	s := Source{"dsn_env": "AIVACT_MYSQL_TEST_DSN", "table": "products", "columns": []any{"id", "price", "name"}, "allow_loopback_plaintext": true}
	rows, e := readMySQL(context.Background(), t.TempDir(), s)
	if e != nil {
		t.Fatal(e)
	}
	if len(rows) != 1 || rows[0].(map[string]any)["price"] != "49.90" {
		t.Fatalf("unexpected decimal observation: %#v", rows)
	}
	s["table"] = "nontransactional"
	if _, e = readMySQL(context.Background(), t.TempDir(), s); e != ErrObservation {
		t.Fatal("accepted nontransactional table")
	}
	s["table"] = "product_view"
	if _, e = readMySQL(context.Background(), t.TempDir(), s); e != ErrObservation {
		t.Fatal("accepted view")
	}
}

func TestMySQLTLSAndBounds(t *testing.T) {
	c, e := mysqlConfig(t.TempDir(), Source{}, "u:p@tcp(db.example:3306)/db?tls=true")
	if e != nil || c.TLS == nil || c.TLS.InsecureSkipVerify || c.TLS.ServerName != "db.example" || c.AllowFallbackToPlaintext {
		t.Fatal("TLS verification is not enforced")
	}
	if c.Params["time_zone"] != "'+00:00'" {
		t.Fatal("session must use UTC")
	}
	if _, e := mysqlConfig(t.TempDir(), Source{"ca_file": "missing.pem"}, "u:p@tcp(db.example:3306)/db?tls=true"); e != ErrObservation {
		t.Fatal("missing CA accepted")
	}
	if _, e := mysqlValue([]byte(strings.Repeat("x", MaxBytes+1)), "TEXT"); e != ErrLimit {
		t.Fatal("oversized value accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	t.Setenv("AIVACT_MYSQL_CANCEL", "u:p@tcp(127.0.0.1:1)/db")
	if _, e := readMySQL(ctx, t.TempDir(), Source{"dsn_env": "AIVACT_MYSQL_CANCEL", "table": "products", "columns": []any{"id"}, "allow_loopback_plaintext": true}); e != ErrObservation {
		t.Fatal("cancelled observation did not fail")
	}
}

func TestMySQLLiveTypesAndLimits(t *testing.T) {
	if os.Getenv("AIVACT_MYSQL_TEST_DSN") == "" {
		t.Skip("requires disposable MySQL/MariaDB typed and limit fixtures")
	}
	s := Source{"dsn_env": "AIVACT_MYSQL_TEST_DSN", "table": "typed_values", "columns": []any{"id", "large_n", "moment", "doc", "optional_value"}, "allow_loopback_plaintext": true}
	rows, e := readMySQL(context.Background(), t.TempDir(), s)
	if e != nil || len(rows) != 1 {
		t.Fatalf("typed observation: %v", e)
	}
	r := rows[0].(map[string]any)
	if r["large_n"] != json.Number("18446744073709551615") || r["moment"] != "2026-01-02 03:04:05.123456" || r["optional_value"] != nil {
		t.Fatalf("type fidelity: %#v", r)
	}
	switch doc := r["doc"].(type) {
	case map[string]any:
		if doc["n"] != json.Number("9007199254740993") {
			t.Fatal("JSON precision lost")
		}
	case string:
		if doc != `{"n":9007199254740993}` {
			t.Fatal("MariaDB JSON alias changed")
		}
	default:
		t.Fatal("unexpected JSON representation")
	}
	s["table"] = "too_many"
	s["columns"] = []any{"id"}
	if _, e = readMySQL(context.Background(), t.TempDir(), s); e != ErrLimit {
		t.Fatalf("row cap: %v", e)
	}
	s["table"] = "binary_values"
	s["columns"] = []any{"id", "payload"}
	if _, e = readMySQL(context.Background(), t.TempDir(), s); e != ErrObservation {
		t.Fatal("binary value silently converted")
	}
}
