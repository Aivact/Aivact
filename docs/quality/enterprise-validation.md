# Single-tenant pilot validation

These results describe executions against recorded source snapshots and named deployment configurations. They do not certify every deployment, identity provider or workload.

| Area | Executed behavior | Boundary |
| --- | --- | --- |
| Remote identity | Keycloak client credentials through a Caddy TLS gateway; real MCP initialization, exact subject/task permission, expiry, key rotation, disabled client, credential rotation and outage recovery | Machine clients and one trust domain; no browser login or multitenancy |
| Kubernetes identity | Token introspection and task verification through the in-pod gateway; network denial after reconnect and recovery | Local Minikube and its CNI; not a managed-provider result |
| Deployment | Helm installation, configuration upgrade, rollback, failed missing-secret upgrade with atomic rollback, remote endpoint and uninstall | Operator owns persistent claims and secrets |
| PostgreSQL recovery | Abrupt primary stop, WAL recovery, paused replica, bounded nonresponding connection, controlled promotion and drift rejection | No automatic leader election, split-brain prevention or universal freshness guarantee |
| Combined production controls | Fifteen checks covering restricted roles, transaction commit/rollback, logical database restore and original contract recovery | Temporary PostgreSQL; application acceptance and backup facilities remain operator responsibilities |
| Contract storage | Full filesystem blocks preparation; no partial published contract; space recovery, interrupted restoration and unsupported schema rejection | Synthetic container tmpfs and local filesystems |
| Database connectors | MySQL, MariaDB and MongoDB integration and restricted-reader reruns; PostgreSQL included in the race suite | Actual provider versions, network policies and grants require separate acceptance |
| Compatibility | Historical/current source snapshots read legacy update contracts in both directions; future schema rejected; original state works after rollback | Future published-release pairs remain untested |
| Changing-data workload | 437 cycles, 20,976 requests and 87 process restarts in approximately fifteen minutes; 2,996 documented busy responses | Settled source phases with concurrent callers; not linearizable reads during writes |
| Steady workload | Two hours, 142,432 requests, 35,619 accepted, 106,813 expected busy and zero unexpected responses | 10,000 synthetic rows; four workers, server concurrency two; no remote identity or external sources |
| Security | Race tests, strict parser and verifier fuzzing, authorization URL fuzzing, dependency reachability and publication checks | Automated evidence, not an independent audit |

The URL-policy fuzz run completed more than 500,000 executions. An earlier scan found no affected imported packages or reachable symbols. That historical result is superseded by the toolchain review below. It reported an advisory for the unused `golang.org/x/crypto/openpgp` package in a required module; that is retained in the review record rather than hidden by a blanket suppression.

The gateway test identified and corrected a loopback/public-Host conflict between the MCP SDK and the trusted TLS proxy. Aivact still requires the exact configured Host and rejects Origin headers. A regression test exercises the real listener context. The container gateway uses a derived image without the upstream low-port file capability so that all capabilities can remain dropped.

## Reproduce product checks

```sh
go run ./tools/test-postgres -race -count=1 ./...
go vet ./...
go mod verify
go run golang.org/x/vuln/cmd/govulncheck@v1.8.0 ./...
go test ./internal/remoteauth -run '^$' -fuzz FuzzHTTPSPolicyURL -fuzztime 60s -parallel 2
go run ./tools/check-publication
```

Use the supported Go toolchain and local PostgreSQL prerequisites in the installation guide. Do not run writable integration fixtures against an existing business database. The [identity guide](../guides/remote-identity.md), [templates](../../examples/remote-mcp/README.md), [Helm guide](../../deploy/helm/aivact/README.md) and [enterprise profile](../guides/enterprise-profile.md) describe setup and deployment-specific acceptance.

## Remaining qualification

The [GKE validation](../guides/google-cloud-pilot.md) covers its recorded single-replica configuration. Other cloud networking, workload identity, secret services and storage configurations require provider-specific validation. Windows separate-user directory isolation, command startup and process persistence passed the [deployment checks](windows-deployment.md). Full Windows reboot recovery remains a separate platform gate; subsequent native Linux SQL Server evidence is recorded below. Independent security review remains outstanding. Multi-day workload behavior, released-version compatibility and customer capacity targets require their own evidence. These are not implied by a local pass.

