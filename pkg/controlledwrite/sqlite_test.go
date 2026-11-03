package controlledwrite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func fixture(t *testing.T) (*Store, *sql.DB, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "records.db")
	db, e := sql.Open("sqlite", p)
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(`CREATE TABLE records (id TEXT NOT NULL PRIMARY KEY, revision INTEGER NOT NULL, price TEXT NOT NULL, name TEXT NOT NULL); INSERT INTO records VALUES ('P001',0,'10.00','Item'),('P002',0,'20.00','Other')`)
	if e != nil {
		t.Fatal(e)
	}
	s, e := Open(p)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close(); db.Close() })
	return s, db, p
}
func request() Request {
	return Request{Table: "records", Key: "id", ID: "P001", Version: "revision", Changes: map[string]string{"price": "12.00"}}
}
func approve(t *testing.T, s *Store) string {
	t.Helper()
	id, e := s.Approve(context.Background(), request(), time.Hour)
	if e != nil {
		t.Fatal(e)
	}
	return id
}
func price(t *testing.T, db *sql.DB, id string) string {
	t.Helper()
	var v string
	if e := db.QueryRow("SELECT price FROM records WHERE id=?", id).Scan(&v); e != nil {
		t.Fatal(e)
	}
	return v
}
func TestExecuteAtomicAndReplay(t *testing.T) {
	s, db, p := fixture(t)
	id := approve(t, s)
	r, e := s.Execute(context.Background(), id)
	if e != nil || r.Revision != 1 {
		t.Fatalf("%+v %v", r, e)
	}
	if price(t, db, "P001") != "12.00" || price(t, db, "P002") != "20.00" {
		t.Fatal("scope")
	}
	s2, e := Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer s2.Close()
	if _, e = s2.Execute(context.Background(), id); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
	if e = s2.Revoke(context.Background(), id); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
}
func TestRejectStaleRevokedExpiredSchema(t *testing.T) {
	for _, name := range []string{"revision", "field", "revoked", "expired", "schema", "absent"} {
		t.Run(name, func(t *testing.T) {
			s, db, _ := fixture(t)
			id := approve(t, s)
			want := ErrStale
			var e error
			switch name {
			case "revision":
				_, e = db.Exec("UPDATE records SET revision=1 WHERE id='P001'")
			case "field":
				_, e = db.Exec("UPDATE records SET name='Changed' WHERE id='P001'")
			case "revoked":
				e = s.Revoke(context.Background(), id)
				want = ErrDenied
			case "expired":
				_, e = db.Exec("UPDATE "+ledger+" SET expires=0 WHERE id=?", id)
				want = ErrDenied
			case "schema":
				_, e = db.Exec("CREATE INDEX extra ON records(price)")
			case "absent":
				_, e = db.Exec("DELETE FROM records WHERE id='P001'")
			}
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.Execute(context.Background(), id); !errors.Is(e, want) {
				t.Fatalf("want %v got %v", want, e)
			}
			if name != "absent" && price(t, db, "P001") != "10.00" {
				t.Fatal("write despite rejection")
			}
		})
	}
}
func TestConcurrentIndependentExecutors(t *testing.T) {
	s, db, p := fixture(t)
	id := approve(t, s)
	s2, e := Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer s2.Close()
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, x := range []*Store{s, s2} {
		wg.Add(1)
		go func(x *Store) { defer wg.Done(); _, e := x.Execute(context.Background(), id); results <- e }(x)
	}
	wg.Wait()
	close(results)
	passed, denied := 0, 0
	for e := range results {
		if e == nil {
			passed++
		} else if errors.Is(e, ErrDenied) {
			denied++
		} else {
			t.Fatal(e)
		}
	}
	if passed != 1 || denied != 1 {
		t.Fatal(passed, denied)
	}
	if price(t, db, "P001") != "12.00" {
		t.Fatal("missing change")
	}
}
func TestTwoApprovalsCannotOverwrite(t *testing.T) {
	s, _, _ := fixture(t)
	a, b := approve(t, s), approve(t, s)
	if _, e := s.Execute(context.Background(), a); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Execute(context.Background(), b); !errors.Is(e, ErrStale) {
		t.Fatal(e)
	}
}
func TestRejectUnsupported(t *testing.T) {
	for _, name := range []string{"key", "version", "column", "sql", "table", "ttl", "trigger", "foreign-key", "generated"} {
		t.Run(name, func(t *testing.T) {
			s, db, _ := fixture(t)
			r := request()
			ttl := time.Hour
			var e error
			switch name {
			case "key":
				r.Changes = map[string]string{"id": "P003"}
			case "version":
				r.Changes = map[string]string{"revision": "8"}
			case "column":
				r.Changes = map[string]string{"missing": "x"}
			case "sql":
				r.Table = `records; DELETE FROM records`
			case "table":
				r.Table = ledger
			case "ttl":
				ttl = 25 * time.Hour
			case "trigger":
				_, e = db.Exec(`CREATE TRIGGER sideeffect AFTER UPDATE ON records BEGIN DELETE FROM records WHERE id='P002'; END`)
			case "foreign-key":
				_, e = db.Exec(`DROP TABLE records; CREATE TABLE records(id TEXT NOT NULL PRIMARY KEY,revision INTEGER NOT NULL,price TEXT NOT NULL,name TEXT NOT NULL REFERENCES other(id))`)
			case "generated":
				_, e = db.Exec(`ALTER TABLE records ADD COLUMN derived TEXT GENERATED ALWAYS AS (price)`)
			}
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.Approve(context.Background(), r, ttl); !errors.Is(e, ErrRequest) {
				t.Fatalf("%v", e)
			}
		})
	}
}
func TestConstraintRollbackNoReplace(t *testing.T) {
	s, db, _ := fixture(t)
	if _, e := db.Exec(`DROP TABLE records; CREATE TABLE records(id TEXT NOT NULL PRIMARY KEY,revision INTEGER NOT NULL,price TEXT NOT NULL UNIQUE ON CONFLICT REPLACE,name TEXT NOT NULL); INSERT INTO records VALUES ('P001',0,'10.00','Item'),('P002',0,'12.00','Other')`); e != nil {
		t.Fatal(e)
	}
	id := approve(t, s)
	if _, e := s.Execute(context.Background(), id); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	if price(t, db, "P001") != "10.00" || price(t, db, "P002") != "12.00" {
		t.Fatal("rollback or conflict policy failed")
	}
	var state string
	if e := db.QueryRow("SELECT state FROM "+ledger+" WHERE id=?", id).Scan(&state); e != nil || state != "approved" {
		t.Fatal(state, e)
	}
}
func TestLiteralValuesAndCancellation(t *testing.T) {
	s, db, _ := fixture(t)
	r := request()
	r.Changes["price"] = `x'; DELETE FROM records; --`
	id, e := s.Approve(context.Background(), r, time.Hour)
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = s.Execute(ctx, id); e == nil {
		t.Fatal("cancelled execution succeeded")
	}
	if _, e = s.Execute(context.Background(), id); e != nil {
		t.Fatal(e)
	}
	if price(t, db, "P001") != r.Changes["price"] {
		t.Fatal("literal changed")
	}
	if price(t, db, "P002") != "20.00" {
		t.Fatal("injection")
	}
}
func TestRevocationRacesExecution(t *testing.T) {
	s, db, p := fixture(t)
	s2, e := Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer s2.Close()
	id := approve(t, s)
	var wg sync.WaitGroup
	var revoked, executed error
	wg.Add(2)
	go func() { defer wg.Done(); revoked = s.Revoke(context.Background(), id) }()
	go func() { defer wg.Done(); _, executed = s2.Execute(context.Background(), id) }()
	wg.Wait()
	if revoked == nil {
		if !errors.Is(executed, ErrDenied) || price(t, db, "P001") != "10.00" {
			t.Fatal(revoked, executed)
		}
	} else if executed == nil {
		if !errors.Is(revoked, ErrDenied) || price(t, db, "P001") != "12.00" {
			t.Fatal(revoked, executed)
		}
	} else {
		t.Fatal(revoked, executed)
	}
}

func TestApprovalIDBoundary(t *testing.T) {
	s, _, _ := fixture(t)
	for _, id := range []string{"", "../authority", "not-a-grant", "00000000000000000000000000000000"} {
		if _, e := s.Execute(context.Background(), id); !errors.Is(e, ErrDenied) {
			t.Fatal(e)
		}
		if e := s.Revoke(context.Background(), id); !errors.Is(e, ErrDenied) {
			t.Fatal(e)
		}
	}
}
