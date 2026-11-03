# Architecture

Aivact is one Go module with four commands and a shared deterministic engine.
The operator selects a configured recipe and prepares a baseline before an actor runs.
The verifier later reads the same configured source and compares every selected record
and field against the sealed expected state. Row ordering does not affect the verdict.

```text
Aivact/
  pkg/aivact/             public Go engine, validated configuration and package tests
  cmd/
    aivact/               operator/local CLI
    aivact-mcp/           stdio or authenticated HTTP MCP process
    aivact-api/           authenticated HTTP process
  internal/
    connectors/           bounded file, SQL, document and HTTP readers
    jsonutil/             strict parser and versioned canonical encoding
    storage/              bounded regular-file reads and atomic private publication
    cli/, mcpserver/, httpapi/  interface adapters
    publication/          source/index/archive inspection
    distribution/         dependency and license inventory
    testutil/             synthetic in-repository fixtures
  schemas/                embedded and published JSON Schema 2020-12 documents
  tests/integration/      real command/MCP/HTTP process tests
  tools/                  Go release, publication, license and PostgreSQL runners
  examples/               public synthetic input and configuration
  deploy/docker/          Dockerfile, Compose and example configuration
  deploy/k8s/             Kubernetes manifests and Kustomize base
  docs/                   guides, design, quality, maintainers and decisions
```

See the [documentation index](../README.md) for placement conventions and ignored output
directories. The public package import is `github.com/Aivact/Aivact/pkg/aivact`. Versioned distribution remains
unpublished. Unit, regression, fuzz and benchmark tests are co-located with their packages.

```mermaid
flowchart LR
  O[Trusted operator] --> P[Prepare contract]
  P --> S[(Private state)]
  A[Acting application] -->|Separate write tools| D[(Source)]
  C[CLI / MCP / HTTP / Go] --> V[Verifier]
  S --> V
  V -->|Independent bounded read| D
  V --> R[passed / failed / unknown]
```

A successful verdict covers the configured table/columns or complete record array,
not all possible side effects of an AI agent. Sources and configuration are immutable
within one Verifier instance. Recreate/restart it to apply operator configuration changes.
A stored contract binds its root and source definition; changed/revoked sources return
unknown. Editing a recipe after preparation does not replace an existing contract.

The actor must not write approved configuration or prepared state. Contract SHA-256
checks detect accidental modification; a party able to rewrite both contract and hash
can forge them. This alpha has no signature, trusted remote attestation or independent
audit store. Credentials, source integrity and process/OS isolation remain operator duties.

The Go library does not depend on MCP or HTTP adapters. The current connector bundle
includes database drivers; building each command as one static binary simplifies delivery.
Independent plugin/distribution releases are deferred until ownership and compatibility
requirements justify them. See [ADR 0002](../decisions/0002-go-runtime.md).
