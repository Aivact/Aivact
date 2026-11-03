# Integrations

Verification entry points use the same verifier. Preparation is a trusted operator operation;
remote callers provide only a prepared task ID. Never let the acting agent rewrite
its requirements, configuration, source connection or prepared contract.

## CLI

```sh
aivact --config /absolute/config.json validate-config
aivact --config /absolute/config.json prepare approved-recipe
aivact --config /absolute/config.json verify TASK_ID
aivact --config /absolute/config.json verify TASK_ID --include-values
```

Commands print JSON results. Exit 0 means successful preparation/validation or a passed
verdict, 1 means failed, and 2 means unknown/error. Treat unknown as non-acceptance.
`validate-config` validates schema/source references without creating state or contacting
sources. `verify` requires existing prepared state. Use `--help` and `--version` on each
executable. Use the installed binary's absolute path when configuring another application.

## MCP

An MCP client supporting stdio can start the Go server:

```json
{
  "mcpServers": {
    "aivact": {
      "command": "/absolute/path/to/aivact-mcp",
      "args": ["--config", "/absolute/operator/config.json"]
    }
  }
}
```

The tool is `verify_task` with `{"task_id":"32-lowercase-hex-characters"}`. It returns
structured report content and declares read-only/non-destructive annotations. Annotations
are descriptive; enforcement comes from fixed sources and read-only credentials. No tool
prepares contracts, changes recipes, runs arbitrary SQL or chooses a URL. Standard output
is reserved for MCP protocol traffic. The server uses the official Go MCP SDK. This example uses local stdio. An optional [authenticated remote endpoint](remote-identity.md) is available for machine clients. Configure clients according
to their own supported MCP settings; field nesting can differ between host applications.

## HTTP

Configure exactly one of `AIVACT_API_TOKEN_FILE` and `AIVACT_API_TOKEN`. The token must
be 32 to 512 printable, nonspace ASCII characters. Prefer a mounted secret file. Token values
are never accepted from configuration JSON or the query string.

```sh
aivact-api --config /absolute/config.json --host 127.0.0.1 --port 8080 --max-concurrent 2
```

| Route | Authentication | Result |
| --- | --- | --- |
| `GET /health/live` | None | Process liveness |
| `GET /health/ready` | None | Root and private state availability |
| `POST /v1/tasks/{task_id}/verify` | Bearer | Report, always summary evidence |
| `GET /v1/openapi.json` | Bearer | OpenAPI 3.1 schema |
| `GET /metrics` | Bearer | Low-cardinality counters and duration sum |

Verification accepts no body; nonempty/chunked POSTs return 413. Invalid IDs return 422,
authentication failures 401, and saturated capacity 503 with `Retry-After: 1`. A valid
request can return HTTP 200 with an unknown or failed verdict: inspect `status`.
The single token authorizes every prepared task in that instance. Put remote traffic
behind authenticated infrastructure with TLS, connection/rate limits and egress rules.
HTTP logs contain event/request ID, status and duration, not source rows or task IDs.

## Go embedding

Use `import "github.com/Aivact/Aivact/pkg/aivact"` from this module.
A versioned external install requires a published release. For example, within a function:

```go
v, err := aivact.NewVerifier(configPath, false)
if err != nil { return err }
summary := false
report, err := v.Verify(ctx, taskID, &summary)
```

`NewVerifier(path, true)` is for trusted preparation. `Prepare(ctx, recipe)` creates the
contract. `Verify(ctx, id, nil)` follows local evidence configuration; an explicit false
forces summaries. The verifier is safe for concurrent calls. JSON-like values use
`json.Number`, preserving integer/float distinctions and large integers. Applications
should not rely on concrete driver error strings. The Go API remains unstable during alpha.

Agents written in Python, JavaScript or other languages can use MCP, HTTP or the CLI;
the application and the verifier need not use the same implementation language.

## Controlled execution and additional systems

See [controlled writes](controlled-writes.md) for the separate experimental Go
execution package and authenticated service and runnable example. For other databases, protocols and sector pilots,
use the [interoperability matrix](../design/interoperability.md); a verifier connector
does not imply a qualified write adapter.
