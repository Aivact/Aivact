package connectors

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelectionCannotHideIncompleteOrAmbiguousSource(t *testing.T) {
	root := t.TempDir()
	source := Source{"kind": "csv", "path": "rows.csv", "selection": map[string]any{"key": "id", "values": []any{"wanted"}}}
	cases := []struct{ name, content string }{
		{"duplicate_unselected", "id,value\nwanted,a\nother,b\nother,c\n"},
		{"empty_unselected_identity", "id,value\nwanted,a\n,b\n"},
		{"malformed_unselected", "id,value\nwanted,a\nother,b,c\n"},
	}
	var big strings.Builder
	big.WriteString("id,value\nwanted,a\n")
	for i := 0; i < MaxRows; i++ {
		fmt.Fprintf(&big, "other%d,b\n", i)
	}
	cases = append(cases, struct{ name, content string }{"oversized_source", big.String()})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if e := os.WriteFile(filepath.Join(root, "rows.csv"), []byte(tc.content), 0600); e != nil {
				t.Fatal(e)
			}
			if _, e := Read(context.Background(), root, source); e == nil {
				t.Fatal("selection hid invalid complete source")
			}
		})
	}
}
