# Documentation

Explore the [animated system walkthrough, connector examples and integration paths](guides/system-walkthrough.md).

Start with [installation](guides/installation.md), then choose a
[CLI, MCP, HTTP or Go integration](guides/integrations.md).
Use the [step-by-step use cases](guides/use-cases.md) for local updates, database/API agents,
MCP assistants, internal services and CI acceptance gates.
The [database quickstarts](guides/connector-quickstarts.md) and
[Python/JavaScript clients](guides/language-clients.md) provide complete synthetic setups.

| Directory | Contents |
| --- | --- |
| `guides/` | [Installation](guides/installation.md), [integrations](guides/integrations.md), [operations](guides/operations.md) and [deployment](guides/deployment.md) |
| `design/` | [Architecture](design/architecture.md), [enterprise direction](design/enterprise-design.md) and [brand identity](design/brand.md) |
| `quality/` | [Test matrix](quality/test-matrix.md), [validation record](quality/validation.md) and [deployment/agent pilot](quality/lab-validation.md) |
| `maintainers/` | [Publication boundaries](maintainers/publishing.md) and [release checklist](maintainers/release-checklist.md), and [distribution plan](maintainers/distribution-plan.md) |
| `decisions/` | [Trust boundaries](decisions/0001-package-and-trust-boundaries.md) and [Go runtime decision](decisions/0002-go-runtime.md) |

Read [transition evidence](guides/transition-evidence.md) to distinguish completed changes from states that were already correct.

For cluster source access, see [Kubernetes data sources](guides/kubernetes-data-sources.md).

For provider-specific qualification, see [Google Cloud](guides/google-cloud-pilot.md),
[AWS deployment and qualification](guides/aws-deployment.md) and
[Azure Linux deployment](guides/azure-deployment.md).

See the [system walkthrough](guides/system-walkthrough.md) for an introduction
and interactive integration examples. The standalone product website is maintained separately.

## Repository layout

```text
Aivact/
  cmd/                    executable entry points, one directory per command
  pkg/aivact/             public Go verifier and its package tests
  pkg/controlledwrite/    experimental trusted database executor
  internal/               implementation packages and their package tests
  schemas/                embedded JSON schemas and their Go loader
  tests/integration/      CLI, MCP and HTTP process integration tests
  tools/                  maintainer commands, one directory per tool
  examples/               small synthetic examples safe to publish
  deploy/
    docker/               Dockerfile, Compose and example configuration
    k8s/                  Kubernetes manifests and Kustomize base
  docs/                   this index and documentation by purpose
  .github/                CI and repository collaboration configuration
```

The root holds Go module files, build/check configuration and standard repository
documents such as README, LICENSE, NOTICE, CONTRIBUTING, SECURITY and CHANGELOG.
Application source belongs in packages. Keep one Go module until independent release
and compatibility requirements justify more. The public import during local development
is `github.com/Aivact/Aivact/pkg/aivact`. No versioned public installation is claimed
until a release is published and tested.

## Where to put new work

- Keep `cmd/` entry points small. Put interface handling in the corresponding
  `internal/cli`, `internal/mcpserver` or `internal/httpapi` package.
- Keep verification behavior in `pkg/aivact/`; source access belongs in
  `internal/connectors/`. The verifier must not import its interface adapters.
- Keep unit, regression, fuzz and benchmark tests next to the package they exercise.
  Put tests that launch real executables under `tests/integration/`; shared synthetic
  fixture builders live in `internal/testutil/`. Use `t.TempDir()` for mutable test data.
- Put maintainer programs under `tools/<command>/`, deployment assets under `deploy/`
  and documentation in the category above. Run documented shell commands from the
  repository root unless a guide says otherwise.
- Add dependencies through `go.mod` and `go.sum`; review necessity and licenses.
  Avoid catch-all helper packages and empty directories for hypothetical features.

## Local output and private material

| Ignored path | Purpose |
| --- | --- |
| `bin/` | Local executables from `make build` |
| `dist/` | Reviewed release archives and checksums from `make release` |
| `reports/coverage/` | Coverage profiles from `make coverage` (requires local PostgreSQL tools) |
| `reports/` | Other generated test and validation reports |
| `tmp/` | Temporary local scratch work; do not put source here |
| `.aivact/` | Private prepared state for the example configuration |

Git ignores, the publication allowlist
and the Docker context rules exclude private/generated material; they do not erase
previously tracked files or history. See [publication controls](maintainers/publishing.md).

## Adoption and maintenance

- [Adoption roadmap and release gates](design/adoption-roadmap.md)
- [License, maintenance and contributions](maintainers/governance.md)

- [CLI command and flag reference](guides/cli-reference.md)
- [Expose another source through an HTTP bridge](guides/http-source-bridge.md)

## Database connectors and scope

- [Scoped verification and industry examples](guides/scoped-verification.md)
- [MySQL and MariaDB](guides/mysql.md)
- [MongoDB](guides/mongodb.md)
- [SQL Server: experimental](guides/sqlserver.md)

- [Database expansion validation](quality/database-validation.md)

For enterprise integration, start with the [single-tenant profile](guides/enterprise-profile.md), [remote identity setup](guides/remote-identity.md), [Helm deployment](../deploy/helm/aivact/README.md) and [executed pilot checks](quality/enterprise-validation.md).

See [approved record operations](guides/record-operations.md) for inserts, deletes, identity changes and numeric verdicts, and [agent access boundaries](guides/agent-access-boundaries.md) for prevention controls.

- [Controlled writes and approval lifecycle](guides/controlled-writes.md)
- [Interoperability and cross-industry adoption](design/interoperability.md)
- [Controlled execution validation](quality/controlled-execution.md)

See [the application architecture in action](guides/application-integration.md) for animated read, create, update, delete and existing-API flows, with integration steps and storage responsibilities.

## Linux release qualification

See the [Linux release profile](guides/linux-production-profile.md) for the initial deployment scope, operating procedures and upgrade/rollback gates.

Current installation-package evidence: [package validation report](quality/package-validation.md).

Consolidated outcomes and remaining gates: [current release acceptance](quality/release-acceptance.md).
