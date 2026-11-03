package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Aivact/Aivact/internal/httpapi"
	"github.com/Aivact/Aivact/pkg/aivact"
)

func main() { os.Exit(run()) }
func env(name, def string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return def
}
func run() int {
	f := flag.NewFlagSet("aivact-api", flag.ContinueOnError)
	config := f.String("config", os.Getenv("AIVACT_CONFIG"), "Operator configuration JSON file")
	host := f.String("host", env("AIVACT_BIND", "127.0.0.1"), "Bind address")
	port := f.String("port", env("AIVACT_PORT", "8080"), "TCP port")
	capacity := f.String("max-concurrent", env("AIVACT_MAX_CONCURRENT", "2"), "Concurrent verifications (1–8)")
	version := f.Bool("version", false, "Print version")
	probe := f.String("healthcheck", "", "Probe a local readiness URL and exit")
	f.Usage = func() {
		fmt.Fprintln(os.Stderr, `Aivact HTTP verification service.
Usage: aivact-api [flags]
       aivact-api --healthcheck http://127.0.0.1:8080/health/ready

Flags override the matching environment settings:
  --config / AIVACT_CONFIG
  --host / AIVACT_BIND (default 127.0.0.1)
  --port / AIVACT_PORT (default 8080)
  --max-concurrent / AIVACT_MAX_CONCURRENT (default 2; range 1–8)

Authentication: set exactly one of AIVACT_API_TOKEN_FILE (preferred) or
AIVACT_API_TOKEN. Never put a real token into command examples or source control.
Prepare contracts first with aivact; this service only verifies existing tasks.
POST /v1/tasks/{task_id}/verify requires Bearer authentication and an empty body.
HTTP 200 contains a report: inspect status (passed, failed, unknown).
Overload returns 503; do not treat transport success as verification success.
Use a trusted TLS gateway for remote access; binding remotely does not enable TLS.

Example:
  aivact-api --config config.json --host 127.0.0.1 --port 8080
Exit codes: 0 clean shutdown/help/version or healthy probe; 1 failed probe; 2 error.

Flags:`)
		f.PrintDefaults()
	}
	if e := f.Parse(os.Args[1:]); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *version {
		fmt.Println(aivact.Version)
		return 0
	}
	if len(f.Args()) > 0 {
		f.Usage()
		return 2
	}
	if *probe != "" {
		c := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, e := c.Get(*probe)
		if e != nil {
			return 1
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return 1
		}
		return 0
	}
	p, e := strconv.Atoi(*port)
	if e != nil || p < 1 || p > 65535 {
		fmt.Fprintln(os.Stderr, "Invalid port")
		return 2
	}
	n, e := strconv.Atoi(*capacity)
	if e != nil {
		fmt.Fprintln(os.Stderr, "Invalid concurrency")
		return 2
	}
	token, e := httpapi.TokenFromEnv()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		return 2
	}
	v, e := aivact.NewVerifier(*config, false)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		return 2
	}
	h, e := httpapi.New(v, token, n, os.Stderr)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		return 2
	}
	s := &http.Server{Addr: net.JoinHostPort(*host, *port), Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if s.Shutdown(shutdown) != nil {
			_ = s.Close()
		}
	}()
	e = s.ListenAndServe()
	stop()
	<-done
	if e != nil && !errors.Is(e, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, "HTTP service unavailable")
		return 2
	}
	return 0
}
