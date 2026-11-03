# Interoperability and adoption contract

Aivact's proposed interoperability model separates **approval**, **controlled execution**,
**independent observation** and **acceptance**. An organisation can adopt observation first,
then add execution controls where it owns the write path. This is a design proposal and
qualification framework; Aivact is not an established industry standard or certification.

## Common workflow

```mermaid
flowchart LR
    Policy[Organisation policy and human approval] --> Contract[Protected expected-state contract]
    Agent[Agent or business application] --> Gateway[Authenticated execution gateway]
    Contract --> Gateway
    Gateway --> Writer[Qualified write adapter]
    Writer --> Source[Authoritative business system]
    Source --> Reader[Independent read adapter]
    Contract --> Verifier[Deterministic verifier]
    Reader --> Verifier
    Verifier --> Decision[Passed / failed / unknown]
    Decision --> Gate[Dependent workflow gate]
    Gateway --> Audit[Protected audit and monitoring]
    Verifier --> Audit
```

An agent may propose an operation. A separate authority approves the precise target,
permitted fields and expected result. The agent cannot expand that scope, replace the
observer or grant its own privileges. Only `passed` permits a dependent acceptance gate;
`failed` and `unknown` both block it. Database permissions or a gateway enforce access.
A snapshot comparison cannot reveal an unauthorised read or an intervening change that
was restored before observation.

## Adapter families and current support

| Family | Current implementation | Qualification or implementation still needed |
| --- | --- | --- |
| SQLite | Read verification, targeted identity lookup; experimental controlled text-record operations | Cloud gateway deployment and workload qualification |
| PostgreSQL | Native targeted read verification; controlled text-record operations with local transaction and permission tests | Each managed service and failover profile |
| MySQL / MariaDB | Native bounded read verification and local engine evidence | Controlled writes, indexed selection and service-specific qualification |
| SQL Server | Experimental read connector with native x86-64 Linux and scoped Azure SQL snapshot evidence | Controlled writes, Windows hosting and additional authentication/type coverage |
| MongoDB | Native snapshot read verification with local replica-set evidence | Targeted query contract, transaction/write adapter and sharded-cluster qualification |
| CSV / JSON files | Bounded file observation | Controlled publication with atomic replacement/version checks and filesystem-specific tests |
| HTTPS business APIs | Reviewed source bridge and configured HTTP observation | Provider-specific pagination, version/ETag, permissions, transactional and retry semantics |
| Object stores | No native object-store connector | Object version/generation binding, conditional writes, retention and completeness rules |
| Queues / event streams | No native queue or stream connector | Offset/sequence continuity, duplicate/replay handling, lag and acknowledgement semantics |
| Warehouses / analytical stores | No general warehouse connector | Snapshot/read consistency, query bounds, identity rules and workload-specific limits |
| ERP / CRM / clinical systems | Possible integration through a qualified application API | Explicit business semantics, side effects, access policy and authoritative evidence |
| Legacy / mainframe / industrial systems | No native adapter | Reviewed gateway, safe scope, protocol and system-specific assurance |

A compatible wire protocol is not sufficient evidence for compatibility. Forks, managed
services, engine versions and extensions may change transaction, type or permission
behaviour. Maintain a tested configuration for each supported combination. “Not implemented”
is not a passing conformance result.

## Protocol boundaries

| Interface | Appropriate use | Boundary |
| --- | --- | --- |
| CLI | Local jobs, CI and system automation | Protect executable configuration and prepared state; process exit is not actor identity |
| Go API | Embedded services | Application owns authentication, approval separation and lifecycle |
| MCP stdio | Local agent tools | Process identity and filesystem access determine authority |
| Authenticated remote MCP | Qualified machine clients | Apply supported token and task policies; it remains a verifier endpoint |
| HTTP verification API | Service integration | Inspect verdict, not merely HTTP success; qualify the selected authentication mode |
| Controlled-write HTTP service | Execute approved capabilities | OAuth introspection, execution scope and explicit subject/approval binding; operator commands remain separate |
| Other protocols such as gRPC or messaging | Future adapters | Preserve the same contracts, limits, identity and fail-closed semantics |

