# Adoption roadmap and release gates

The first adoption target is an engineer who needs evidence that an agent made an approved
record update without unrelated changes. Build dependable coverage of this workflow before
expanding to arbitrary claims, every database or every deployment platform.

## Delivery order

| Phase | Work | Acceptance evidence |
| --- | --- | --- |
| 1: Understand and integrate | Runnable CLI and HTTP examples, source bridge, API explorer, complete help and troubleshooting | Fresh engineer can reproduce passed, failed and unknown; example commands exercised |
| 2: Shared connector contract | Explicit operator-approved record selection, identity/type rules, observation limits and consistency semantics | Conformance suite rejects incomplete reads, duplicate identities, authorization loss and ambiguous types |
| 3: Broader databases | MySQL/MariaDB, then SQL Server, then MongoDB | Real versioned engines, read-only credentials, decimal/date/document fidelity, concurrent updates, TLS and failure tests |
| 4: Broader operations | Maintain implemented update/insert/delete/identity-change rules and exact-update compatibility | Versioned rules/schemas; unexpected operations fail; no automatic destructive repair |
| 5: Enterprise pilots | Native Linux/Windows, storage permissions, long-running reliability, identity and audit design | Reproducible target-environment evidence and independent security review |
| 6: Distribution | Owned Go namespace, release archives, OCI; then npm launcher, Homebrew and Scoop | Signed provenance/checksums, dependency inventory, native install/upgrade/uninstall and proxy/offline tests |
| 7: Release maintenance | Versioned documentation, support process and release policy | Supported-version policy, security contact, release ownership and verified public install instructions |

Phase 2 now includes explicit ID selection after bounded complete reads. Native MySQL,
MariaDB and MongoDB connectors have local runtime evidence alongside PostgreSQL and SQLite.
SQL Server has native x86-64 Linux runtime evidence and remains experimental within its documented authentication and type limits. Further work in phases
2 to 5 remains gated, including query pushdown for other connectors, managed cloud behavior and independent review. The HTTP bridge is an integration option for other
systems; it does not establish native support or certify their consistency behavior.

## Connector acceptance contract

Every connector must define the selected records and columns, stable unique string identity,
representations for null/missing/numeric/time/binary values, consistency guarantees and
bounds. Reads must be complete within those bounds or return unknown. Never truncate a
large source and report passed. Document how concurrent legitimate writers affect a result.
Verifier source access is read-only; preparing contracts is a separate trusted operation.
The optional [controlled-write package](../guides/controlled-writes.md) is a separate
experimental execution boundary. It consumes approvals transactionally and checks current
record values and revisions; its deployment must prevent direct agent access to the database.

The exact-update rule supports [operator-approved ID selection](../guides/scoped-verification.md).
SQLite and PostgreSQL offer explicit `selection_read: query` for parameterised identity lookups. Other
connectors retain complete-read selection. Neither mode automatically infers business scope.
Selection is frozen before preparation; a model cannot narrow verification after acting.

## Distribution choices

The product is a Go library plus native CLI, MCP and HTTP commands. Start with distribution
channels that match those artifacts. A future npm package is a launcher for verified native
binaries, with explicit platform support; a Python or other-language wrapper is optional
and requires a concrete integration need. Do not publish empty wrappers to every registry.
Keep namespace ownership, scoped publish tokens and recovery/MFA arrangements documented
privately. No names or registry accounts are reserved by this document.

## Release contents

The repository contains source, tests, synthetic examples, deployment manifests and
documentation. Exclude credentials, real data, runtime state and generated reports from
commits and packages. Review staged content before pushing. Repository visibility and
registry publication are separate release decisions.

## Controlled execution release gate

The SQLite/PostgreSQL adapters, operator CLI and runnable example cover approved single-record updates, inserts, deletions and identity changes, expiry,
revocation, stale-state rejection and replay prevention. Local adversarial tests cover
concurrent execution, constraint rollback and independent verification. The separate execution endpoint enforces OAuth introspection and subject-to-approval
binding. Operator commands export transaction-bound lifecycle events and invalidate
pending authority after isolated restoration. Other database write
backends, recovery across restored ledgers and managed-cloud qualification remain separate
release gates. Do not describe the read-only verifier as preventing arbitrary agent actions.

## Controlled execution

The experimental single-tenant `aivact-control` service now checks execution authority
and applies approved SQLite/PostgreSQL text-record operations. Approval consumption and
audit recording share the mutation transaction. Actors require separated permissions
and must not bypass the service. A commit receipt does not replace independent outcome
verification. See [controlled writes](../guides/controlled-writes.md) for supported operations
and limits. Continuous monitoring of all agent actions and arbitrary connector write
enforcement remain outside this profile.
