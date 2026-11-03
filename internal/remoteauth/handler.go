// Package remoteauth provides opt-in, single-tenant machine-client authentication.
package remoteauth

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Aivact/Aivact/internal/jsonutil"
	"github.com/Aivact/Aivact/internal/mcpserver"
	"github.com/Aivact/Aivact/pkg/aivact"
	"github.com/Aivact/Aivact/pkg/controlledwrite"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Policy is trusted operator configuration, never accepted from an MCP caller.
type Policy struct {
	Resource         string              `json:"resource"`
	Issuer           string              `json:"issuer"`
	IntrospectionURL string              `json:"introspection_url"`
	ClientID         string              `json:"client_id"`
	SecretEnv        string              `json:"client_secret_env"`
	CAFile           string              `json:"ca_file,omitempty"`
	Tasks            map[string][]string `json:"tasks"`
}

var denied = errors.New("Access denied")

func Load(path string) (Policy, error) {
	var p Policy
	f, e := os.Open(path)
	if e != nil {
		return p, errors.New("Authorization configuration unavailable")
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil || len(b) > 65536 {
		return p, errors.New("Authorization configuration exceeds limit")
	}
	if _, e = jsonutil.Decode(b); e != nil {
		return p, errors.New("Invalid authorization configuration")
	}
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.DisallowUnknownFields()
	if d.Decode(&p) != nil {
		return p, errors.New("Invalid authorization configuration")
	}
	return p, nil
}
func httpsURL(s string) (*url.URL, error) {
	u, e := url.Parse(s)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, denied
	}
	return u, nil
}

func New(v *aivact.Verifier, p Policy) (http.Handler, error) { return newHandler(v, nil, p) }

// NewExecution protects the separate execution endpoint. Policy task IDs are approval IDs.
func NewExecution(store *controlledwrite.Store, p Policy) (http.Handler, error) {
	if store == nil {
		return nil, errors.New("Execution store required")
	}
	return newHandler(nil, store, p)
}
func newHandler(v *aivact.Verifier, store *controlledwrite.Store, p Policy) (http.Handler, error) {
	endpoint, scope := "/mcp", "aivact:verify"
	if store != nil {
		endpoint, scope = "/execute", "aivact:execute"
	}
	resource, e := httpsURL(p.Resource)
	if e != nil || resource.Path != endpoint {
		return nil, errors.New("Resource must use the configured HTTPS endpoint path")
	}
	if _, e = httpsURL(p.Issuer); e != nil {
		return nil, errors.New("Issuer must be HTTPS")
	}
	if _, e = httpsURL(p.IntrospectionURL); e != nil {
		return nil, errors.New("Introspection endpoint must be HTTPS")
	}
	secret := os.Getenv(p.SecretEnv)
	if p.ClientID == "" || secret == "" || len(p.Tasks) == 0 {
		return nil, errors.New("Authorization credentials and task policy are required")
	}
	allow := map[string]map[string]bool{}
	for subject, ids := range p.Tasks {
		if subject == "" || len(ids) == 0 {
			return nil, errors.New("Empty task policy")
		}
		allow[subject] = map[string]bool{}
		for _, id := range ids {
			if !aivact.ValidTaskID(id) {
				return nil, errors.New("Invalid policy task identifier")
			}
			allow[subject][id] = true
		}
	}
	roots, e := x509.SystemCertPool()
	if e != nil {
		roots = x509.NewCertPool()
	}
	if p.CAFile != "" {
		b, e := os.ReadFile(p.CAFile)
		if e != nil || len(b) > 65536 || !roots.AppendCertsFromPEM(b) {
			return nil, errors.New("Authorization CA unavailable")
		}
	}
	client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots}, MaxConnsPerHost: 8, MaxIdleConnsPerHost: 8}, CheckRedirect: func(*http.Request, []*http.Request) error { return denied }}
	verifyToken := func(ctx context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		if len(token) == 0 || len(token) > 8192 {
			return nil, auth.ErrInvalidToken
		}
		form := url.Values{"token": {token}, "token_type_hint": {"access_token"}}
		req, e := http.NewRequestWithContext(ctx, "POST", p.IntrospectionURL, strings.NewReader(form.Encode()))
		if e != nil {
			return nil, auth.ErrInvalidToken
		}
		req.SetBasicAuth(p.ClientID, secret)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		resp, e := client.Do(req)
		if e != nil {
			return nil, auth.ErrInvalidToken
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, auth.ErrInvalidToken
		}
		b, e := io.ReadAll(io.LimitReader(resp.Body, 65537))
		if e != nil || len(b) > 65536 {
			return nil, auth.ErrInvalidToken
		}
		if _, e = jsonutil.Decode(b); e != nil {
			return nil, auth.ErrInvalidToken
		}
		var c struct {
			Active bool            `json:"active"`
			Sub    string          `json:"sub"`
			Iss    string          `json:"iss"`
			Aud    json.RawMessage `json:"aud"`
			Exp    int64           `json:"exp"`
			Nbf    int64           `json:"nbf"`
			Scope  string          `json:"scope"`
		}
		if json.Unmarshal(b, &c) != nil || !c.Active || c.Sub == "" || c.Iss != p.Issuer || c.Exp <= time.Now().Unix() || c.Nbf > time.Now().Unix() {
			return nil, auth.ErrInvalidToken
		}
		var audiences []string
		var audience string
		if json.Unmarshal(c.Aud, &audience) == nil {
			audiences = []string{audience}
		} else if json.Unmarshal(c.Aud, &audiences) != nil {
			return nil, auth.ErrInvalidToken
		}
		match := false
		for _, a := range audiences {
			if a == p.Resource {
				match = true
			}
		}
		if !match {
			return nil, auth.ErrInvalidToken
		}
		return &auth.TokenInfo{UserID: c.Sub, Expiration: time.Unix(c.Exp, 0), Scopes: strings.Fields(c.Scope)}, nil
	}
	var transport http.Handler
	if store != nil {
		transport = executionHandler(store, allow)
	} else {
		server := mcpserver.NewAuthorized(v, func(ctx context.Context, task string) bool {
			info := auth.TokenInfoFromContext(ctx)
			return info != nil && allow[info.UserID][task]
		})
		// Exact Host and Origin checks below replace SDK localhost protection.
		transport = mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, DisableLocalhostProtection: true})
	}
	metadata := resource.Scheme + "://" + resource.Host + "/.well-known/oauth-protected-resource" + endpoint
	protected := auth.RequireBearerToken(verifyToken, &auth.RequireBearerTokenOptions{Scopes: []string{scope}, ResourceMetadataURL: metadata})(transport)
	slots := make(chan struct{}, 8)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != resource.Host || len(r.Header.Values("Origin")) != 0 {
			http.Error(w, "Request not permitted", 403)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/.well-known/oauth-protected-resource"+endpoint {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"resource": p.Resource, "authorization_servers": []string{p.Issuer}, "scopes_supported": []string{scope}, "bearer_methods_supported": []string{"header"}})
			return
		}
		if r.URL.Path != endpoint || r.URL.RawQuery != "" {
			http.NotFound(w, r)
			return
		}
		if len(r.Header.Values("Authorization")) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer resource_metadata="+strconv.Quote(metadata))
			http.Error(w, "Unauthorized", 401)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			w.Header().Set("Retry-After", "1")
			http.Error(w, "Busy", 503)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		protected.ServeHTTP(w, r)
	}), nil
}
