# Continuous integration and qualification

## Routine checks

| Change | Checks |
| --- | --- |
| Product pull request | Current Go toolchain on Linux, Windows and macOS; PostgreSQL 14/17; vulnerability scan and fuzzing; distribution and container smoke |
| Product change on main | Both supported Go toolchains on all three operating systems, plus the database, security, distribution and container checks |
| Documentation only | Publication boundaries on Linux |
| Windows runtime or qualification changes on main | Separate-user ACLs, installed commands and approval recovery |
| Manual qualification | Full main workflow matrix, or the selected deployment workflow |

Branch pushes do not duplicate pull-request runs. Superseded runs are cancelled. Security regressions remain in the full portable race suite; the security job performs the distinct vulnerability scan and bounded fuzz tests. Artifacts expire after seven days. A documentation-only pass is not a runtime qualification.

Run the full `checks` workflow manually when preparing a release, including a release containing only documentation changes. Inspect every required job, especially distribution and container smoke. A job blocked before startup is unexecuted, not a test pass. Retain the source revision and reviewed results with release evidence.

Path filters exclude documentation from runtime jobs. If repository rules require a skipped workflow, adapt the required-check rules before relying on those filters; do not bypass a required review to merge.

## Local equivalents

With Go and PostgreSQL tools on PATH:

```sh
go run ./tools/test-postgres -race -count=1 ./...
go vet ./...
go mod verify
go run golang.org/x/vuln/cmd/govulncheck@v1.8.0 ./...
go run ./tools/release -targets linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64,windows/arm64
go run ./tools/check-publication -dist dist
```

Cross-built archives establish packaging, not execution on their target operating system. Container tests establish the recorded image architecture and runtime configuration.

## Deployment readiness

The Linux single-tenant profile can proceed to a selected cloud pilot after its local acceptance checks pass. Each pilot must exercise its own identity, networking, persistent storage, recovery and cleanup. The recorded GKE pilot is limited to the configuration in the [Google Cloud guide](../guides/google-cloud-pilot.md).

Keep the following separate from a Linux pilot readiness claim:

- Windows full-system reboot and power-loss recovery need a working guest or dedicated Windows host.
- SQL Server remains experimental until a supported native Intel/AMD environment passes the [connector acceptance](../guides/sqlserver.md).
- Bounded soak results do not establish multi-day endurance or customer capacity.
- Source-snapshot compatibility does not qualify future published-release pairs.
- Automated security checks do not constitute an independent security review.

See [enterprise validation](enterprise-validation.md) for executed checks and boundaries, and [Windows deployment](windows-deployment.md) for platform evidence.