## Toolchain and container validation

A fresh scan identified reachable Go standard-library advisories in Go 1.27.1. That review used Go 1.27.2 and the Go 1.26.9 CI line. These builds are superseded by the subsequent GO-2026-6809 toolchain review. The builder image is pinned by digest. Rebuild existing binaries and images before deployment; changing the source toolchain declaration does not patch an already installed executable.

The patched PostgreSQL-backed race suite, static analysis and module verification passed. The Go 1.26.9 suite also passed. The fresh Go 1.27.2 reachability scan reported zero affected symbols or imported packages, with one advisory in an uncalled dependency module. This is a point-in-time scan, not an independent audit or a guarantee against undiscovered defects.

PostgreSQL CI now runs connector conformance as well as its original integration test. A new fuzz target exercises insertion, deletion and identity changes, including unchanged and collateral-change rejection. Source snapshot compatibility checks cover legacy contracts in both directions and explicit rejection of schema-3 contracts by the older reader, followed by successful verification after restoring the current reader.

The operations and installation guides now distinguish legacy update-only contracts from explicit record-operation contracts, including their different empty-observation semantics. No managed-cloud execution is implied by these local checks.

The rebuilt Linux ARM64 image passed all 26 Docker and all 26 local Kubernetes acceptance checks; fixture cleanup completed. The record-operation fuzz run completed 2,730 executions without failure. The documentation site rebuilt from 48 allowlisted files and passed 13 tests. Publication and private-material boundary checks passed.

The earlier two-hour soak, external-database matrix, identity-provider and failover reports remain historical evidence; they were not all rerun for this toolchain update. The current review does not relabel those reports as fresh executions. Windows and other native architectures require their CI or platform runs on the updated revision before a release claim.

## Subsequent CI confirmation

The reviewed successful CI run includes Windows, macOS and Linux on both supported Go
versions, PostgreSQL 14/17, security and fuzz checks, distribution and container smoke.
Windows portable tests include the race suite and controlled-write example. Separate-user
Windows ACL isolation, command installation/startup, cleanup and approval persistence across
process exits subsequently passed the [Windows deployment checks](windows-deployment.md).
This earlier stage did not qualify operating-system reboot, power loss or native SQL Server. Subsequent Linux reboot and SQL Server evidence is recorded below; independent security review remains open.

## Local qualification follow-up

The PostgreSQL-backed race suite passed with the extended abrupt-exit recovery test. All six distribution archives built and passed publication inspection. The rebuilt Linux ARM64 image passed all 26 Docker and all 26 local Kubernetes acceptance checks. Ten PostgreSQL failure/recovery checks and fifteen permissions, transaction and restore checks also passed, with their temporary clusters removed. Source-snapshot compatibility against `12ca7c3` passed five checks covering both reading directions, unknown future schemas and recovery after restoring an original contract. These results do not imply native execution of cross-built archives or published-release compatibility.

The current vulnerability scan reported no affected imported packages or reachable symbols; one advisory remains in an uncalled dependency module. See [CI and qualification](ci-validation.md) for workflow coverage, local commands and deployment gates.

The lower supported Go 1.26.9 PostgreSQL-backed race suite also passed. A local PostgreSQL 17 container passed connector, query-selection and controlled-write regressions on Linux ARM64; its fixture was removed. Four bounded fuzz checks passed for strict JSON, authorization URL policy, exact updates and record lifecycles. These local checks do not replace the pending hosted operating-system matrix.

The race-enabled controlled-write soak passed one hour per backend: SQLite completed 27,288 cycles and PostgreSQL completed 26,298. Each cycle exercised insertion, identity change and deletion, with cancellation and replay rejection. Both backend stages passed and the runner exited successfully; source and module hashes matched the recorded inputs, and the temporary PostgreSQL fixture was removed. This validates the defined two-hour sequential workload, not multi-day endurance or cloud failover.

## Linux cloud development environment

The Linux amd64 race suite passed in Google Cloud Shell with Go 1.27.2, including command integration and abrupt process-exit recovery. Isolated PostgreSQL 16 connector and controlled-write race tests also passed, with temporary database cleanup verified. Static analysis and module verification passed. These checks qualify the tested development environment; they do not establish GKE node recovery, managed database failover, workload identity or production capacity.

