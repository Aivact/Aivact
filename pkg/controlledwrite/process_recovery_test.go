package controlledwrite

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Each phase is a distinct process; committed grants and consumption must survive abrupt exit.
func TestApprovalProcessRecovery(t *testing.T) {
	if phase := os.Getenv("AIVACT_RECOVERY_PHASE"); phase != "" {
		p := os.Getenv("AIVACT_RECOVERY_DB")
		s, err := Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		idPath := p + ".approval"
		switch phase {
		case "approve":
			id, err := s.Approve(context.Background(), request(), time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(idPath, []byte(id), 0600); err != nil {
				t.Fatal(err)
			}
		case "interrupt":
			db, err := sql.Open("sqlite", p)
			if err != nil {
				t.Fatal(err)
			}
			tx, err := db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := tx.Exec("UPDATE records SET price='999.00' WHERE id='P001'"); err != nil {
				t.Fatal(err)
			}
			// Exit without rollback or connection cleanup while a write is pending.
			os.Exit(23)
		case "execute", "replay":
			id, err := os.ReadFile(idPath)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.Execute(context.Background(), string(id))
			if phase == "execute" && err != nil {
				t.Fatal(err)
			}
			if phase == "replay" && !errors.Is(err, ErrDenied) {
				t.Fatalf("replay: %v", err)
			}
		default:
			t.Fatal("unknown phase")
		}
		// Skip deferred cleanup after a committed approval or execution.
		if phase != "replay" {
			os.Exit(23)
		}
		return
	}
	p := filepath.Join(t.TempDir(), "records.db")
	db, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE records (id TEXT NOT NULL PRIMARY KEY, revision INTEGER NOT NULL, price TEXT NOT NULL, name TEXT NOT NULL); INSERT INTO records VALUES ('P001',0,'10.00','Item'),('P002',0,'20.00','Other')`)
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"approve", "interrupt", "execute", "replay"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestApprovalProcessRecovery$", "-test.v")
		cmd.Env = append(os.Environ(), "AIVACT_RECOVERY_PHASE="+phase, "AIVACT_RECOVERY_DB="+p)
		out, err := cmd.CombinedOutput()
		wantExit := 23
		if phase == "replay" {
			wantExit = 0
		}
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != wantExit {
			t.Fatalf("%s: %v\n%s", phase, err, out)
		}
		t.Logf("separate process %s passed", phase)
	}
	if price(t, db, "P001") != "12.00" || price(t, db, "P002") != "20.00" {
		t.Fatal("unexpected persisted records")
	}
	var revision int
	if err := db.QueryRow("SELECT revision FROM records WHERE id='P001'").Scan(&revision); err != nil || revision != 1 {
		t.Fatalf("revision %d: %v", revision, err)
	}
}
