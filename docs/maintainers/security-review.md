# Independent security review scope

Use this scope to review the single-tenant Linux SQLite/PostgreSQL release candidate.
Automated test results are inputs to the review, not independent approval. Record the
exact source revision, dependency/toolchain inventory, artifact digests and deployment
configuration. Reconcile findings against the final release before publication.

## Assets and attacker capabilities

Protected assets include original verification contracts, selected business records,
execution approvals, credentials and application acceptance decisions. Treat the agent
and caller-controlled input as untrusted. Test a caller with no credentials, a valid caller
outside its allowed task/approval scope, and an actor able to modify business data through
its authorised application path. The verifier and execution service have different rights.

Trusted operator, database administrator, host administrator and identity provider compromise
are separate threats. The current design does not claim to withstand an administrator who
can rewrite the database, approval ledger and evidence together.

| Boundary | Review questions | Automated evidence to examine |
| --- | --- | --- |
| Original expectation | Can the actor replace contracts, change source configuration or prepare a new baseline to hide damage? | Storage/publication tests, Docker read-only mounts and ownership checks |
| Observation | Do duplicate IDs, malformed values, incomplete reads, unsupported types, schema changes or unavailable sources fail closed? | Connector conformance, strict JSON fuzzing, verification/record lifecycle tests |
| Network and credentials | Can source URLs redirect, use unintended proxies, bypass TLS or expose tokens in output? | HTTPS policy, TLS/privacy tests, API authentication and remote identity tests |
| Execution approval | Is identity bound to the exact permitted approval and operation? Can revoked, expired, stale or consumed authority execute? | Controlled-write and command integration tests |
| Atomicity and concurrency | Can business state change without approval consumption or an execution event? Can simultaneous callers both succeed? | Concurrent executor, audit rollback, process recovery and SQLite storage-exhaustion tests |
| Restore and rollback | Can an old backup revive authority? Is execution kept isolated until pending authority is invalidated and records reconciled? | Restored-authority invalidation and documented recovery procedure |
| Resource exhaustion | Are input, observation, concurrency and timeout limits effective? What allocations remain outside application limits? | Bounded-input tests and workload evidence; review driver and database behaviour separately |
| Acceptance integration | Can the agent bypass the consumer, reinterpret unknown as success, or reuse an old passed result after data changes? | Application integration and synthetic acceptance scenarios; review the actual consumer implementation |
| Supply chain | Are published bytes bound to reviewed source, pinned dependencies and authorised publishers? | Module integrity, vulnerability inventory, artifact checksums; release provenance still needs publication validation |

## Review deliverable and exit criteria

Record reproducible findings, affected versions, impact and remediation verification.
Document residual risks and excluded deployment scenarios. Resolve critical and high-risk
findings affecting the supported profile before production acceptance; explicitly record any
remaining risk decision and its owner. A pass from an automated scanner must not be described
as an independent security audit or regulatory certification.

Test the private vulnerability-reporting channel before release and define who receives and
triages reports. Keep exploit details and credentials out of public issues. Review response,
rotation and containment procedures with the operator who will run the service.

## Reviewer handoff

Provide read access to the immutable candidate source and an evidence inventory
that identifies its commit, toolchain, dependency graph, artifact digests and tested
deployments. Include CI results, the vulnerability scan with uncalled-module
findings, authentication/permissions tests, recovery examples and known limits.
Keep credentials, customer records and private execution details out of that package.

Ask the reviewer to distinguish reproducible security findings from deployment
assumptions and untested claims. For each finding, record severity, affected
boundary, reproduction, proposed correction and retest evidence. Track open
findings until fixed or explicitly accepted by the responsible maintainer. Preserve
the original report and the final reviewed revision; do not silently transfer an
approval to a later revision.

The review should include the consuming application's handling of failed,
unknown, stale and unavailable results. Product tests cannot prove that an
application actually blocks downstream actions or prevents direct actor access
to its database. Use the [operational acceptance procedure](../guides/operational-acceptance.md)
and [release trust procedure](release-publication.md) alongside the code review.
