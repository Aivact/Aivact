package controlledwrite

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Aivact/Aivact/pkg/aivact"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestPostgresControlledWrites(t *testing.T) {
	dsn := os.Getenv("AIVACT_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires isolated PostgreSQL test cluster")
	}
	s, e := OpenPostgres(dsn, true)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	ctx := context.Background()
	_, e = s.db.Exec(`CREATE TABLE public.cw_records(id TEXT NOT NULL PRIMARY KEY,revision BIGINT NOT NULL,price TEXT NOT NULL,name TEXT NOT NULL);INSERT INTO public.cw_records VALUES ('P001',0,'10.00','Item'),('P002',0,'20.00','Other')`)
	if e != nil {
		t.Fatal(e)
	}
	defer s.db.Exec(`DROP TABLE public.cw_records;DROP TABLE public._aivact_write_events;DROP TABLE public._aivact_write_grants`)
	req := Request{Table: "cw_records", Key: "id", ID: "P001", Version: "revision", Changes: map[string]string{"price": "12.00"}}
	approve := func() string {
		t.Helper()
		id, e := s.Approve(ctx, req, time.Hour)
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	check := func(want string) {
		t.Helper()
		var v string
		if e := s.db.QueryRow("SELECT price FROM public.cw_records WHERE id='P001'").Scan(&v); e != nil || v != want {
			t.Fatal(v, e)
		}
	}
	t.Run("commit-replay-audit", func(t *testing.T) {
		id := approve()
		r, e := s.Execute(ctx, id)
		if e != nil || r.Revision != 1 {
			t.Fatal(r, e)
		}
		check("12.00")
		if _, e = s.Execute(ctx, id); !errors.Is(e, ErrDenied) {
			t.Fatal(e)
		}
		ev, e := s.Events(ctx, 0, 100)
		if e != nil || len(ev) != 2 || ev[1].Kind != "committed" {
			t.Fatal(ev, e)
		}
	})
	t.Run("stale", func(t *testing.T) {
		id := approve()
		if _, e = s.db.Exec("UPDATE public.cw_records SET revision=revision+1,name='changed' WHERE id='P001'"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.Execute(ctx, id); !errors.Is(e, ErrStale) {
			t.Fatal(e)
		}
	})
	t.Run("revoke-expiry", func(t *testing.T) {
		id := approve()
		if e = s.Revoke(ctx, id); e != nil {
			t.Fatal(e)
		}
		if _, e = s.Execute(ctx, id); !errors.Is(e, ErrDenied) {
			t.Fatal(e)
		}
		id = approve()
		if _, e = s.db.Exec("UPDATE public._aivact_write_grants SET expires=0 WHERE id=$1", id); e != nil {
			t.Fatal(e)
		}
		if _, e = s.Execute(ctx, id); !errors.Is(e, ErrDenied) {
			t.Fatal(e)
		}
	})
	t.Run("competing-process-connections", func(t *testing.T) {
		other, e := OpenPostgres(dsn, true)
		if e != nil {
			t.Fatal(e)
		}
		defer other.Close()
		id := approve()
		results := make(chan error, 2)
		var wg sync.WaitGroup
		for _, x := range []*Store{s, other} {
			wg.Add(1)
			go func(x *Store) { defer wg.Done(); _, e := x.Execute(ctx, id); results <- e }(x)
		}
		wg.Wait()
		close(results)
		ok, denied := 0, 0
		for e := range results {
			if e == nil {
				ok++
			} else if errors.Is(e, ErrDenied) {
				denied++
			} else {
				t.Fatal(e)
			}
		}
		if ok != 1 || denied != 1 {
			t.Fatal(ok, denied)
		}
	})
	t.Run("constraint-rollback", func(t *testing.T) {
		if _, e = s.db.Exec("ALTER TABLE public.cw_records ADD CONSTRAINT cw_price UNIQUE(price)"); e != nil {
			t.Fatal(e)
		}
		r := req
		r.Changes = map[string]string{"price": "20.00"}
		id, e := s.Approve(ctx, r, time.Hour)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.Execute(ctx, id); !errors.Is(e, ErrUnavailable) {
			t.Fatal(e)
		}
		check("12.00")
		st, e := s.Status(ctx, id)
		if e != nil || st.State != "approved" {
			t.Fatal(st, e)
		}
	})
	t.Run("schema-drift", func(t *testing.T) {
		id := approve()
		if _, e = s.db.Exec("ALTER TABLE public.cw_records ADD CONSTRAINT cw_name UNIQUE(name)"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.Execute(ctx, id); !errors.Is(e, ErrStale) {
			t.Fatal(e)
		}
	})
	t.Run("containment", func(t *testing.T) {
		id := approve()
		if _, e = s.InvalidatePending(ctx); e != nil {
			t.Fatal(e)
		}
		if _, e = s.Execute(ctx, id); !errors.Is(e, ErrDenied) {
			t.Fatal(e)
		}
	})
	t.Run("independent-verification", func(t *testing.T) {
		var rev int64
		if e := s.db.QueryRow("SELECT revision FROM public.cw_records WHERE id='P001'").Scan(&rev); e != nil {
			t.Fatal(e)
		}
		dir := t.TempDir()
		cfg := map[string]any{"root": dir, "state": filepath.Join(dir, "state"), "sources": map[string]any{"records": map[string]any{"kind": "postgres", "selection_read": "query", "selection": map[string]any{"key": "id", "values": []string{"P001"}}, "dsn_env": "AIVACT_TEST_POSTGRES_DSN", "table": "cw_records", "columns": []string{"id", "revision", "price", "name"}}}, "recipes": map[string]any{"change": map[string]any{"source": "records", "key": "id", "updates": map[string]any{"P001": map[string]any{"price": "13.00", "revision": rev + 1}}}}}
		b, e := json.Marshal(cfg)
		if e != nil {
			t.Fatal(e)
		}
		file := filepath.Join(dir, "config.json")
		if e = os.WriteFile(file, b, 0600); e != nil {
			t.Fatal(e)
		}
		v, e := aivact.NewVerifier(file, true)
		if e != nil {
			t.Fatal(e)
		}
		task, e := v.Prepare(ctx, "change")
		if e != nil {
			t.Fatal(e)
		}
		r := req
		r.Changes = map[string]string{"price": "13.00"}
		id, e := s.Approve(ctx, r, time.Hour)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.Execute(ctx, id); e != nil {
			t.Fatal(e)
		}
		report, e := v.Verify(ctx, task["task_id"].(string), nil)
		if e != nil || report["status"] != "passed" {
			t.Fatal(report, e)
		}
	})
	t.Run("database-permission-boundary", func(t *testing.T) {
		if _, e = s.db.Exec(`CREATE ROLE cw_reader; CREATE ROLE cw_actor; GRANT cw_reader,cw_actor TO CURRENT_USER; GRANT SELECT ON public.cw_records TO cw_reader`); e != nil {
			t.Fatal(e)
		}
		defer s.db.Exec(`REVOKE SELECT ON public.cw_records FROM cw_reader;DROP ROLE cw_reader;DROP ROLE cw_actor`)
		c, e := s.db.Conn(ctx)
		if e != nil {
			t.Fatal(e)
		}
		defer c.Close()
		for _, check := range []struct {
			role, query string
			denied      bool
		}{
			{"cw_reader", "SELECT price FROM public.cw_records", false},
			{"cw_reader", "UPDATE public.cw_records SET price='bad'", true},
			{"cw_actor", "SELECT price FROM public.cw_records", true},
			{"cw_actor", "UPDATE public.cw_records SET price='bad'", true},
			{"cw_actor", "SELECT payload FROM public._aivact_write_grants", true},
		} {
			if _, e = c.ExecContext(ctx, "BEGIN;SET LOCAL ROLE "+check.role); e != nil {
				_, _ = c.ExecContext(ctx, "ROLLBACK")
				t.Fatal(e)
			}
			_, err := c.ExecContext(ctx, check.query)
			_, rollback := c.ExecContext(ctx, "ROLLBACK")
			if rollback != nil || (check.denied && err == nil) || (!check.denied && err != nil) {
				t.Fatal(check.role, err, rollback)
			}
		}
	})
	t.Run("unsupported-trigger", func(t *testing.T) {
		_, e = s.db.Exec(`CREATE FUNCTION public.cw_noop() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';CREATE TRIGGER cw_trigger BEFORE UPDATE ON public.cw_records FOR EACH ROW EXECUTE FUNCTION public.cw_noop()`)
		if e != nil {
			t.Fatal(e)
		}
		defer s.db.Exec("DROP TRIGGER cw_trigger ON public.cw_records;DROP FUNCTION public.cw_noop()")
		if _, e = s.Approve(ctx, req, time.Hour); !errors.Is(e, ErrRequest) {
			t.Fatal(e)
		}
	})
	t.Run("record-operations", func(t *testing.T) { recordOperationSuite(t, s) })
}
func TestPostgresTransportPolicy(t *testing.T) {
	for _, dsn := range []string{"postgres://user@remote.example/db?sslmode=disable", "postgres://user@127.0.0.1/db?sslmode=prefer", "postgres://user@remote.example/db?sslmode=require"} {
		if _, e := OpenPostgres(dsn, false); !errors.Is(e, ErrRequest) {
			t.Fatal("insecure policy accepted", e)
		}
	}
}