The subsequent GKE acceptance run passed all 26 checks with no skips on GKE `1.35.8-gke.1225000`, using the Go 1.27.2 image and matching runtime inputs. Coverage includes approved and collateral changes, record operations, authentication, read-only mounts, pod restart persistence, token rotation and Calico network restrictions. See the [GKE deployment guide](../guides/google-cloud-pilot.md) for the image digest and deployment scope.

## Extended GKE qualification

The extended GKE run passed 29 baseline/recovery checks, five workload-identity checks, three application secret-loader checks, five monitoring checks and eight remote MCP checks. The MCP fixture also passed a repeat from fresh volumes. Coverage includes graceful same-zone node rescheduling, restricted Secret Manager access, restart-based API token rotation, denied startup with a disabled secret, authenticated Prometheus collection, firing/resolved internal webhook delivery and exact subject/task authorization through trusted TLS.

Separate race-enabled one-hour controlled-write stages passed 16,694 SQLite cycles and 20,692 PostgreSQL 17.11 cycles. Each cycle included insertion, identity change, deletion, cancellation and replay rejection. The initial PostgreSQL plaintext fixture was rejected by the transport policy; the corrected hostname-verified TLS stage passed. These are separate backend executions, not a continuous combined-job pass or an HTTP throughput result.

Owned test resources were removed and existing-project baselines remained unchanged. See the [GKE guide](../guides/google-cloud-pilot.md) for integration examples, tested versions and boundaries. Cloud SQL has separate managed recovery evidence below. Abrupt node failure, zone loss, multi-day endurance, external notification delivery and production identity-provider availability are not established by these checks.

## Patched Linux release review

The [Linux release validation](linux-release-validation.md) records the Go 1.27.3 and
Go 1.26.10 refresh, Docker packaging fix and storage-exhaustion regression. Earlier
Go 1.27.2 evidence remains historical and is superseded for release security checks.

## AWS integration qualification

The tested EKS Linux AMD64 configuration passed 27 application/recovery checks,
four workload-identity checks, three secret-loader checks, five monitoring checks
and eight remote MCP checks. Coverage includes record operations, collateral-change
rejection, protected state, token rotation, network isolation, graceful same-zone
rescheduling, scoped Secrets Manager access and fail-closed token introspection.

The subsequent race-enabled one-hour soaks passed with 21,100 SQLite cycles and
26,374 PostgreSQL cycles. Each exercised insertion, identity change, deletion,
cancellation and replay rejection; both workload containers exited successfully.
Product source hashes remained unchanged. The earlier interrupted executions
remain incomplete historical evidence.

RDS PostgreSQL 17.11 passed controlled-write and independent-verification
regressions over verified TLS, plus SQL reader-role denial, logical table
dump/restore and a new connection after terminating a test session. Managed
snapshot/PITR and Multi-AZ failover were not exercised in that initial run; the
subsequent managed recovery evidence is recorded below. Automatic application
reconnection remains unqualified. Test-owned resources were removed, and the cleanup inventory
confirmed that pre-existing resources were preserved.
See the [AWS deployment guide](../guides/aws-deployment.md) for the tested revision,
image digest, integration examples and deployment boundaries.

## Azure Linux qualification

The selected Ubuntu 24.04 AMD64 virtual machine passed the Go 1.27.3 race suite
with PostgreSQL 17.11: 300 tests/subtests passed with no failures. Focused
PostgreSQL 14.24 compatibility checks passed 57 tests/subtests with no skips.
Separate five-minute controlled-write workloads passed 1,255 SQLite cycles and
2,237 PostgreSQL cycles, exercising insertion, identity change, deletion,
cancellation and replay rejection. All three test stages exited successfully,
and all owned database and workload containers were removed.

