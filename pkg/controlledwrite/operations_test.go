package controlledwrite

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRecordOperations(t *testing.T) {
	s, _, _ := fixture(t)
	recordOperationSuite(t, s)
}

// The same assertions run against SQLite and real PostgreSQL in the CI matrix.
func recordOperationSuite(t *testing.T, s *Store) {
	ctx := context.Background()
	for _, scenario := range []string{"lifecycle", "delete-recreate", "absent-insert-delete", "destination-race", "unrelated-record", "audit-rollback", "incoming-cascade", "constraint-replace", "old-format"} {
		t.Run(scenario, func(t *testing.T) {
			query := func(q string) string {
				if s.postgres {
					q = strings.ReplaceAll(q, "cw_operations", "public.cw_operations")
					q = strings.ReplaceAll(q, "cw_child", "public.cw_child")
				}
				return sqlFor(s.postgres, q)
			}
			exec := func(q string, args ...any) {
				t.Helper()
				if _, e := s.db.Exec(query(q), args...); e != nil {
					t.Fatal(e)
				}
			}

			table := "cw_operations"
			typ := "INTEGER"
			if s.postgres {
				typ = "BIGINT"
			}
			exec(fmt.Sprintf("CREATE TABLE %s(id TEXT NOT NULL PRIMARY KEY,revision %s NOT NULL,name TEXT NOT NULL)", table, typ))
			defer s.db.Exec(query("DROP TABLE " + table))
			exec("INSERT INTO " + table + " VALUES('A',0,'Original'),('B',0,'Other')")
			r := Request{Table: table, Key: "id", ID: "A", Version: "revision"}
			approve := func(r Request) string {
				t.Helper()
				id, e := s.Approve(ctx, r, time.Hour)
				if e != nil {
					t.Fatal(e)
				}
				return id
			}
			commit := func(r Request) Receipt {
				t.Helper()
				id := approve(r)
				v, e := s.Execute(ctx, id)
				if e != nil || v.Operation != operation(r) {
					t.Fatal(v, e)
				}
				if _, e = s.Execute(ctx, id); !errors.Is(e, ErrDenied) {
					t.Fatal("replay", e)
				}
				return v
			}
			check := func(id string, count int, name string) {
				t.Helper()
				var n int
				if e := s.db.QueryRow(sqlFor(s.postgres, "SELECT count(*) FROM "+table+" WHERE id=?"), id).Scan(&n); e != nil || n != count {
					t.Fatal(id, n, e)
				}
				if count != 0 {
					var value string
					if e := s.db.QueryRow(sqlFor(s.postgres, "SELECT name FROM "+table+" WHERE id=?"), id).Scan(&value); e != nil || value != name {
						t.Fatal(value, e)
					}
				}
			}
			switch scenario {
			case "lifecycle":
				r.Operation = "insert"
				r.ID = "C"
				r.Changes = map[string]string{"name": "New"}
				if receipt := commit(r); receipt.Revision != 0 {
					t.Fatal(receipt)
				}
				check("C", 1, "New")
				r.Operation = "rename"
				r.NewID = "D"
				r.Changes = nil
				if receipt := commit(r); receipt.Revision != 1 {
					t.Fatal(receipt)
				}
				check("C", 0, "")
				check("D", 1, "New")
				r.Operation = "delete"
				r.ID = "D"
				r.NewID = ""
				commit(r)
				check("D", 0, "")
				check("B", 1, "Other")
			case "delete-recreate":
				r.Changes = map[string]string{"name": "Stale approval"}
				old := approve(r)
				r.Operation = "delete"
				r.Changes = nil
				commit(r)
				r.Operation = "insert"
				r.Changes = map[string]string{"name": "Original"}
				commit(r)
				if _, e := s.Execute(ctx, old); !errors.Is(e, ErrStale) {
					t.Fatal("old approval revived", e)
				}
				check("A", 1, "Original")
			case "absent-insert-delete":
				r.Operation = "insert"
				r.ID = "C"
				r.Changes = map[string]string{"name": "New"}
				old := approve(r)
				commit(r)
				r.Operation = "delete"
				r.Changes = nil
				commit(r)
				if _, e := s.Execute(ctx, old); !errors.Is(e, ErrStale) {
					t.Fatal("absence approval revived", e)
				}
			case "destination-race":
				r.Operation = "rename"
				r.NewID = "C"
				old := approve(r)
				i := r
				i.Operation = "insert"
				i.ID = "C"
				i.NewID = ""
				i.Changes = map[string]string{"name": "Racing"}
				commit(i)
				if _, e := s.Execute(ctx, old); !errors.Is(e, ErrStale) {
					t.Fatal(e)
				}
				check("A", 1, "Original")
				check("C", 1, "Racing")
			case "unrelated-record":
				r.Operation = "delete"
				a := approve(r)
				r.ID = "B"
				commit(r)
				if _, e := s.Execute(ctx, a); e != nil {
					t.Fatal("unrelated approval invalidated", e)
				}
			case "audit-rollback":
				// An audit failure must roll back deletion, generation and grant consumption.
				r.Operation = "delete"
				exec("DELETE FROM _aivact_write_events")
				exec("CREATE UNIQUE INDEX cw_audit_reject ON _aivact_write_events(approval_id)")
				a := approve(r)
				if _, e := s.Execute(ctx, a); !errors.Is(e, ErrUnavailable) {
					t.Fatal(e)
				}
				check("A", 1, "Original")
				exec("DROP INDEX cw_audit_reject")
				if status, e := s.Status(ctx, a); e != nil || status.State != "approved" {
					t.Fatal("failed transaction changed authority", status, e)
				}
			case "incoming-cascade":
				exec("CREATE TABLE cw_child(parent TEXT REFERENCES " + table + "(id) ON DELETE CASCADE ON UPDATE CASCADE)")
				defer s.db.Exec(query("DROP TABLE cw_child"))
				for _, op := range []string{"delete", "rename", "insert"} {
					r.Operation = op
					r.NewID = ""
					r.Changes = nil
					if op == "rename" {
						r.NewID = "C"
					}
					if op == "insert" {
						r.ID = "C"
						r.Changes = map[string]string{"name": "New"}
					}
					if _, e := s.Approve(ctx, r, time.Hour); !errors.Is(e, ErrRequest) {
						t.Fatal(op, e)
					}
				}
			case "constraint-replace":
				exec("CREATE UNIQUE INDEX cw_unique_name ON " + table + "(name)")
				r.Operation = "insert"
				r.ID = "C"
				r.Changes = map[string]string{"name": "Original"}
				a := approve(r)
				if _, e := s.Execute(ctx, a); !errors.Is(e, ErrUnavailable) {
					t.Fatal(e)
				}
				check("A", 1, "Original")
				check("C", 0, "")
			case "old-format":
				r.Changes = map[string]string{"name": "Changed"}
				a := approve(r)
				// Simulate a version-1 grant lacking identity generation binding.
				exec("UPDATE "+ledger+" SET payload=replace(payload,'\"format\":2','\"format\":1') WHERE id=?", a)
				if _, e := s.Execute(ctx, a); !errors.Is(e, ErrRequest) {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestOperationRequestBoundaries(t *testing.T) {
	s, _, _ := fixture(t)
	for _, r := range []Request{
		{Operation: "insert", Table: "records", Key: "id", ID: "C", Version: "revision", Changes: map[string]string{"price": "1"}},
		{Operation: "delete", Table: "records", Key: "id", ID: "P001", Version: "revision", Changes: map[string]string{"price": "1"}},
		{Operation: "rename", Table: "records", Key: "id", ID: "P001", NewID: "P001", Version: "revision"},
		{Operation: "execute-sql", Table: "records", Key: "id", ID: "P001", Version: "revision"},
	} {
		if _, e := s.Approve(context.Background(), r, time.Hour); !errors.Is(e, ErrRequest) {
			t.Fatal(r, e)
		}
	}
}
