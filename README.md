# Aivact

![Aivact. Verify what AI actually does.](docs/brand/aivact-logo.svg)

Pronounced **EYE-vakt**.

> Aivact guards critical data by constraining autonomous agents to authorised actions and independently checking the results.

[Get started](docs/guides/installation.md) · [Documentation](docs/README.md) · [Integrate](docs/guides/integrations.md) · [Use cases](docs/guides/use-cases.md) · [Validation](docs/quality/release-evidence-map.md) · [Contribute](CONTRIBUTING.md)

## Why Aivact?

An agent reporting success is not evidence that it changed only the approved data.
Aivact compares an explicit contract with independently observed records so your
application can decide whether to accept the result.

- **Define the intended change.** Record the selected data and approved operations before execution.
- **Constrain supported writes.** Use the optional SQLite/PostgreSQL controller to reject expired, revoked, stale or replayed approvals.
- **Check the outcome.** Verify the observed records through CLI, HTTP, MCP or the Go library. Accept only `passed`; investigate `failed` and `unknown`.

For example, approve a product price change from 10 to 12 while preserving its name
and stock count. A matching observation passes. An unapproved stock change fails.
An unavailable source returns unknown. Your application must enforce these outcomes;
verification after a direct external write does not automatically undo that write.

**Release status:** [0.1.0-alpha.2](https://github.com/Aivact/Aivact/releases/tag/v0.1.0-alpha.2), a single-tenant alpha. Start with the
[Linux SQLite/PostgreSQL profile](docs/guides/linux-production-profile.md) and review
[production acceptance gates](docs/maintainers/release-checklist.md) before deployment.

## Aivact in action

![Aivact verifies an approved price update through preparation, controlled execution and independent observation](docs/walkthrough/aivact-in-action.gif)

An operator approves a price change. The agent requests the approved operation.
Aivact checks execution authority, then independently verifies the selected records.
The workflow accepts only **passed / 0**. **Failed / 1** and **unknown / 2** block acceptance.

This synthetic animation illustrates the SQLite/PostgreSQL controlled execution profile.
[Explore the interactive scenarios and integration examples](docs/guides/system-walkthrough.md).
[View the static architecture diagram](docs/walkthrough/architecture.svg).

### Application architecture

![AI agent, business application, controlled execution, source and independent verifier](docs/walkthrough/integration-update.gif)

The application coordinates execution and enforces the verification result.
[See read, create, delete and existing-API animations with integration instructions](docs/guides/application-integration.md).

Controlled execution currently covers approved text-record operations in SQLite and PostgreSQL
through `aivact-control`. Independent verification covers the configured records and
rules across the connectors below. Source permissions govern access outside that scope.

Aivact is an open-source verifier written in Go. An operator prepares an explicit
record-change contract before an AI agent acts. Aivact then independently reads the
configured source and reports **passed**, **failed** or **unknown**. No LLM decides
the verdict. Within the configured records and fields, a valid observation with
unrequested changes, missing rows or extra rows fails verification.
Unavailable or ambiguous evidence returns unknown; callers must not treat it as success.

This is **0.1.0-alpha.2**, a single-tenant alpha. Update-only contracts use
`exact-update/1`; explicit record operations use `exact-records/1`. It verifies observable records, not arbitrary claims or intent.

## Included now

| Interface or connector | Behavior |
| --- | --- |
| `aivact` | Operator preparation, local verification and configuration validation |
| `aivact-mcp` | Stdio or optional authenticated HTTP MCP, exposing only `verify_task(task_id)` |
| `aivact-api` | Authenticated HTTP verification, readiness, metrics and OpenAPI |
| `aivact-control` | Approved SQLite/PostgreSQL text-record operations with expiry, revocation, stale-state checks and replay rejection |
| CSV | Strict UTF-8 table reads within an approved filesystem root |
| SQLite | Read-only database access, explicit table and columns |
| PostgreSQL | Read-only repeatable-read transaction, explicit table and columns |
| MySQL / MariaDB | InnoDB read-only repeatable-read; [setup and limits](docs/guides/mysql.md) |
| MongoDB | Snapshot reads on replica sets; [setup and limits](docs/guides/mongodb.md) |
| SQL Server (experimental) | Snapshot reads with native x64 Linux validation; [setup and limits](docs/guides/sqlserver.md) |
| HTTP JSON | Fixed HTTPS endpoint, complete JSON record array, optional bearer token |

Optional [operator-approved ID selection](docs/guides/scoped-verification.md) limits the contract
to selected records after a complete bounded read. Verification commands share the same Go core and embedded JSON schemas. SQLite and PostgreSQL can opt into indexed identity selection. SQLite uses a pure-Go
driver; normal builds and installed binaries require no interpreter or C toolchain.

## Install and try

The command is `aivact`. To build this alpha locally, install from your checkout
using Go 1.27.3 (minimum Go 1.26). On macOS or Linux:

```sh
make install
export PATH="$HOME/.local/bin:$PATH"
aivact --help
aivact --config examples/config.json validate-config
aivact --config examples/config.json prepare price-update
```

Installation places `aivact`, `aivact-mcp`, `aivact-api` and `aivact-control` in your user bin directory.
See [installation](docs/guides/installation.md) for Windows, custom directories and
building without installation. Published package-manager commands will be added when
releases are available.

Copy the returned `task_id`. Change only P001's price in `examples/products.csv` to
`49.90`, using your editor or acting application, then run:

```sh
aivact --config examples/config.json verify TASK_ID
```

An unchanged file fails because the approved update has not happened. Preparation
creates private `.aivact/` state. Source files are never written by the verifier.
Only synthetic data belongs in the example. CLI exit codes: **0** prepared/passed/valid,
**1** failed, **2** unknown or invalid invocation. Full local evidence requires
`--include-values` or the explicit configuration option; HTTP always emits summaries.

## Integrate and operate

- [Documentation index and repository layout](docs/README.md)
- [Step-by-step use cases](docs/guides/use-cases.md)
- [Installation and upgrades](docs/guides/installation.md)
- [CLI, MCP, HTTP and Go integration](docs/guides/integrations.md)
- [Architecture and trust boundary](docs/design/architecture.md)
- [Configuration and operational limits](docs/guides/operations.md)
- [Docker and Kubernetes](docs/guides/deployment.md) and [Helm deployment](deploy/helm/aivact/README.md)
- [Remote MCP identity and task permissions](docs/guides/remote-identity.md)
- [Single-tenant enterprise profile](docs/guides/enterprise-profile.md) and [pilot validation](docs/quality/enterprise-validation.md)
- [Test matrix](docs/quality/test-matrix.md), [recorded validation](docs/quality/validation.md) and [CI qualification](docs/quality/ci-validation.md)
- [Container, Kubernetes and agent pilot results](docs/quality/lab-validation.md)
- [Publishing and private-data boundaries](docs/maintainers/publishing.md)
- [Go runtime and contract format](docs/decisions/0002-go-runtime.md)

## Contributor checks

These commands test the source code. Normal use requires only the installed Aivact commands.

```sh
go test -race ./...
go run ./tools/test-postgres   # requires local initdb and pg_ctl; creates a temporary cluster
go vet ./...
go mod verify
go run ./tools/check-publication
```

The ordinary suite skips the real PostgreSQL test when no isolated test DSN is configured.
The PostgreSQL runner and CI database jobs exercise it explicitly. See the validation
record for tested versions and results.

The public Go verifier lives in `pkg/aivact/`, executable entry points in `cmd/`, and
implementation packages in `internal/`. Package tests stay beside their code; process
tests live in `tests/integration/`. `make build` writes to ignored `bin/`; `make coverage`
uses temporary PostgreSQL and writes to ignored `reports/coverage/`.

## Distribution and licensing

`go run ./tools/release` builds an archive for the current OS/architecture with all
four commands, license texts, a dependency inventory and SHA-256 checksums. `make release`
builds six platform targets. No package registry or public repository URL is claimed yet;
see [publication prerequisites](docs/maintainers/publishing.md) before using `go install ...@version`.

Source code is [Apache-2.0](LICENSE). Third-party dependencies retain their licenses.
The [documentation logo](docs/brand/README.md) is separately licensed; binary archives exclude artwork. The project
sends no telemetry. [Security policy](SECURITY.md) documents the alpha's limits.

Operational guidance: [observability](docs/guides/observability.md) and
[connector acceptance](docs/guides/connector-conformance.md).

For provider deployment prerequisites, see [managed Kubernetes readiness](docs/guides/managed-kubernetes.md).

See the [integration guide](docs/guides/integration-index.md) for tool setup, examples and validation scope.

Approved inserts, deletes and identity changes are described in [record operations](docs/guides/record-operations.md). They use a separate versioned contract; existing update contracts retain their semantics.

For an optional execution boundary, see the experimental [controlled write
integration](docs/guides/controlled-writes.md). The [interoperability roadmap](docs/design/interoperability.md)
maps additional databases, protocols and sector adoption requirements.

See [the application architecture in action](docs/guides/application-integration.md) for animated read, create, update, delete and existing-API flows, with integration steps and storage responsibilities.
