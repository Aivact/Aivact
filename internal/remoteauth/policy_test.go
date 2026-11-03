package remoteauth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPolicyFileBoundaries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "policy.json")
	for _, body := range []string{`{"resource":"https://one/mcp","resource":"https://two/mcp"}`, `{"unexpected":true}`, `[]`, `{} {}`, string(make([]byte, 65537))} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("invalid policy accepted")
		}
	}
}

func FuzzHTTPSPolicyURL(f *testing.F) {
	for _, s := range []string{"https://verify.example/mcp", "http://localhost/mcp", "https://u:p@host/mcp", "https://host/mcp?token=secret", "https://host/mcp#fragment", "https://[::1]:8443/mcp"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		u, err := httpsURL(s)
		if err == nil && (u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "") {
			t.Fatal("unsafe URL accepted")
		}
	})
}
