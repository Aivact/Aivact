# Enterprise direction and current boundary

Aivact is intended to become a verification layer that applications can embed or operate
inside their own trust boundary. It should support many agents and data systems while
keeping correctness rules explicit, versioned and independently observable.

The current implementation is a single-tenant alpha. It has a Go API, CLI, stdio MCP
server, optional authenticated remote MCP, authenticated HTTP service, read-only observations, schemas, privacy defaults and
deployment templates.
It is not a shared multi-tenant SaaS, compliance certification or highly available service.

## Component model

```mermaid
flowchart TB
    subgraph Applications
      A[AI apps / agent frameworks]
      C[CI pipelines / business services]
    end
    O[Trusted operator / approval application] --> P[Prepare approved contract]
    P --> S[(Protected contract store)]
    A -->|MCP or function wrapper| I[CLI / MCP / HTTP interfaces]
    C -->|Go or REST| I
    I --> E[Deterministic verification core]
    S --> E
    E --> R[Reviewed read-only connectors]
    R --> D[(Files / databases / APIs)]
    E --> V[Versioned verdict + evidence summary]
    V --> Applications
    E --> M[Metadata-only metrics]
    A -->|Separate write tools| D
```

Authentication, report privacy and resource limits belong at interfaces. Accepted contracts
and deterministic checks belong in the core. Provider access belongs in reviewed connectors.
A model may propose changes or requirements; it does not decide the verifier's verdict.
Operator acceptance must precede execution and remain inaccessible to the actor.

## Package boundaries

The current tree and module boundaries are documented in [architecture](architecture.md).
One Go module builds four standalone commands. The public Go engine is shared by CLI,
MCP and HTTP adapters; embedded schemas define the persisted and wire artifacts. Keep
independent plugin releases deferred until ownership and compatibility needs justify them.
Agent integrations use the supported command interfaces.
See ADR 0002 for contract and distribution details.

Local identity, deployment and recovery progress is recorded in the [pilot validation record](../quality/enterprise-validation.md). The wider capabilities below remain bounded by that evidence.

## Required next layers

| Capability | Required design before production claims |
| --- | --- |
| Tenant authorization | Tenant-scoped task ownership, every-read enforcement, separate keys/storage and cross-tenant negative tests |
| Human approval | Authenticated approver identity, approved contract version and auditable acceptance; agents cannot grant approval |
| Federated identity | OIDC issuer/audience validation, scopes, rotation/revocation and workload identity; never trust caller tenant headers alone |
| Evidence authenticity | Signed contracts/observations, trusted timestamp/key lifecycle, tamper tests and reproducibility metadata |
| Durable audit | Append-only event history, retention/deletion policy, encrypted storage and bounded evidence export |
| Horizontal scale | External transactional store, immutable IDs, idempotency, work queue, bounded retries, cancellation and restore tests |
| Reliability | Source consistency contract, staleness limits, retry semantics, failover, per-tenant budgets and measured SLOs |
| Plugin ecosystem | Versioned connector API, conformance kit, explicit installation/approval, dependency/license review and process isolation |
| Observability | Low-cardinality metrics, scrubbed traces and structured events; no rows, credentials or prompts in labels/logs |
| Governance | Security response ownership, compatibility/deprecation policy, signed releases, SBOM and independent reviews |

The file-backed service runs one worker process and one replica. Increasing replicas or
adding an HPA would not create safe distributed state. The REST service token authorises
all prepared tasks in that deployment; it is not user-level RBAC. The optional remote MCP
profile separately enforces an introspected subject’s explicit task list, as described in
[remote identity](../guides/remote-identity.md). Deploy independent verifier
instances for separate trust domains until tenant isolation is implemented and tested.

Success criteria for an enterprise pilot: independent observers detect defined seeded
failures, unknown blocks acceptance, identities and data remain isolated, installation is
reproducible, operators can diagnose safely, and the company can reproduce the evidence.
Branding or a large number of connectors is not evidence for those properties.

## Cross-industry interoperability

The [interoperability and adoption contract](interoperability.md) maps database families,
protocols, write-adapter requirements and sector-specific pilot controls. It distinguishes
implemented adapters from proposed extensions and provides the qualification path for
additional engines. The optional controlled SQLite library is an execution component;
the standard verifier services continue to observe sources read-only.
