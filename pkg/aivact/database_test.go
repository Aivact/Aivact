package aivact

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Aivact/Aivact/internal/storage"
	"github.com/Aivact/Aivact/internal/testutil"

	"github.com/jackc/pgx/v5"
)

func TestSQLiteEndToEnd(t *testing.T) {
	f := testutil.New(t)
	db, e := sql.Open("sqlite", filepath.Join(f.Dir, "data.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(`CREATE TABLE products(id TEXT,price TEXT,name TEXT);INSERT INTO products VALUES ('P001','10.00','First'),('P002','20.00','Second')`); e != nil {
		t.Fatal(e)
	}
	f.Source(map[string]any{"kind": "sqlite", "path": "data.db", "table": "products", "columns": []any{"id", "price", "name"}})
	f.Save(t)
	v, id := prepare(t, f)
	verify(t, v, id, "failed")
	if _, e = db.Exec(`UPDATE products SET price='49.90' WHERE id='P001'`); e != nil {
		t.Fatal(e)
	}
	verify(t, v, id, "passed")
}

func TestSQLiteDateTextChangeIsDetected(t *testing.T) {
	f := testutil.New(t)
	db, e := sql.Open("sqlite", filepath.Join(f.Dir, "data.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(`CREATE TABLE products(id TEXT,price TEXT,name DATETIME);INSERT INTO products VALUES ('P001','10.00','2026-10-06 12:00:00')`); e != nil {
		t.Fatal(e)
	}
	f.Source(map[string]any{"kind": "sqlite", "path": "data.db", "table": "products", "columns": []any{"id", "price", "name"}})
	f.Save(t)
	v, id := prepare(t, f)
	if _, e = db.Exec(`UPDATE products SET price='49.90',name='2026-10-06T12:00:00Z'`); e != nil {
		t.Fatal(e)
	}
	verify(t, v, id, "failed")
}

func TestPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("AIVACT_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set AIVACT_TEST_POSTGRES_DSN to an isolated disposable PostgreSQL database")
	}
	ctx := context.Background()
	admin, e := pgx.Connect(ctx, dsn)
	if e != nil {
		t.Fatal("PostgreSQL test connection unavailable")
	}
	defer admin.Close(ctx)
	name := "aivact_" + storage.ID()
	role := "reader_" + storage.ID()
	password := storage.ID()
	table := pgx.Identifier{name}.Sanitize()
	quotedRole := pgx.Identifier{role}.Sanitize()
	if _, e = admin.Exec(ctx, `CREATE TABLE `+table+`(id TEXT PRIMARY KEY,price NUMERIC(10,2),name TEXT);INSERT INTO `+table+` VALUES ('P001',10.00,'First'),('P002',20.00,'Second')`); e != nil {
		t.Fatal(e)
	}
	defer func() {
		_, _ = admin.Exec(ctx, `DROP TABLE IF EXISTS `+table)
		_, _ = admin.Exec(ctx, `DROP ROLE IF EXISTS `+quotedRole)
	}()
	// Generated identifiers/password contain only known alphanumeric characters.
	if _, e = admin.Exec(ctx, `CREATE ROLE `+quotedRole+` LOGIN PASSWORD '`+password+`';GRANT USAGE ON SCHEMA public TO `+quotedRole+`;GRANT SELECT ON `+table+` TO `+quotedRole); e != nil {
		t.Fatal(e)
	}
	u, e := url.Parse(dsn)
	if e != nil || !strings.HasPrefix(u.Scheme, "postgres") {
		t.Fatal("integration DSN must be a postgres URL")
	}
	u.User = url.UserPassword(role, password)
	t.Setenv("AIVACT_CONNECTOR_TEST_DSN", u.String())
	f := testutil.New(t)
	f.Source(map[string]any{"kind": "postgres", "table": name, "columns": []any{"id", "price", "name"}, "dsn_env": "AIVACT_CONNECTOR_TEST_DSN"})
	f.Save(t)
	v, id := prepare(t, f)
	verify(t, v, id, "failed")
	if _, e = admin.Exec(ctx, `UPDATE `+table+` SET price=49.90 WHERE id='P001'`); e != nil {
		t.Fatal(e)
	}
	verify(t, v, id, "passed")
	if _, e = admin.Exec(ctx, `UPDATE `+table+` SET name='Changed' WHERE id='P002'`); e != nil {
		t.Fatal(e)
	}
	verify(t, v, id, "failed")
	reader, e := pgx.Connect(ctx, u.String())
	if e != nil {
		t.Fatal("reader unavailable")
	}
	defer reader.Close(ctx)
	if _, e = reader.Exec(ctx, `UPDATE `+table+` SET price=0`); e == nil {
		t.Fatal("SELECT-only role could write")
	}
	if _, e = admin.Exec(ctx, `REVOKE USAGE ON SCHEMA public FROM `+quotedRole); e != nil {
		t.Fatal(e)
	}

	t.Run("JSON_and_array_fidelity", func(t *testing.T) {
		// Reuse the isolated table/admin role; these types were accepted by the prototype.
		if _, e = admin.Exec(ctx, `ALTER TABLE `+table+` ADD COLUMN payload JSONB,ADD COLUMN matrix INTEGER[][];UPDATE `+table+` SET payload='{"large":123456789012345678901234567890,"items":[true,2]}',matrix=ARRAY[[1,2],[3,4]]`); e != nil {
			t.Fatal(e)
		}
		t.Setenv("AIVACT_CONNECTOR_TEST_DSN", dsn)
		f := testutil.New(t)
		f.Source(map[string]any{"kind": "postgres", "table": name, "columns": []any{"id", "price", "name", "payload", "matrix"}, "dsn_env": "AIVACT_CONNECTOR_TEST_DSN"})
		f.Save(t)
		v, id := prepare(t, f)
		verify(t, v, id, "passed")
		if _, e = admin.Exec(ctx, `UPDATE `+table+` SET matrix=ARRAY[1,2,3,4] WHERE id='P001'`); e != nil {
			t.Fatal(e)
		}
		verify(t, v, id, "failed")
		if _, e = admin.Exec(ctx, `UPDATE `+table+` SET matrix=ARRAY[[1,2],[3,4]],payload='{"large":123456789012345678901234567891,"items":[true,2]}' WHERE id='P001'`); e != nil {
			t.Fatal(e)
		}
		verify(t, v, id, "failed")
	})
}
