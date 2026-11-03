# Linux release profile

This profile defines the first release qualification target: a single-tenant Linux
service with SQLite or PostgreSQL. It is a bounded deployment target, not a declaration
that the current alpha is production-ready. Record the tested source revision, image
digest, architecture, database version and configuration together.

## Supported scope and ownership

- Run one verification service instance with protected contracts and read-only source
  credentials. The HTTP API token authorises every configured task in that instance.
  Isolate tenants into separate instances, credentials, sources and state.
- Use the separate experimental controlled execution service only for its documented
  SQLite/PostgreSQL text-record schema. Give the agent execution access, not database
  credentials, approval administration or writable contract storage.
- Keep SQLite on a local filesystem with working locking and durable writes. Network
  filesystems and shared multi-node SQLite writers require separate qualification.
- Use verified TLS for PostgreSQL outside loopback-only synthetic fixtures. Restrict
  verifier credentials to SELECT. Execution credentials require the documented writes
  and ledger access; they must not be available to the agent.
- Put HTTP services behind a trusted TLS gateway and enforce network restrictions.
  Configure CPU, memory, process and request limits. Existing observation limits are
  10,000 records and 5,000,000 serialized bytes; these are safety bounds, not capacity
  guarantees. See [operations](operations.md) for the complete limits.
- Start with one application workflow and a measured workload. Linux ARM64 container
  evidence does not qualify an AMD64 archive or every Linux distribution.

The application owns acceptance. Only a fresh `passed / 0` verdict permits the
configured downstream step. `failed / 1`, `unknown / 2`, access denial, timeout and
transport errors block acceptance. An execution receipt is not a verification verdict.

## Installation and candidate acceptance

1. Select a reviewed immutable source revision and build with the declared Go toolchain.
   Run the PostgreSQL-backed race suite, static analysis and dependency checks.
2. Build the runtime image from `deploy/docker/Dockerfile`. Use its digest for testing
   and deployment. Exercise the packaged commands and the non-root, read-only runtime.
3. Provision protected source/configuration and state paths. Preparation needs write
   access to contract state; the running verifier receives it read-only. Keep secrets
   in protected files or the deployment secret service, outside the image.
4. Prepare a synthetic original contract, commit its approved change and verify it.
   Also prove that an extra observed change fails and an unavailable source is unknown.
5. Exercise token rotation, denied access, process restart, persisted state and a restore
   into an isolated environment. For execution, include stale, expired, revoked and
   replayed approvals, competing requests and storage failure.
6. Record actual resource use, request latency and errors at the intended concurrency.
   Set acceptance thresholds before the workload. A short regression run does not
   establish a service-level objective or multi-day reliability.

Keep installation and artifact integrity instructions tied to real published destinations.
Until publication, builds from the reviewed checkout are the available distribution path.
Checksums detect changed bytes; authenticated signatures/provenance establish who published
those bytes. A locally produced checksum is not an authenticated release signature.

## Operating procedures

| Event | Required response |
| --- | --- |
| Failed comparison | Stop downstream acceptance; inspect the approved expectation and observed scope. Do not replace the baseline to conceal the mismatch. |
| Unknown, timeout or source outage | Stop acceptance. Restore source access and perform a new observation. A retry is not proof that a previous write did not commit. |
| Execution connection loss | Reconcile approval status, business record and execution events before retrying. Use the same approval where appropriate; do not issue a new approval blindly. |
| Full disk or storage error | Stop new preparation/execution, preserve evidence and restore capacity. Reconcile state before retrying. Never interpret an error as success. |
| Credential exposure | Isolate the service, rotate the affected credentials, invalidate pending execution authority where appropriate, and review source access and events. |
| Restore from backup | Keep execution isolated, restore business data and its approval ledger consistently, invalidate restored pending authority, reconcile records and prepare fresh approvals before reopening. |
| Unexpected state or suspected tampering | Block acceptance, preserve a protected copy of evidence and investigate outside the actor's permissions. Local logs are not tamper-proof. |

Back up contracts, matching configuration, task inventory and database state using consistent
backup procedures. Encrypt and restrict access through the deployment's facilities. Define
retention and deletion for contracts, reports, backups and logs; these can contain business
data. Test restores rather than relying on a successful backup command.

Monitor readiness, source failures, rejection rates, disk/memory usage and restart frequency.
Test alert delivery to the real operator destination. Readiness does not prove source health.
A failed business comparison can be a correct verification outcome, not a service outage.
See [observability](observability.md) and [production controls](production-controls.md).

## Upgrade and rollback

Quiesce new work and record pending tasks and approval states. Back up consistent state and
retain the previous binary/image digest and configuration. Test the candidate against a copy
of original contracts and database state before switching. Reject unknown formats; do not
rewrite evidence to force compatibility. Re-run the synthetic acceptance cases after switching.

For rollback, first stop execution and reconcile writes made by the newer version. Restoring
an older database snapshot can revive old approvals, so isolate and invalidate pending
authority before reopening. Binary rollback alone does not undo business changes. Actual
released-version upgrade/rollback pairs must be qualified when those releases exist; source
snapshot compatibility is narrower evidence.

## Gates beyond local qualification

Before production claims, select the final release revision, complete the independent security
review, establish vulnerability reporting and repository protections, authenticate release
artifacts and validate real installation URLs. Define workload and recovery targets and test
them in the chosen deployment. AWS qualification covers its own identity, networking, storage,
secret delivery, recovery and cleanup. Managed RDS is a separate target from container
PostgreSQL. Azure, Windows, SQL Server and multi-tenant/HA deployments are outside this first
profile unless separately qualified.

Use [operational acceptance](operational-acceptance.md) to define the application
workload and response targets, and [release publication](../maintainers/release-publication.md)
to verify publisher trust and installation before release.
