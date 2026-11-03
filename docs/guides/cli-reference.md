# Command-line reference

Aivact supplies three executables: `aivact` for trusted preparation and verification,
`aivact-mcp` for a local MCP client, and `aivact-api` for HTTP integrations.
All support `--help`, `-h`, and `--version` without requiring configuration or credentials.
See [installation](installation.md) to build or install the executables and
[use cases](use-cases.md) for a complete dataset and configuration.

## Operator and CI command

```sh
aivact --help
aivact help prepare
aivact verify --help
aivact --config config.json validate-config
aivact --config config.json prepare price-update
# Replace TASK_ID with the task_id returned by prepare.
aivact --config config.json verify TASK_ID
```

Place `--config FILE` before the command. This executable requires the explicit
flag; it does not fall back to `AIVACT_CONFIG`. `prepare` takes an existing recipe
name and writes its protected contract before the actor runs. `verify` takes that
contract's task identifier. Neither command updates business data.

`validate-config` validates configuration structure and semantics without reading
the data source. Success does not establish network access, credentials or permissions.

`verify TASK_ID --include-values` requests full evidence and can reveal sensitive
values. Without this flag, detail follows operator configuration. JSON reports go
to stdout; help and usage errors go to stderr.

| Exit code | Meaning | Automation action |
| --- | --- | --- |
| 0 | Passed verification or successful preparation/configuration/help/version | Continue after checking the intended command |
| 1 | Failed verification | Block acceptance |
| 2 | Unknown result, invalid invocation or operational error | Block acceptance and investigate |

## Local MCP service

```sh
aivact-mcp --help
aivact-mcp --config config.json
```

Configure the MCP client to launch this process with the explicit arguments above,
or supply `AIVACT_CONFIG`. The flag overrides that variable. MCP uses stdin/stdout;
do not send application logs to its stdout. The `verify_task` tool checks an
operator-prepared task; it cannot prepare contracts or write business data.
An opt-in loopback HTTP transport behind a trusted TLS gateway is documented in [remote identity](remote-identity.md). Exit 0 means clean stop/help/version;
exit 2 means a configuration or transport error. A tool's verification verdict is
inside its structured report, not the long-running server's process exit code.

## HTTP service

```sh
aivact-api --help
# Provision a protected token file separately; do not commit it.
AIVACT_API_TOKEN_FILE=/run/secrets/aivact-api-token \
  aivact-api --config config.json --host 127.0.0.1 --port 8080
aivact-api --healthcheck http://127.0.0.1:8080/health/ready
```

| Flag | Environment fallback | Default |
| --- | --- | --- |
| `--config` | `AIVACT_CONFIG` | Required configuration |
| `--host` | `AIVACT_BIND` | `127.0.0.1` |
| `--port` | `AIVACT_PORT` | `8080` |
| `--max-concurrent` | `AIVACT_MAX_CONCURRENT` | `2` (range 1 to 8) |

Supply exactly one of `AIVACT_API_TOKEN_FILE` (preferred) or `AIVACT_API_TOKEN`.
Authentication values are not command-line flags. Prepare contracts before starting
verification. Protect state from actor writes. See [deployment](deployment.md) for
filesystem permissions, containers and TLS termination.

`POST /v1/tasks/{task_id}/verify` uses Bearer authentication and an empty request
body. Inspect the JSON `status` even for HTTP 200: the verdict may be `passed`,
`failed`, or `unknown`. Busy responses use HTTP 503. Binding to a remote interface
does not enable TLS; use a trusted gateway before exposing the service.

Service exit 0 means clean shutdown/help/version; exit 2 means startup/runtime
error. Healthcheck mode is independent of configuration and authentication: exit 0
means its URL returned HTTP 200; exit 1 means it did not. Readiness is not proof
that an external source is reachable or that any task passed verification.
