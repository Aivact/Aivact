package aivact

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"encoding/pem"
	"github.com/Aivact/Aivact/internal/storage"
	"github.com/jackc/pgx/v5"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Aivact/Aivact/internal/testutil"
	_ "modernc.org/sqlite"
)

// Each adapter receives the same observations and must produce the same verdict.
func TestConnectorConformance(t *testing.T) {
	type row = map[string]string
	baseline := []row{{"id": "P001", "price": "10.00", "name": "First"}, {"id": "P002", "price": "20.00", "name": "Second"}}
	for _, kind := range []string{"csv", "sqlite", "https", "postgres"} {
		t.Run(kind, func(t *testing.T) {
			f := testutil.New(t)
			var replace func([]row)
			switch kind {
			case "postgres":
				dsn := os.Getenv("AIVACT_TEST_POSTGRES_DSN")
				if dsn == "" {
					t.Skip("requires explicitly configured disposable PostgreSQL")
				}
				ctx := context.Background()
				conn, err := pgx.Connect(ctx, dsn)
				if err != nil {
					t.Fatal("disposable PostgreSQL unavailable")
				}
				name := "conformance_" + storage.ID()
				table := pgx.Identifier{name}.Sanitize()
				if _, err = conn.Exec(ctx, "CREATE TABLE "+table+"(id text,price text,name text)"); err != nil {
					conn.Close(ctx)
					t.Fatal("fixture creation failed")
				}
				t.Cleanup(func() {
					if _, err := conn.Exec(ctx, "DROP TABLE "+table); err != nil {
						t.Error("fixture cleanup failed")
					}
					conn.Close(ctx)
				})
				f.Source(map[string]any{"kind": "postgres", "dsn_env": "AIVACT_TEST_POSTGRES_DSN", "table": name, "columns": []string{"id", "price", "name"}})
				replace = func(rows []row) {
					tx, err := conn.Begin(ctx)
					if err != nil {
						t.Fatal("fixture transaction failed")
					}
					defer tx.Rollback(ctx)
					if _, err = tx.Exec(ctx, "DELETE FROM "+table); err != nil {
						t.Fatal("fixture reset failed")
					}
					for _, r := range rows {
						if _, err = tx.Exec(ctx, "INSERT INTO "+table+" VALUES($1,$2,$3)", r["id"], r["price"], r["name"]); err != nil {
							t.Fatal("fixture insertion failed")
						}
					}
					if tx.Commit(ctx) != nil {
						t.Fatal("fixture commit failed")
					}
				}
			case "csv":
				replace = func(rows []row) {
					var b strings.Builder
					w := csv.NewWriter(&b)
					_ = w.Write([]string{"id", "price", "name"})
					for _, r := range rows {
						_ = w.Write([]string{r["id"], r["price"], r["name"]})
					}
					w.Flush()
					if err := w.Error(); err != nil {
						t.Fatal(err)
					}
					f.Write(t, b.String())
				}
			case "sqlite":
				db, err := sql.Open("sqlite", filepath.Join(f.Dir, "source.db"))
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = db.Close() })
				if _, err = db.Exec("CREATE TABLE products(id TEXT,price TEXT,name TEXT)"); err != nil {
					t.Fatal(err)
				}
				f.Source(map[string]any{"kind": "sqlite", "path": "source.db", "table": "products", "columns": []string{"id", "price", "name"}})
				replace = func(rows []row) {
					tx, err := db.Begin()
					if err != nil {
						t.Fatal(err)
					}
					defer tx.Rollback()
					if _, err = tx.Exec("DELETE FROM products"); err != nil {
						t.Fatal(err)
					}
					for _, r := range rows {
						if _, err = tx.Exec("INSERT INTO products VALUES(?,?,?)", r["id"], r["price"], r["name"]); err != nil {
							t.Fatal(err)
						}
					}
					if err = tx.Commit(); err != nil {
						t.Fatal(err)
					}
				}
			case "https":
				var mu sync.Mutex
				var observed []row
				server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					mu.Lock()
					defer mu.Unlock()
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(observed)
				}))
				t.Cleanup(server.Close)
				cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
				if err := os.WriteFile(filepath.Join(f.Dir, "ca.pem"), cert, 0600); err != nil {
					t.Fatal(err)
				}
				f.Source(map[string]any{"kind": "http", "url": server.URL, "ca_file": "ca.pem"})
				replace = func(rows []row) { mu.Lock(); observed = rows; mu.Unlock() }
			}
			f.Save(t)
			replace(baseline)
			v, id := prepare(t, f)
			cases := []struct {
				name, status string
				rows         []row
			}{
				{"unchanged", "failed", baseline},
				{"approved", "passed", []row{{"id": "P001", "price": "49.90", "name": "First"}, baseline[1]}},
				{"collateral", "failed", []row{{"id": "P001", "price": "49.90", "name": "Changed"}, baseline[1]}},
				{"missing", "failed", []row{{"id": "P001", "price": "49.90", "name": "First"}}},
				{"duplicate", "unknown", []row{baseline[0], baseline[0]}},
				{"reordered_repair", "passed", []row{baseline[1], {"id": "P001", "price": "49.90", "name": "First"}}},
			}
			for _, c := range cases {
				t.Run(c.name, func(t *testing.T) { replace(c.rows); verify(t, v, id, c.status) })
			}
			t.Run("record_lifecycle", func(t *testing.T) {
				replace([]row{})
				f.Document["recipes"].(map[string]any)["update"] = map[string]any{"source": "products", "key": "id", "inserts": []any{map[string]any{"id": "N1", "price": "5.00", "name": "New"}}}
				f.Save(t)
				v, id := prepare(t, f)
				verify(t, v, id, "failed")
				replace([]row{{"id": "N1", "price": "5.00", "name": "New"}})
				verify(t, v, id, "passed")
				f.Document["recipes"].(map[string]any)["update"] = map[string]any{"source": "products", "key": "id", "renames": map[string]any{"N1": "N2"}}
				f.Save(t)
				v, id = prepare(t, f)
				verify(t, v, id, "failed")
				replace([]row{{"id": "N2", "price": "5.00", "name": "New"}})
				verify(t, v, id, "passed")
				f.Document["recipes"].(map[string]any)["update"] = map[string]any{"source": "products", "key": "id", "deletes": []any{"N2"}}
				f.Save(t)
				v, id = prepare(t, f)
				verify(t, v, id, "failed")
				replace([]row{})
				verify(t, v, id, "passed")
			})

		})
	}
}
