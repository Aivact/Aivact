package controlledwrite

import (
	"context"
	"database/sql"
	"time"
)

// ApprovalStatus is metadata only. It never exposes baseline or approved values.
type ApprovalStatus struct {
	ID      string `json:"approval_id"`
	State   string `json:"state"`
	Expires int64  `json:"expires_unix_ns"`
}

// Event records a committed lifecycle transition. This local ledger is protected
// by database permissions; it is not tamper-proof against its administrator.
type Event struct {
	Sequence int64  `json:"sequence"`
	ID       string `json:"approval_id"`
	Kind     string `json:"event"`
	At       int64  `json:"occurred_unix_ns"`
}

func event(ctx context.Context, c *connection, id, kind string) error {
	_, e := c.ExecContext(ctx, "INSERT INTO _aivact_write_events(approval_id,event,occurred_ns) VALUES(?,?,?)", id, kind, time.Now().UnixNano())
	if e != nil {
		return ErrUnavailable
	}
	return nil
}
func (s *Store) Status(ctx context.Context, id string) (ApprovalStatus, error) {
	if !approvalID.MatchString(id) {
		return ApprovalStatus{}, ErrDenied
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	result := ApprovalStatus{ID: id}
	e := s.db.QueryRowContext(ctx, sqlFor(s.postgres, "SELECT state,expires FROM "+quote(ledger)+" WHERE id=?"), id).Scan(&result.State, &result.Expires)
	if e == sql.ErrNoRows {
		return ApprovalStatus{}, ErrDenied
	}
	if e != nil {
		return ApprovalStatus{}, ErrUnavailable
	}
	if result.State == "approved" && time.Now().UnixNano() >= result.Expires {
		result.State = "expired"
	}
	return result, nil
}

// InvalidatePending withdraws all unused authority, for isolated restoration or
// an operator containment action. It does not undo committed business changes.
func (s *Store) InvalidatePending(ctx context.Context) (int64, error) {
	var n int64
	e := s.transaction(ctx, func(c *connection) error {
		_, e := c.ExecContext(ctx, "INSERT INTO _aivact_write_events(approval_id,event,occurred_ns) SELECT id,'invalidated',? FROM "+quote(ledger)+" WHERE state='approved'", time.Now().UnixNano())
		if e != nil {
			return ErrUnavailable
		}
		res, e := c.ExecContext(ctx, "UPDATE "+quote(ledger)+" SET state='revoked' WHERE state='approved'")
		if e != nil {
			return ErrUnavailable
		}
		n, e = res.RowsAffected()
		if e != nil {
			return ErrUnavailable
		}
		return nil
	})
	if e != nil {
		return 0, e
	}
	return n, nil
}

// Events exports a bounded page for forwarding to a protected audit sink. Persist
// the sequence checkpoint only after delivery. Restores require a new export epoch.
func (s *Store) Events(ctx context.Context, after int64, limit int) ([]Event, error) {
	if after < 0 || limit < 1 || limit > 1000 {
		return nil, ErrRequest
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, e := s.db.QueryContext(ctx, sqlFor(s.postgres, "SELECT sequence,approval_id,event,occurred_ns FROM _aivact_write_events WHERE sequence>? ORDER BY sequence LIMIT ?"), after, limit)
	if e != nil {
		return nil, ErrUnavailable
	}
	defer rows.Close()
	result := []Event{}
	for rows.Next() {
		var v Event
		if rows.Scan(&v.Sequence, &v.ID, &v.Kind, &v.At) != nil {
			return nil, ErrUnavailable
		}
		result = append(result, v)
	}
	if rows.Err() != nil {
		return nil, ErrUnavailable
	}
	return result, nil
}
