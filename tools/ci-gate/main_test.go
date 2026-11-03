package main

import (
	"encoding/json"
	"testing"
)

func TestScope(t *testing.T) {
	for _, c := range []struct {
		paths []string
		docs  bool
	}{{nil, false}, {[]string{"README.md", "docs/guide.md"}, true}, {[]string{"README.md", "go.mod"}, false}, {[]string{"docs/walkthrough/app.js"}, false}, {[]string{".github/workflows/ci.yml"}, false}} {
		if docsOnly(c.paths) != c.docs {
			t.Fatalf("wrong scope: %v", c.paths)
		}
	}
}
func TestGate(t *testing.T) {
	for _, full := range []string{"true", "false"} {
		n := map[string]job{"scope": {Result: "success", Outputs: map[string]string{"full": full}}, "publication": {Result: "success"}}
		want := "success"
		if full == "false" {
			want = "skipped"
		}
		for _, k := range []string{"portable-tests", "postgres", "security-and-fuzz", "distribution", "container-smoke"} {
			n[k] = job{Result: want}
		}
		b, _ := json.Marshal(n)
		if err := verify(b); err != nil {
			t.Fatal(err)
		}
		for k, j := range n {
			for _, bad := range []string{"failure", "cancelled", "queued", "", "neutral"} {
				copy := map[string]job{}
				for key, v := range n {
					copy[key] = v
				}
				v := j
				v.Result = bad
				copy[k] = v
				b, _ := json.Marshal(copy)
				if verify(b) == nil {
					t.Fatalf("accepted %s %s", k, bad)
				}
			}
		}
		delete(n, "publication")
		b, _ = json.Marshal(n)
		if verify(b) == nil {
			t.Fatal("accepted missing result")
		}
	}
}
