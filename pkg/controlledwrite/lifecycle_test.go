package controlledwrite

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
)

func TestLifecycleAuditAndContainment(t *testing.T) {
	s, _, _ := fixture(t)
	ctx := context.Background()
	a, b := approve(t, s), approve(t, s)
	if _, e := s.Execute(ctx, a); e != nil {
		t.Fatal(e)
	}
	n, e := s.InvalidatePending(ctx)
	if e != nil || n != 1 {
		t.Fatal(n, e)
	}
	for id, want := range map[string]string{a: "consumed", b: "revoked"} {
		v, e := s.Status(ctx, id)
		if e != nil || v.State != want {
			t.Fatal(v, e)
		}
	}
	if _, e = s.Execute(ctx, b); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
	events, e := s.Events(ctx, 0, 2)
	if e != nil || len(events) != 2 {
		t.Fatal(events, e)
	}
	events, e = s.Events(ctx, events[1].Sequence, 100)
	if e != nil || len(events) != 2 || events[0].Kind != "committed" || events[1].Kind != "invalidated" {
		t.Fatal(events, e)
	}
	if n, e = s.InvalidatePending(ctx); e != nil || n != 0 {
		t.Fatal(n, e)
	}
}
func TestAuditFailureRollsBackMutation(t *testing.T) {
	s, db, _ := fixture(t)
	if _, e := db.Exec("CREATE UNIQUE INDEX one_event_per_approval ON _aivact_write_events(approval_id)"); e != nil {
		t.Fatal(e)
	}
	id := approve(t, s)
	if _, e := s.Execute(context.Background(), id); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	if price(t, db, "P001") != "10.00" {
		t.Fatal("mutation survived audit failure")
	}
	v, e := s.Status(context.Background(), id)
	if e != nil || v.State != "approved" {
		t.Fatal(v, e)
	}
}
func TestBoundedExecutionSequence(t *testing.T) {
	s, _, _ := fixture(t)
	ctx := context.Background()
	for i := 0; i < 100; i++ {
		id := approve(t, s)
		r, e := s.Execute(ctx, id)
		if e != nil || r.Revision != int64(i+1) {
			t.Fatalf("iteration %d: %v %v", i, r, e)
		}
	}
	events, e := s.Events(ctx, 0, 1000)
	if e != nil || len(events) != 200 {
		t.Fatal(len(events), e)
	}
	for i, v := range events {
		if v.Sequence != int64(i+1) {
			t.Fatal(fmt.Sprint(v))
		}
	}
}

func TestRestoredAuthorityInvalidation(t *testing.T) {
	s, db, _ := fixture(t)
	ctx := context.Background()
	id := approve(t, s)
	path := filepath.Join(t.TempDir(), "restored.db")
	if _, e := db.Exec("VACUUM INTO ?", path); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Execute(ctx, id); e != nil {
		t.Fatal(e)
	}
	restored, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close()
	// A snapshot legitimately contains the old unused authority: isolate before opening service.
	before, e := restored.Status(ctx, id)
	if e != nil || before.State != "approved" {
		t.Fatal(before, e)
	}
	if n, e := restored.InvalidatePending(ctx); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	if _, e := restored.Execute(ctx, id); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
}

func TestUnknownGrantFormatRejected(t *testing.T) {
	s, db, _ := fixture(t)
	id := approve(t, s)
	if _, e := db.Exec("UPDATE "+ledger+" SET payload=json_set(payload,'$.format',999) WHERE id=?", id); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Execute(context.Background(), id); !errors.Is(e, ErrRequest) {
		t.Fatal(e)
	}
	if price(t, db, "P001") != "10.00" {
		t.Fatal("unknown format executed")
	}
}
