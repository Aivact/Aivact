# Controlled execution validation

This record covers the experimental SQLite/PostgreSQL text-record operation profile, its operator
CLI and its separate OAuth-protected execution endpoint. Existing verifier interfaces
continue to observe sources read-only.

| Area | Local acceptance evidence |
| --- | --- |
| Exact authority | Only approved non-key text fields change; revision increments once |
| Record lifecycle | Approved insertions, deletions and identity changes; destination races, incoming cascades and uniqueness conflicts reject unsafe execution |
| Identity reuse | Gateway deletion/recreation cannot revive old approval; generations advance in the mutation transaction |
| Freshness | Full-record drift, revision drift and schema drift reject execution |
| Authority lifecycle | Expired, revoked, missing and consumed approvals reject execution |
| Concurrency | Competing executors produce one commit; conflicting approvals become stale |
| Atomicity | Constraint and audit-write failures roll back the business mutation |
| Replay | Consumption survives database reopening; repeated execution and identity reuse are rejected |
| Recovery | Restored pending authority is invalidated before serving requests |
| Compatibility | Unsupported grant format is rejected; verification contracts retain versioned semantics |
| Authentication | Wrong issuer/audience, missing scope, inactive/expired token and identity outage block access |
| Task binding | An authenticated subject can execute only explicitly assigned approval IDs |
| Input boundary | Extra fields, duplicate keys, null update values and malformed IDs are rejected |
| Process integration | Operator lifecycle commands and a real service process behind a TLS proxy pass |
| Database isolation | PostgreSQL read-only identity cannot update; actor cannot read/write business or control tables |
| Independent verification | SQLite and PostgreSQL committed changes produce a separate passed verifier result |
| Large-source observation | Targeted PostgreSQL selection returns the approved set from an oversized table and uses the identity index |
| Local Kubernetes | Component suites run under a non-root, read-only-root job with PostgreSQL and deny-all external networking |

The native full race suite includes an isolated PostgreSQL cluster. The Kubernetes fixture
uses PostgreSQL 17 and the local Kubernetes v1.37.1 environment. The execution deployment template also runs locally with a SQLite PVC, the hardened
Caddy gateway and real in-cluster Keycloak. Exact execution, replay rejection, a separate
verifier job and consumed authority after pod restart pass. The gateway has no database
or introspection-credential mount. This qualifies that local combination, not every
identity-provider, network-policy or persistent-volume configuration.

Additional local deployment checks cover real Keycloak/Caddy token issuance, subject
binding, expiry, disabled clients, signing-key and introspection-secret rotation, identity
outage and recovery. A planned PostgreSQL physical switchover preserves consumed authority;
a pending approval executes once after the caught-up standby is promoted. This requires
fencing the old writer and complete replication of the acknowledged transaction.

Grant upgrade checks run the previous and current executables: each rejects the other's
incompatible approval format. Controlled invalidation and fresh approval permit upgrade
or rollback. This does not promise future release compatibility.

The timed execution run exercises insert/rename/delete cycles for 180 seconds per adapter,
including a cancelled attempt and rejected replay for every operation. This is a bounded
local regression, not a multi-day soak. Reproduce with an isolated PostgreSQL cluster:

```sh
AIVACT_CONTROL_SOAK_SECONDS=180 go run ./tools/test-postgres -race -count=1 -timeout=10m -run '^TestControlledSoak$' -v ./pkg/controlledwrite
```

The repeated-execution regression is bounded. It does not establish production throughput,
long-duration availability, multi-database atomicity, automatic failover or sector
certification. PostgreSQL uses coarse transaction locks in this profile. Other database
families retain their documented verifier support and do not acquire write support by
protocol compatibility alone.

## Reproduce

For the CI PostgreSQL service, use `127.0.0.1` with `sslmode=disable`.
The controlled-write test explicitly permits literal loopback plaintext; a hostname
with automatic TLS fallback does not satisfy that policy. Remote deployments still
require verified TLS. Both PostgreSQL matrix versions run independently to preserve
failure evidence.

The CI test selection passes locally against PostgreSQL 14 and PostgreSQL 17 Alpine
containers. The subsequent CI run passed both PostgreSQL 14 and standard PostgreSQL 17 jobs.
The application and gateway images build, their hardened-container smoke commands
pass, and the base Kubernetes manifests render. These checks establish startup and
packaging behavior, not complete enterprise deployment qualification.

```sh
go run ./tools/test-postgres -race -count=1 ./...
go run ./examples/controlled-write
go vet ./...
go mod verify
go run golang.org/x/vuln/cmd/govulncheck@v1.8.0 ./...
go run ./tools/check-publication
```

The vulnerability scan found no reachable affected symbols or affected imported packages;
an advisory in unused module code remains a dependency-review item. Re-scan the actual
release revision. Cross-built archives establish packaging compatibility, not native runtime
qualification on every operating system.

The next deployment qualification is the chosen managed-cloud environment, with its actual
identity provider, TLS, persistent storage, database connection, permissions and cleanup
checks. See [controlled writes](../guides/controlled-writes.md) for the supported profile
and [interoperability](../design/interoperability.md) for additional adapter work.
