# Test matrix

Tests use synthetic fixtures in this repository and temporary directories. Default `go test -race ./...` runs unit, regression,
security and real process tests; PostgreSQL integration requires a temporary test database.

| Area | Coverage |
| --- | --- |
| Exact updates | Correct/unchanged/wrong values, unrelated edits, missing/extra/duplicate rows, reordering, identity validation |
| Contracts | Frozen recipes, hash tampering, unsupported version/canonicalization, root/source changes, malformed schema/JSON |
| Privacy | Summary/full evidence, HTTP forced summaries, sanitized connector errors, metadata-only logs |
| Configuration | Strict schema, unknown fields/references, invalid update sets, validation without state creation |
| Storage | Concurrent preparation, no-overwrite publication, owner permissions, root escapes, symlinks, nonblocking FIFO rejection |
| CSV | Malformed widths/quotes/headers, quoted CRLF/NUL preservation, invalid UTF-8, empty input, row/byte bounds |
| SQLite | End-to-end updates, read-only missing-file behavior, safe identifiers, missing columns, stored date/number type fidelity, blobs/oversized rows |
| PostgreSQL | Real NUMERIC updates, JSON integer precision and array shape, preservation checks, SELECT-only role, forbidden UPDATE, connection-error redaction |
| HTTP connector | TLS trust/custom CA, fixed URL, bearer credential, no proxy/redirects, partial/pagination/media failures, bounded read/deadline |
| HTTP service | Auth, token source/format, privacy, liveness/readiness, metrics/OpenAPI, capacity rejection, invalid IDs/bodies, process smoke |
| MCP | Real stdio subprocess initialization, tool list/annotations, structured verdict, invalid task rejection; optional remote token and task-policy checks, TLS gateway and local Kubernetes acceptance |
| CLI | Exit codes/help/version/validation/preparation/verification, executable outside checkout |
| Publication | Allowlist, staged secrets, forced tracked private files, hostile archive members |
| Properties/fuzz | Strict JSON round trip, duplicate/Unicode/numeric rejection, record order and unrelated-value invariants |

```sh
go test -race -count=1 ./...
go run ./tools/test-postgres -race -count=1 ./...
go test ./internal/jsonutil -run '^$' -fuzz FuzzStrictJSON -fuzztime 20s -parallel 2
go test ./pkg/aivact -run '^$' -fuzz FuzzExactUpdate -fuzztime 20s -parallel 2
go test ./pkg/aivact -run '^$' -bench BenchmarkVerify10000 -benchmem
```

The PostgreSQL runner starts/stops its own native cluster; it requires `initdb` and `pg_ctl`
and never connects to a pre-existing server. Alternatively set `AIVACT_TEST_POSTGRES_DSN`
to an isolated temporary database with role/table creation permission. Never point it at
production. The runner binds loopback and uses ephemeral test-only trust authentication.

CI defines macOS/Linux/Windows tests across Go 1.26.11 and 1.27.4, PostgreSQL 14/17 jobs,
vulnerability/fuzz checks, six-platform binary builds and Docker/Kustomize smoke checks.
Configured CI jobs are not evidence they ran; see [validation](validation.md).

Contract format and type semantics are documented in [ADR 0002](../decisions/0002-go-runtime.md).
