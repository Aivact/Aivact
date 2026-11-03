# ADR 0001: One package, explicit interfaces and trust boundaries

Status: accepted. See [ADR 0002](0002-go-runtime.md) for runtime and contract semantics.

The engine must work in local automation, AI applications and hosted services. Premature
independent package releases would add version coordination while the contract format is
still evolving. One Go module therefore contains a public engine, internal connectors and interface
adapters. Command entry points compose these packages; the engine does not import adapters.

Preparation remains an operator operation. MCP and HTTP accept a task ID and cannot replace
its requirements, target URL or SQL. HTTP always emits summary evidence, even if local MCP
is configured for full values. The service's file-backed storage is read-only at runtime;
an operator process/job writes prepared contracts under the same mount paths and identity.

The service is single-tenant and single-replica. A strong bearer token is an initial service
credential, not an enterprise identity system. TLS, ingress access policy, throttling and
network controls must be provided by deployment infrastructure. OIDC, tenant authorization,
authenticated evidence and external durable storage are explicit future requirements.

No arbitrary connector code is loaded from configuration or model input. New adapters must
update the schema, implement bounded complete observations, pass conformance tests and
undergo permission, dependency and license review. Cloud-specific SDKs will be optional.
