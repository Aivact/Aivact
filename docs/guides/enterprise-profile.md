# Single-tenant deployment profile

This profile defines a bounded pilot deployment of the current alpha. It is not a security certification, high-availability guarantee or managed-cloud qualification. Use one verifier instance per trust domain and one trusted operator for preparation and configuration.

## Components and boundaries

```text
Trusted operator -> prepared contracts -> protected persistent storage
Acting application -> approved business source <- read-only verifier
Client -> TLS gateway -> authenticated verification interface -> scoped report
Verifier metrics -> authenticated collector -> alert evaluation -> notification
```

Preparation can write contract storage. The acting application cannot. The verifier reads contracts and the business source without write credentials. A successful report confirms only the configured comparison at observation time. Monitoring never substitutes for the report.

## Select the interface

- CLI or local stdio MCP: trusted local execution with operating-system isolation.
- REST API: single service token grants access to that instance's prepared tasks. Restrict who receives it.
- Optional machine-client MCP over HTTP: TLS gateway plus HTTPS token introspection and explicit subject/task authorization. This path has real local Keycloak/Caddy and in-cluster acceptance tests and remains an opt-in pilot; qualify the actual deployment separately. See [remote identity](remote-identity.md).

Do not share an instance across mutually untrusted tenants. No browser login, per-user REST authorization, automatic cloud identity federation or signed historical evidence is provided.

## Install and prepare

1. Build and validate the selected revision using [installation](installation.md). Record the binary or image digest and configuration revision.
2. Configure a read-only source identity, exact record scope, approved updates and connection trust using the relevant connector guide. Use synthetic records first.
3. Provision protected state storage and a separate source volume if needed. Match the absolute source root during preparation and verification.
4. Prepare the task with `aivact --config /path/to/config.json prepare RECIPE`. Save its returned task ID in an operator-controlled inventory.
5. Deploy with [Docker/Kubernetes](deployment.md) or the [Helm package](../../deploy/helm/aivact/README.md). Helm expects existing prepared claims and a token Secret; it does not create or delete them.
6. Connect monitoring through [observability](observability.md). Test both firing and resolved notifications before relying on alerting.

## Acceptance before real data

| Test | Required result |
| --- | --- |
| Required update absent | Failed |
| Approved update complete | Passed |
| Collateral change | Failed |
| Missing or invalid evidence | Unknown or explicit interface rejection |
| Invalid credentials or unapproved task | Access denied before observation |
| Source write attempted with verifier identity | Database rejects the write |
| Source outage | Acceptance blocked |
| Service restart / state restore | Original task remains usable; drift still fails |
| Backup corruption | Acceptance blocked |
| Collector credentials invalid / restored | Target down / recovered; verify alert delivery independently |

Record actual versions, expected outcomes, cleanup and skipped cases. A test report for a different revision or deployment is supporting evidence, not a replacement for this run.

## Recovery and upgrades

Stop preparation before backing up contracts and matching configuration. Protect backups as business data. Restore to the same paths with original ownership and permissions; verify a known task before reopening access. An intact backup does not prove it contains the latest task; maintain an independent inventory.

Helm configuration upgrade and rollback were exercised locally. Legacy update-only contract interchange was tested in both directions between historical and current source. Schema-3 record-operation contracts require a compatible reader; they cannot be rolled back to an older schema-2-only executable. Both builds still identify as the same alpha version, so this is snapshot compatibility, not a promise about future releases. Every release that changes schemas or canonicalization needs its own compatibility decision and migration procedure.

A local PostgreSQL physical standby was brought to a recorded WAL position before primary shutdown and promotion. A two-node local Kubernetes drill restored synthetic state after a controlled drain. Neither demonstrates automatic failover, lossless asynchronous replication during an unexpected crash, cloud storage failover or split-brain prevention. Keep the base deployment at one replica unless a separate storage/concurrency design is qualified.

## Support scope and release gates

Local evidence covers bounded connector behavior, authentication regressions, monitoring delivery, Helm lifecycle, planned recovery and source snapshot compatibility. Load tests are bounded local runs; they do not establish multi-day stability or production capacity. A historical verifier-only two-hour local HTTP run completed 142,432 requests: 35,619 accepted, 106,813 expected busy responses and zero unexpected responses. It used 10,000 synthetic rows, four caller workers and a server concurrency limit of two. Accepted-request p95 latency was 0.254 seconds; busy responses are excluded from latency percentiles. Remote identity and external sources were not part of this run.

Before offering a specific deployment, qualify its actual identity provider, gateway, source permissions, storage and network behavior. Managed-cloud pilots and independent security review remain separate gates. Do not publish a broader support claim or enable cloud resources based solely on this profile.

## Failure handling and source freshness

Local failure tests cover abrupt PostgreSQL termination and WAL recovery, a paused replica, a connection that never completes negotiation, full contract storage, interrupted restore and unsupported contract versions. Missing or invalid evidence blocks acceptance. After recovery, verify the original task again; do not silently prepare a new baseline to make a failed task pass.

A replica that is reachable but stale can still equal an earlier expected state. A passed comparison does not prove that the replica is current. Route verification to an authoritative source or establish its freshness independently. Automatic leader election, split-brain prevention and multi-writer consistency remain outside this single-instance profile.

Compatibility checks exercise both directions between recorded source snapshots, reject an unsupported future contract version and restore the original contract for rollback. They do not promise compatibility with untested future releases.

The Helm remote-MCP variant passed a real in-cluster token check and blocked acceptance when the identity route was denied for new connections. NetworkPolicy changes are not assumed to revoke established connections; reconnect or restart under a controlled procedure when testing that boundary.

See the [pilot validation record](../quality/enterprise-validation.md) for executed checks and support exclusions.

For a complete permissions, commit/rollback and paired restoration example, see [production controls](production-controls.md).

## Google Cloud validation

The [Google Cloud deployment](google-cloud-pilot.md) passed 26 synthetic checks on the recorded GKE configuration. This adds portability evidence for that single-replica profile. It does not replace qualification of managed databases, identity federation, regional recovery or independent security review.

## Optional controlled execution

The [controlled-write profile](controlled-writes.md) supports SQLite and PostgreSQL,
operator lifecycle commands and an OAuth-protected execution service. It has separate
local transaction, permission, authentication, audit and recovery checks. The preceding
GKE verifier results do not qualify this new component. Use its dedicated deployment
template and validate the actual identity provider, source and storage before adoption.


### Controlled-operation acceptance

The execution profile covers single-record updates, insertions, deletions and identity
changes in qualified SQLite/PostgreSQL schemas. Each approval binds schema, baseline or
destination absence, revision, identity generation and expiry. The authenticated actor
submits only its assigned approval ID. Independent verification remains a separate gate.

Local execution checks include real Keycloak/Caddy token handling, credential rotation,
identity outage, isolated Kubernetes process tests, and a planned PostgreSQL switchover
that preserves consumed approvals. This is not an automatic failover guarantee. A promoted
standby must contain the acknowledged business mutation, grant consumption and generation
counters before it serves execution. Fence the old writer; do not promote a stale replica.

Before upgrading from grant format 1, stop execution, invalidate pending authority, install
the new binary and prepare fresh approvals. Format 2 grants cannot execute on the previous
binary; rollback requires the same controlled invalidation and reapproval procedure.
See [controlled execution validation](../quality/controlled-execution.md).
