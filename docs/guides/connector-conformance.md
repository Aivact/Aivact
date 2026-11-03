# Connector acceptance contract

A new connector must return a bounded, complete observation of its configured scope or report unavailable evidence. It must not silently truncate, coerce away meaningful differences or infer the intended source from an agent response.

Before implementation, define record identity, supported types, numeric precision, pagination, consistency guarantees, authentication, cancellation and read permissions. Document what the source cannot prove. A queue's consumption or acknowledgement changes state and needs a different observation design from a read-only record snapshot.

## Required acceptance cases

| Category | Cases and expected behavior |
| --- | --- |
| State comparison | Unchanged required update fails; approved update passes; collateral update fails; restoration passes |
| Completeness | Missing/extra record fails within scope; duplicate identity, truncation and oversized observations cannot pass |
| Types | Preserve supported exact decimals, integers and nulls; reject unsupported or ambiguous representations |
| Transport | Wrong credentials, untrusted certificate, hostname mismatch, timeout and outage cannot pass |
| Permissions | Verifier can observe; an attempted write using its database identity is denied |
| Privacy | Errors and default reports exclude credentials and business values |
| Lifecycle | Preparation precedes writes; source binding is retained; cleanup removes only owned fixtures |

## Existing executable coverage

```sh
go test -race -count=1 ./internal/connectors ./pkg/aivact
go run ./tools/test-postgres -race -count=1 ./...
```

The first command includes unit and synthetic-source tests. External engine tests skip unless their documented fixture variables are provided. Follow each database guide for an actual service run; skipped tests are not acceptance evidence. Run the same cases for each claimed runtime and record versions, scope and cleanup.

The shared `TestConnectorConformance` suite applies six identical state transitions to CSV, SQLite, verified HTTPS and opt-in temporary PostgreSQL: unchanged, approved, collateral, missing, duplicate and reordered repair. Run it with `go test -race -count=1 ./pkg/aivact -run TestConnectorConformance -v`. External database adapters and the remaining acceptance categories require their separate suites; not every connector covers every cell yet.
