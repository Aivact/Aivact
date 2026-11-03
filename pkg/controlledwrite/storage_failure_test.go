package controlledwrite

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Exhaust the fixture's SQLite page budget without filling the host disk. This
// exercises SQLITE_FULL during execution after approval has already persisted.
func TestSQLiteFullRollbackAndRecovery(t *testing.T) {
	s, db, _ := fixture(t)
	ctx := context.Background()
	r := request()
	r.Changes["price"] = strings.Repeat("x", 32768)
	id, err := s.Approve(ctx, r, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var pages int
	if err = s.db.QueryRow("PRAGMA page_count").Scan(&pages); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(fmt.Sprintf("PRAGMA max_page_count=%d", pages)); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Execute(ctx, id); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("full database should fail closed: %v", err)
	}
	if got := price(t, db, "P001"); got != "10.00" {
		t.Fatalf("partial mutation: %q", got)
	}
	var revision int
	if err = db.QueryRow("SELECT revision FROM records WHERE id='P001'").Scan(&revision); err != nil || revision != 0 {
		t.Fatalf("revision: %d, %v", revision, err)
	}
	status, err := s.Status(ctx, id)
	if err != nil || status.State != "approved" {
		t.Fatalf("approval consumed on failure: %+v %v", status, err)
	}
	events, err := s.Events(ctx, 0, 100)
	if err != nil || len(events) != 1 || events[0].Kind != "approved" {
		t.Fatalf("unexpected audit history: %+v %v", events, err)
	}
	if _, err = s.db.Exec(fmt.Sprintf("PRAGMA max_page_count=%d", pages+100)); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Execute(ctx, id); err != nil {
		t.Fatalf("reconciled retry: %v", err)
	}
	if got := price(t, db, "P001"); got != r.Changes["price"] {
		t.Fatal("recovery did not apply exact approved value")
	}
	if _, err = s.Execute(ctx, id); !errors.Is(err, ErrDenied) {
		t.Fatalf("replay after recovery: %v", err)
	}
}
