// This example runs trusted approval and execution in one demonstration process.
// Production integrations must separate the agent from both the database and approver.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Aivact/Aivact/pkg/aivact"
	"github.com/Aivact/Aivact/pkg/controlledwrite"
)

func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
func run() error {
	dir, e := os.MkdirTemp("", "aivact-example-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "products.db")
	db, e := sql.Open("sqlite", path)
	if e != nil {
		return e
	}
	_, e = db.Exec(`CREATE TABLE products(id TEXT NOT NULL PRIMARY KEY,revision INTEGER NOT NULL,price TEXT NOT NULL,name TEXT NOT NULL); INSERT INTO products VALUES ('P001',0,'10.00','Item'),('P002',0,'20.00','Other')`)
	db.Close()
	if e != nil {
		return e
	}
	recipes := map[string]any{
		"price-update": map[string]any{"source": "products", "key": "id", "updates": map[string]any{"P001": map[string]any{"price": "12.00", "revision": 1}}},
		"insert":       map[string]any{"source": "products", "key": "id", "inserts": []any{map[string]any{"id": "P003", "revision": 0, "price": "5.00", "name": "New"}}},
		// The gateway increments revision on rename. Express the exact replacement
		// as an approved deletion and insertion in the independent contract.
		"rename": map[string]any{"source": "products", "key": "id", "deletes": []string{"P003"}, "inserts": []any{map[string]any{"id": "P004", "revision": 1, "price": "5.00", "name": "New"}}},
		"delete": map[string]any{"source": "products", "key": "id", "deletes": []string{"P004"}},
	}
	config := map[string]any{"root": dir, "state": filepath.Join(dir, "state"), "sources": map[string]any{"products": map[string]any{"kind": "sqlite", "path": "products.db", "table": "products", "columns": []string{"id", "revision", "price", "name"}}}, "recipes": recipes}
	b, e := json.Marshal(config)
	if e != nil {
		return e
	}
	configPath := filepath.Join(dir, "config.json")
	if e = os.WriteFile(configPath, b, 0600); e != nil {
		return e
	}
	ctx := context.Background()
	s, e := controlledwrite.Open(path)
	if e != nil {
		return e
	}
	defer s.Close()
	v, e := aivact.NewVerifier(configPath, true)
	if e != nil {
		return e
	}
	for _, step := range []struct {
		recipe  string
		request controlledwrite.Request
	}{
		{"price-update", controlledwrite.Request{Table: "products", Key: "id", ID: "P001", Version: "revision", Changes: map[string]string{"price": "12.00"}}},
		{"insert", controlledwrite.Request{Operation: "insert", Table: "products", Key: "id", ID: "P003", Version: "revision", Changes: map[string]string{"price": "5.00", "name": "New"}}},
		{"rename", controlledwrite.Request{Operation: "rename", Table: "products", Key: "id", ID: "P003", NewID: "P004", Version: "revision"}},
		{"delete", controlledwrite.Request{Operation: "delete", Table: "products", Key: "id", ID: "P004", Version: "revision"}},
	} {
		task, e := v.Prepare(ctx, step.recipe)
		if e != nil {
			return e
		}
		id, e := s.Approve(ctx, step.request, time.Minute)
		if e != nil {
			return e
		}
		receipt, e := s.Execute(ctx, id)
		if e != nil {
			return e
		}
		report, e := v.Verify(ctx, task["task_id"].(string), nil)
		if e != nil {
			return e
		}
		if report["status"] != "passed" {
			return fmt.Errorf("%s: independent verification did not pass", step.recipe)
		}
		if _, e = s.Execute(ctx, id); e != controlledwrite.ErrDenied {
			return fmt.Errorf("replay was not rejected")
		}
		if e = json.NewEncoder(os.Stdout).Encode(map[string]any{"operation": receipt.Operation, "execution": "committed", "revision": receipt.Revision, "verification": report["status"], "status_code": report["status_code"], "replay": "rejected"}); e != nil {
			return e
		}
	}
	return nil
}