Five live MongoDB, MySQL and SQL Server tests were skipped; the opt-in soak skipped
by the full suite was executed separately. The result establishes the selected
Linux container workload on Azure infrastructure. Separate managed qualification
passed 27 AKS application and network checks, five workload-identity and secret
lifecycle checks, five internal monitoring checks and eight remote MCP checks.
Managed PostgreSQL 17.11 passed the 21-test/subtest controlled-write suite over
hostname-verified TLS, reader write denial, logical table restore and a fresh
connection after forced disconnection. Azure SQL Basic passed snapshot reads with
exact decimal fidelity in three fresh pods after a bounded endpoint-readiness
check, plus reader write and unrelated-table denials. Two immediate startup
observations timed out; the readiness requirement is part of this qualification.
These results do not establish managed
failover, multi-zone recovery, long-duration endurance or production capacity. See the
[Azure deployment guide](../guides/azure-deployment.md) for the tested revision,
image identity, integration example and cleanup requirements.

## Hosted release revision checks

Revision `710399d` passed the full hosted workflow (evidence retained by the maintainer): portable Linux, macOS and Windows tests with Go 1.26.10 and 1.27.3, PostgreSQL 14 and 17, security/fuzz checks, container smoke and distribution packaging.
The separate Windows deployment workflow (evidence retained by the maintainer) also passed, including separate-user ACL isolation, installed command startup and the extended process-recovery test. These results supersede the pending hosted checks for this revision. They do not establish full operating-system reboot recovery, native SQL Server hosting, managed PITR, HA or independent security review.

## Native Linux recovery and SQL Server

The subsequent Azure VM fixture at revision `710399d` passed a planned operating-system
restart with a changed boot ID, automatic non-root systemd startup, a fresh verification
verdict, separate-actor access denials and rejection of a previously executed SQLite
approval without a second record change. The native x86-64 SQL Server fixture passed
twelve checks, including the live connector test, exact decimal values, approved record
operations, collateral-change rejection and verified TLS failure behavior. See the
[Azure service scope](../guides/azure-deployment.md) and [SQL Server limits](../guides/sqlserver.md).
Power loss, Windows OS reboot and production capacity are not implied.

## Azure managed recovery

The selected zone-redundant PostgreSQL 17 configuration passed one provider-forced
failover, a fresh connection check and rejection of consumed authority without a
second record change. An actual point-in-time restore recovered the selected
pre-write row while preserving an earlier committed record. Trusted invalidation
revoked the restored pending approval; subsequent execution was rejected and data
remained unchanged. The earlier consumed approval was also rejected.

The [Azure recovery procedure](../guides/azure-deployment.md) records the first-backup
readiness requirement and the tested boundary. These results do not establish
application connection-pool recovery, zone-outage tolerance, cross-provider recovery,
production availability targets or independent security review.

## Dependency qualification

The dependency update at revision `46be66f` passed the hosted Linux, macOS and
Windows matrix on both supported Go toolchains, PostgreSQL 14 and 17, security
and fuzz checks, container smoke tests and distribution packaging. The separate
Windows deployment workflow also passed. The updates include pinned checkout,
Go setup and artifact-upload actions, plus `golang.org/x/sys`.

These checks qualify the updated build and test paths. They do not expand the
product's deployment or recovery claims. See the main workflow result (evidence retained by the maintainer)
and Windows deployment result (evidence retained by the maintainer).

## Google managed recovery

A regional Cloud SQL PostgreSQL 17.11 fixture passed live managed integration,
provider-forced HA failover and point-in-time recovery. Restored records preserved
an earlier committed change and excluded a later change. Trusted invalidation
revoked the restored pending approval, and both old approvals were rejected without
changing business data. The client used authenticated Cloud SQL Auth Proxy TLS.
See the [Google deployment guide](../guides/google-cloud-pilot.md) for the tested
client path, permissions fixture, network-distance constraint and operation-wait
requirements. Automatic pool recovery and production availability are not implied.

## AWS managed recovery

RDS PostgreSQL 17.11 Multi-AZ failover and a separate Single-AZ point-in-time
restore passed the catalog recovery scenario. The restored target retained the
earlier approved write, rolled back the later record and rejected both old
approvals after restored pending authority was invalidated.

The macOS resolver retained the pre-failover address. Post-failover and restore
checks therefore used a Linux ARM64 client with an explicit resolver and verified
TLS. This is evidence of a fresh connection after resolver correction, not
transparent application recovery. See the [AWS guide](../guides/aws-deployment.md)
for the topology and client boundary.
