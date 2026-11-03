package connectors

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"
)

func TestSQLServerSecurityPolicy(t *testing.T) {
	good := "sqlserver://reader:synthetic@localhost:1433?database=demo&encrypt=true&TrustServerCertificate=false"
	cfg, e := sqlServerConfig(good)
	if e != nil || cfg.TLSConfig.InsecureSkipVerify || !cfg.DisableRetry || cfg.LogFlags != 0 {
		t.Fatalf("valid secure config rejected: %v", e)
	}
	for _, dsn := range []string{
		"", "server=localhost;database=demo", "sqlserver://reader:p@localhost?database=demo",
		good + "&log=63", good + "&change%20password=bad", good + "&encrypt=false", good + "&ENCRYPT=true",
		"sqlserver://reader:p@localhost?database=demo&encrypt=disable",
		"sqlserver://reader:p@localhost?database=demo&encrypt=true&TrustServerCertificate=true",
		"sqlserver://reader:p@localhost/instance?database=demo&encrypt=true",
	} {
		if _, e := sqlServerConfig(dsn); e != ErrObservation {
			t.Errorf("unsafe config accepted")
		}
	}
}

func TestSQLServerQuery(t *testing.T) {
	s := Source{"table": "products", "columns": []any{"id", "price"}}
	q, cols, e := sqlServerQuery(s)
	if e != nil || q != "SELECT TOP (10001) target.[id],target.[price] FROM [dbo].[products] AS target" || len(cols) != 2 {
		t.Fatalf("unexpected query %q %v", q, e)
	}
	for _, bad := range []Source{
		{"table": "x]; DELETE x--", "columns": []any{"id"}},
		{"table": "x", "schema": "dbo].[x", "columns": []any{"id"}},
		{"table": "x", "columns": []any{"id", "id"}},
		{"table": "x", "columns": []any{"COUNT(*)"}},
	} {
		if _, _, e := sqlServerQuery(bad); e != ErrObservation {
			t.Fatal("unsafe identifier accepted")
		}
	}
}

func TestSQLServerValues(t *testing.T) {
	stamp := time.Date(2026, 10, 7, 12, 13, 14, 123456700, time.FixedZone("offset", 3600))
	cases := []struct {
		v    any
		typ  string
		want any
	}{
		{[]byte("9007199254740993.1200"), "decimal(38, 4)", "9007199254740993.1200"},
		{int64(9007199254740993), "bigint", json.Number("9007199254740993")},
		{nil, "nvarchar", nil}, {true, "bit", true}, {"exact\r\ntext", "nvarchar", "exact\r\ntext"},
		{stamp, "date", "2026-10-07"}, {stamp, "datetime2", "2026-10-07T12:13:14.1234567"},
		{stamp, "datetimeoffset", "2026-10-07T12:13:14.1234567+01:00"},
	}
	for _, c := range cases {
		got, e := sqlServerValue(c.v, c.typ)
		if e != nil || got != c.want {
			t.Errorf("%s: %v %v", c.typ, got, e)
		}
	}
	for _, c := range []struct {
		v   any
		typ string
	}{{[]byte{1}, "varbinary"}, {nil, "xml"}, {math.NaN(), "float"}, {math.Inf(1), "float"}, {"1.20", "decimal"}, {nil, "sql_variant"}} {
		if _, e := sqlServerValue(c.v, c.typ); e != ErrObservation {
			t.Errorf("unsupported %s accepted", c.typ)
		}
	}
}

func TestSQLServerUnavailablePrivate(t *testing.T) {
	t.Setenv("AIVACT_TEST_SQLSERVER", "sqlserver://reader:DO_NOT_EXPOSE@127.0.0.1:1?database=demo&encrypt=true&TrustServerCertificate=false")
	_, e := readSQLServer(context.Background(), Source{"dsn_env": "AIVACT_TEST_SQLSERVER", "table": "products", "columns": []any{"id"}})
	if e != ErrObservation {
		t.Fatalf("unexpected error: %v", e)
	}
}

// TestSQLServerLive is opt-in and expects a SELECT-only login with verified TLS,
// SNAPSHOT isolation enabled, and a pre-provisioned synthetic products table.
func TestSQLServerLive(t *testing.T) {
	if os.Getenv("AIVACT_TEST_SQLSERVER_LIVE_DSN") == "" {
		t.Skip("requires isolated SQL Server fixture")
	}
	rows, err := readSQLServer(context.Background(), Source{"dsn_env": "AIVACT_TEST_SQLSERVER_LIVE_DSN", "table": "products", "columns": []any{"id", "price"}})
	if err != nil {
		t.Fatalf("live observation: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected one synthetic record; got %d", len(rows))
	}
	row, ok := rows[0].(map[string]any)
	if !ok || row["id"] != "SYNTH-001" || row["price"] != "9007199254740993.1200" {
		t.Fatal("live decimal fidelity failed")
	}
}
