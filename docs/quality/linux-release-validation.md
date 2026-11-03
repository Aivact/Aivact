# Linux release validation

This record covers the bounded single-tenant Linux SQLite/PostgreSQL candidate described
in the [Linux release profile](../guides/linux-production-profile.md). It is not a
production certification, independent security audit or validation of every deployment.

## Build and security changes

The Docker source allowlist now includes the controlled execution command, its package
and remote authentication dependencies. Fresh builds use Go 1.27.3 with a digest-pinned
builder. CI configuration uses Go 1.26.10 and 1.27.3; updating that configuration does not
mean hosted jobs have run.

A fresh scan identified [GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809) in the previous
Go 1.27.2 build. The patched Go 1.27.3 source scan reports no reachable known vulnerabilities,
with one advisory in an uncalled required module. Rebuild deployed executables and images;
changing `go.mod` alone does not patch them. Previous scan results are historical evidence.

## Evidence completed

| Check | Scope and result |
| --- | --- |
| Linux race suite | Go 1.27.3 on Linux ARM64 with PostgreSQL 17.11: 300 passing tests/subtests, no failures; includes SQLite and process integration |
| PostgreSQL compatibility | PostgreSQL 14.24: 57 passing focused tests/subtests, no skips or failures |
| Storage exhaustion | SQLite page-budget exhaustion during execution rolls back business value, revision and approval consumption; recovery permits the original operation once and rejects replay |
| Runtime container | Fresh patched image passed all 26 local Docker acceptance scenarios, including non-root/read-only state, authentication and process persistence |
| Packaged executables | All four Linux ARM64 commands started; packaged preparation and failed/passed/unknown verification behaved correctly |
| Reinstallation | Same-version binary removal/reinstallation preserved original configuration and contracts; verification still rejected an unexpected value |
| Distribution integrity | Linux ARM64 and AMD64 archives built with license inventories and verified checksums; AMD64 execution is not implied |
| Host regression | Separate macOS ARM64 PostgreSQL-backed race suites passed with Go 1.26.10 and 1.27.3 |
| Static and fuzz checks | Static analysis, module verification and four bounded fuzz campaigns passed with the patched toolchain |

The patched five-minute workload completed 1,897 SQLite cycles and 2,153 PostgreSQL
cycles. Each cycle included insertion, identity change, deletion, cancellation rejection
and replay rejection. Both backend stages and the runner passed, and their owned fixtures
were removed. This workload ran before a final import-order formatting cleanup; the final
formatted source passed a separate regression run and brief lifecycle smoke. Neither
run is represented as multi-day endurance or HTTP throughput evidence.

Five optional live tests for other connectors were skipped in the full suite. The timed
soak was also skipped in that suite and executed separately. These skips do not qualify
MongoDB, MySQL or SQL Server. Owned containers and anonymous database volumes were removed.

The source and test files in the Linux qualification image were hash-compared with the
reviewed working tree. This establishes matching inputs, not authenticated release provenance.
The native CPU architecture is ARM64 inside the local Docker Linux VM; no native AMD64
or full host power-loss claim is made. The fixture uses isolated loopback trust authentication;
remote PostgreSQL must use verified TLS and deployment-specific credentials.

## Evidence that remains separate

A bounded lifecycle workload is a regression or short endurance check, not multi-day
reliability or a capacity promise. Use deployment-specific concurrency, latency, memory,
recovery-time and recovery-point targets before making operational guarantees. Earlier
one-hour workloads and Google Cloud pilot results retain their original source/toolchain
scope and do not automatically qualify this patched build.

Before production use, complete independent security review and final release controls.
Actual published-version upgrade/rollback pairs and public installation URLs cannot be
validated before those releases exist. Subsequent native Linux AMD64, AWS and Azure deployment results are recorded in
[enterprise validation](enterprise-validation.md), with their tested revisions and boundaries.
Those reports include managed RDS and Azure database checks, with subsequent Azure
PITR and provider-forced HA evidence scoped to its tested configuration. Windows, native SQL Server, multi-tenant operation and
high-availability deployments remain outside this local profile.