Transport adapters must not introduce arbitrary SQL, actor-selected URLs or a way to
replace approved expectations. A write request should identify immutable authority; it
must not contain replacement business values. A receipt confirms execution, while the
independent observation supplies the verification verdict.

## Write-adapter conformance requirements

A qualified write adapter needs evidence for all applicable properties:

1. Bind approval to a specific source, schema, record scope, operation and exact values.
2. Authenticate the caller and enforce its relationship to the approval and tenant.
3. Keep approval creation and mutation outside the actor's authority.
4. Check expiry, revocation and current record versions at execution, not only preparation.
5. Commit the business mutation and single-use consumption atomically, or document and
   test a recovery protocol where the source cannot provide that transaction.
6. Reject ambiguous completion; reconcile through authoritative state before new authority.
7. Reject collateral effects, including unexpected triggers, cascades and replacement rules,
   or include their complete effects in the approved contract and transaction.
8. Preserve exact data types and equality rules; never silently round money or truncate reads.
9. Prove that duplicate, concurrent, delayed and replayed requests cannot expand authority.
10. Verify the committed outcome independently and protect audit records against the actor.
11. Define failover, backup restore, key rotation, clock and cancellation behaviour.
12. Demonstrate denied direct access; testing the gateway alone does not prove non-bypassability.

The SQLite and PostgreSQL adapters implement a subset of this deployment contract: transaction-bound
single-use approvals, value/revision/schema checks and expiry/revocation. They deliberately
reject unsupported schema features. The bundled execution service enforces caller binding;
operator commands handle approval, reconciliation, audit export and recovery invalidation.
Deployments must enforce identity separation and protect/export audit records. These tests
are not evidence for distributed transactions across independent systems.

## Sector adoption profiles

| Sector | Initial bounded use case | Evidence and controls required for adoption |
| --- | --- | --- |
| General enterprise | Catalogue or administrative record changes | Existing identity provider, task ownership, least privilege, repeatable installation and operations |
| Finance | Approved reference-data or case-status updates | Exact decimals, independent reconciliation, separation of duties, retention and controlled downstream effects |
| Health | Administrative scheduling or routing | Minimal patient-data exposure, access audit, authoritative source mapping and clinical review where relevant |
| Government | Case routing and registry administration | Delegated authority, records retention, accessibility, procurement and jurisdiction-specific review |
| Defence | Bounded administrative workflows | Isolated deployment, approved dependencies, classified-data handling, independent assurance and authorised procurement |
| Critical infrastructure | Maintenance records and work-order administration | Network segmentation, operator control, recovery drills and separation from safety-critical control loops |

These are candidate pilots. Each organisation must define acceptable evidence and its
own assurance requirements for the actual workflow.

## Deployment and operations

Support separate trust zones for approval, actor execution and verification. Use private
networking, managed secrets, workload identity where qualified, TLS and source-level access
controls. Provide offline dependency and release verification for isolated environments.
Export bounded operational metrics to Prometheus and protected events to the organisation's
logging/SIEM pipeline; exclude record values, tokens and high-cardinality identifiers from
metrics. Define retention, incident ownership and recovery exercises before production.

Start with one source and one reversible workflow. Test approved outcomes and adversarial
failures, then reproduce installation, restart, recovery and upgrade. Cloud deployment is
one qualification dimension; it does not establish sector compliance or correctness for a
different database. See [enterprise profile](../guides/enterprise-profile.md),
[production controls](../guides/production-controls.md) and
[controlled writes](../guides/controlled-writes.md).

## Path towards a shared standard

Publish versioned contract semantics, stable verdict codes and a reproducible conformance
suite. Define capability declarations so an adapter explicitly rejects unsupported operations.
Maintain reference implementations and compatibility tests independently of agent vendors.
Use public review, documented change proposals, transparent security handling and a clear
compatibility policy. Seek independent implementations and real adopter feedback before
claiming interoperability beyond the tested combinations. Formal standardisation would
require participation and acceptance by an appropriate standards community.
