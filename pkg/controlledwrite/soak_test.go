package controlledwrite

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"
)

// Opt-in wall-clock qualification. The duration and completed cycles are evidence,
// not a throughput or availability promise. Normal CI retains bounded regressions.
func TestControlledSoak(t *testing.T) {
	seconds, e := strconv.Atoi(os.Getenv("AIVACT_CONTROL_SOAK_SECONDS"))
	if e != nil {
		t.Skip("set AIVACT_CONTROL_SOAK_SECONDS for a timed lifecycle run")
	}
	if seconds < 1 || seconds > 3600 {
		t.Fatal("duration must be 1..3600 seconds")
	}
	for _, backend := range []string{"sqlite", "postgres"} {
		t.Run(backend, func(t *testing.T) {
			var s *Store
			table, typ := "cw_soak", "INTEGER"
			if backend == "sqlite" {
				s, _, _ = fixture(t)
			} else {
				dsn := os.Getenv("AIVACT_TEST_POSTGRES_DSN")
				if dsn == "" {
					t.Skip("requires isolated PostgreSQL fixture")
				}
				s, e = OpenPostgres(dsn, true)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				typ = "BIGINT"
				table = "public.cw_soak"
			}
			if _, e := s.db.Exec("CREATE TABLE " + table + "(id TEXT NOT NULL PRIMARY KEY,revision " + typ + " NOT NULL,value TEXT NOT NULL)"); e != nil {
				t.Fatal(e)
			}
			defer s.db.Exec("DROP TABLE " + table)
			ctx := context.Background()
			end := time.Now().Add(time.Duration(seconds) * time.Second)
			cycles := 0
			for time.Now().Before(end) {
				for _, r := range []Request{
					{Operation: "insert", Table: "cw_soak", Key: "id", ID: "A", Version: "revision", Changes: map[string]string{"value": "approved"}},
					{Operation: "rename", Table: "cw_soak", Key: "id", ID: "A", NewID: "B", Version: "revision"},
					{Operation: "delete", Table: "cw_soak", Key: "id", ID: "B", Version: "revision"},
				} {
					id, e := s.Approve(ctx, r, time.Minute)
					if e != nil {
						t.Fatal(cycles, e)
					}
					cancelled, cancel := context.WithCancel(ctx)
					cancel()
					if _, e = s.Execute(cancelled, id); e == nil {
						t.Fatal("cancelled execution committed")
					}
					if _, e = s.Execute(ctx, id); e != nil {
						t.Fatal(cycles, e)
					}
					if _, e = s.Execute(ctx, id); !errors.Is(e, ErrDenied) {
						t.Fatal("replay", e)
					}
				}
				var rows int
				if e := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&rows); e != nil || rows != 0 {
					t.Fatal(rows, e)
				}
				cycles++
				time.Sleep(100 * time.Millisecond)
			}
			t.Logf("%s: %d seconds, %d complete insert/rename/delete cycles; cancellation and replay rejected", backend, seconds, cycles)
		})
	}
}
