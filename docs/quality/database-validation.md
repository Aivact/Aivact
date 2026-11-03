# Database expansion validation

## Observed local results

| Area | Executed evidence |
| --- | --- |
| MySQL 8.4.11 | Six race-enabled connector tests; actual CLI prepare/fail/pass/collateral failure/repair/pass/unavailable unknown; reader UPDATE denied |
| MariaDB 11.4.13 | Same engine-specific tests and verdict workflow; reader UPDATE denied |
| MongoDB 8.0 replica set | Four race-enabled tests; snapshot multi-batch completeness, exact int64, oversized-source rejection; CLI workflow and authenticated find-only role write denial |
| PostgreSQL | Complete Go race suite with temporary PostgreSQL passed after integration |
| Selection | Unrelated update permitted; selected missing record failed; duplicate identity unknown; changed scope unknown; out-of-scope recipe rejected; malformed/oversized source cannot be hidden |
| Additional regression coverage | 50 native scenarios, 40 harness tests and offline agent flow passed against rebuilt commands |
| Distribution | Six native archive targets built and inspected; licenses and publication checks passed; cross-builds are not native runtime tests |

Each live engine used synthetic temporary fixtures. These local results do not qualify managed-cloud variants, remote TLS rotation, failover or sustained production traffic. Subsequent provider-specific results are recorded in [enterprise validation](enterprise-validation.md). SQL Server remains experimental within its documented limits, but its [native x86-64 Linux fixture](../guides/sqlserver.md) has now passed twelve checks, superseding the earlier emulated-container-only evidence.
Development PostgreSQL validation passed with full certificate and
hostname verification. All seven isolated connection and native/HTTPS verification checks
passed, including approved updates and rejection of unintended changes. Cleanup completed.
A separate managed PostgreSQL pilot also passed seven scoped checks. These results do not
establish production load, failover or universal managed-cloud support.


## Dependencies

New driver versions are pinned in go.mod/go.sum and included in generated license inventories.
The scan after updating golang.org/x/crypto to v0.56.0 reported no affected symbols or
imported packages. One module-level advisory remains for the unused, unmaintained openpgp
package (GO-2026-5932); Aivact does not import that package. This is not a claim that all
possible vulnerabilities are absent. Re-scan each release and review dependency changes.

## Reproduction

Run `go run ./tools/test-postgres -race -count=1 ./...`, then follow the real-engine fixture
commands in the MySQL/MariaDB and MongoDB guides. Their integration tests explicitly skip
without opt-in fixture settings; an ordinary unit-suite pass is not live database evidence.
Run `go vet ./...`, `go mod verify`, the pinned govulncheck command, release generation and
publication inspection before distribution. Keep real connection values and private test
reports outside source control. Local test containers were cleaned up after the live checks.

## Follow-up integration evidence

The current image passed 19 Kubernetes checks on the local v1.37.1 configuration, including
policy enforcement, restart and cleanup. Concurrent OpenAI/DeepSeek workflows and a separate
OpenAI actor/reviewer passed using six bounded live requests. Six deterministic multi-actor
schedules cover conflict detection and failure handling; these do not guarantee distributed
transaction isolation or model behavior outside the tested tasks.
