package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/Aivact/Aivact/internal/remoteauth"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Aivact/Aivact/internal/mcpserver"
	"github.com/Aivact/Aivact/pkg/aivact"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() { os.Exit(run()) }
func run() int {
	f := flag.NewFlagSet("aivact-mcp", flag.ContinueOnError)
	config := f.String("config", os.Getenv("AIVACT_CONFIG"), "Operator configuration JSON file")
	listen := f.String("listen", "", "Opt-in loopback HTTP listener behind a trusted TLS gateway")
	authConfig := f.String("auth-config", "", "Operator OAuth introspection and per-task authorization policy")
	version := f.Bool("version", false, "Print version")
	f.Usage = func() {
		fmt.Fprintln(os.Stderr, `Aivact MCP server over standard input/output.
Usage: aivact-mcp --config FILE
       AIVACT_CONFIG=config.json aivact-mcp

Launch this process from an MCP-compatible client. stdout is reserved for MCP
protocol messages during service operation; diagnostics go to stderr.
The verify_task tool accepts an operator-prepared task_id. Prepare contracts
before the actor runs with: aivact --config config.json prepare RECIPE
The tool returns structured passed, failed, or unknown reports. It cannot prepare
contracts or write business data. Failed and unknown both block acceptance.
--config overrides AIVACT_CONFIG. Optional machine-client HTTP transport:
  --listen 127.0.0.1:8081 --auth-config authorization.json
Both options are required together. Place this loopback listener behind a TLS
gateway preserving the configured resource Host. No browser login is provided.
Exit codes: 0 clean stop/help/version; 2 configuration or transport error.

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
	if *config == "" || len(f.Args()) > 0 {
		f.Usage()
		return 2
	}
	v, e := aivact.NewVerifier(*config, false)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		return 2
	}
	if (*listen == "") != (*authConfig == "") {
		fmt.Fprintln(os.Stderr, "Both --listen and --auth-config are required")
		return 2
	}
	if *listen != "" {
		host, _, err := net.SplitHostPort(*listen)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !ip.IsLoopback() {
			fmt.Fprintln(os.Stderr, "HTTP listener must use a loopback IP")
			return 2
		}
		policy, err := remoteauth.Load(*authConfig)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		handler, err := remoteauth.New(v, policy)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		server := &http.Server{Addr: *listen, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		go func() {
			<-ctx.Done()
			shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = server.Shutdown(shutdown)
		}()
		if err = server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "HTTP MCP listener unavailable")
			return 2
		}
		return 0
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if e = mcpserver.New(v).Run(ctx, &mcp.StdioTransport{}); e != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "MCP transport unavailable")
		return 2
	}
	return 0
}
