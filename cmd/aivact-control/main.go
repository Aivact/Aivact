// aivact-control is the trusted operator and execution service for controlled writes.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Aivact/Aivact/internal/jsonutil"
	"github.com/Aivact/Aivact/internal/remoteauth"
	"github.com/Aivact/Aivact/pkg/aivact"
	"github.com/Aivact/Aivact/pkg/controlledwrite"
	"github.com/Aivact/Aivact/schemas"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
func run(args []string, out, errout io.Writer) int {
	f := flag.NewFlagSet("aivact-control", flag.ContinueOnError)
	f.SetOutput(errout)
	backend := f.String("backend", "sqlite", "Write adapter: sqlite or postgres")
	dsnEnv := f.String("dsn-env", "", "Environment variable containing the PostgreSQL DSN")
	loopback := f.Bool("allow-loopback-plaintext", false, "Permit PostgreSQL plaintext only to a literal loopback IP")
	database := f.String("database", "", "Existing protected SQLite database")
	request := f.String("request", "", "Operator-approved request JSON (approve only)")
	ttl := f.Duration("ttl", time.Minute, "Approval lifetime, 1s to 24h")
	listen := f.String("listen", "127.0.0.1:8082", "Loopback listener behind TLS gateway")
	policy := f.String("auth-config", "", "OAuth introspection and approval-ID policy (serve only)")
	after := f.Int64("after", 0, "Export events after this sequence")
	limit := f.Int("limit", 100, "Maximum events to export, 1 to 1000")
	version := f.Bool("version", false, "Print version")
	f.Usage = func() {
		fmt.Fprintln(errout, `Usage: aivact-control [flags] COMMAND [APPROVAL_ID]
Commands: approve, execute, revoke, status, invalidate, events, serve
approve requires --request FILE. execute, revoke and status require APPROVAL_ID.
Only serve is intended for actor requests; all other commands are trusted operator tools.
serve exposes POST /execute with OAuth scope aivact:execute and per-approval permission.
It does not expose approval creation, revocation, values or audit export.
invalidate revokes all pending approvals for isolated recovery or containment.
A commit receipt is not a verification verdict. Independently verify before acceptance.
Exit codes: 0 success; 2 rejected or unknown. Flags must precede the command.`)
		f.PrintDefaults()
	}
	if e := f.Parse(args); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *version {
		fmt.Fprintln(out, aivact.Version)
		return 0
	}
	a := f.Args()
	if len(a) == 0 || (*backend == "sqlite" && *database == "") || (*backend == "postgres" && (*dsnEnv == "" || *database != "")) || (*backend != "sqlite" && *backend != "postgres") {
		f.Usage()
		return 2
	}
	needID := a[0] == "execute" || a[0] == "revoke" || a[0] == "status"
	if (needID && len(a) != 2) || (!needID && len(a) != 1) {
		f.Usage()
		return 2
	}
	switch a[0] {
	case "approve", "execute", "revoke", "status", "invalidate", "events", "serve":
	default:
		f.Usage()
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var s *controlledwrite.Store
	var e error
	if *backend == "postgres" {
		s, e = controlledwrite.OpenPostgres(os.Getenv(*dsnEnv), *loopback)
	} else {
		s, e = controlledwrite.Open(*database)
	}
	if e != nil {
		fmt.Fprintln(errout, e)
		return 2
	}
	defer s.Close()
	var result any
	switch a[0] {
	case "approve":
		var r controlledwrite.Request
		r, e = loadRequest(*request)
		if e == nil {
			var id string
			id, e = s.Approve(ctx, r, *ttl)
			result = map[string]any{"approval_id": id}
		}
	case "execute":
		result, e = s.Execute(ctx, a[1])
	case "revoke":
		e = s.Revoke(ctx, a[1])
		result = map[string]any{"state": "revoked"}
	case "status":
		result, e = s.Status(ctx, a[1])
	case "invalidate":
		var n int64
		n, e = s.InvalidatePending(ctx)
		result = map[string]any{"invalidated": n}
	case "events":
		result, e = s.Events(ctx, *after, *limit)
	case "serve":
		host, _, err := net.SplitHostPort(*listen)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !ip.IsLoopback() {
			e = errors.New("Listener must be a loopback IP")
			break
		}
		var p remoteauth.Policy
		p, e = remoteauth.Load(*policy)
		if e != nil {
			break
		}
		var h http.Handler
		h, e = remoteauth.NewExecution(s, p)
		if e != nil {
			break
		}
		server := &http.Server{Addr: *listen, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
		go func() {
			<-ctx.Done()
			shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = server.Shutdown(shutdown)
		}()
		e = server.ListenAndServe()
		if errors.Is(e, http.ErrServerClosed) {
			return 0
		}
		if e != nil {
			e = errors.New("Execution listener unavailable")
		}
	}
	if e != nil {
		fmt.Fprintln(errout, e)
		return 2
	}
	if json.NewEncoder(out).Encode(result) != nil {
		return 2
	}
	return 0
}
func loadRequest(path string) (controlledwrite.Request, error) {
	var r controlledwrite.Request
	f, e := os.Open(path)
	if e != nil {
		return r, controlledwrite.ErrRequest
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 1_000_001))
	if e != nil || len(b) > 1_000_000 {
		return r, controlledwrite.ErrRequest
	}
	value, e := jsonutil.Decode(b)
	if e != nil || schemas.Validate("control-request", value) != nil {
		return r, controlledwrite.ErrRequest
	}
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.DisallowUnknownFields()
	if d.Decode(&r) != nil {
		return r, controlledwrite.ErrRequest
	}
	return r, nil
}
