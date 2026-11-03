# Changelog

## 0.1.0-alpha.2: unpublished

- Add a recovery rehearsal, release evidence map and local metric-driven alert
  acceptance, with explicit deployment and independent-review boundaries.

- Record managed PostgreSQL failover, point-in-time restore and restored-approval
  reconciliation across the qualified AWS, Google and Azure configurations.
- Document release verification and operational acceptance procedures, including
  signing trust, uncertain write outcomes and deployment-specific capacity targets.
- Grant explicit role membership in managed PostgreSQL permission-test fixtures;
  production database permissions are unchanged.

- Use Go 1.27.3 and Go 1.26.10 for builds and validation to address GO-2026-6809.
- Correct the Docker context allowlist for controlled execution and remote authentication.
- Add SQLite storage-exhaustion rollback/recovery coverage and a scoped Linux operating profile.

- Set the Go module path to `github.com/Aivact/Aivact`. Go consumers must update
  imports; command names, contract formats and report semantics are unchanged.

- Add optional transition evidence to reports: completed, pending, already-satisfied and
  unexpected fields, plus missing/extra records. No actor attribution is inferred.
  Strict schema consumers must update their report schema before upgrading.
- Add MySQL/MariaDB and MongoDB connectors with real local-engine validation; SQL Server
  remains experimental, with native x64 Linux reader validation and explicit type/authentication limits.
- Add frozen operator-approved record selection after complete bounded observations.
  Deploy updated binaries together when using new source fields or kinds.

- Disable Kubernetes service-link environment injection and set the numeric API port
  explicitly, preventing startup failure when the `aivact` Service already exists.
- Seed empty owner-only contract storage in the container image for non-root Docker
  named volumes; document Desktop bind-mount permission and consistency limitations.
- Provide the Go verifier, CLI, MCP and authenticated HTTP service.
- Preserve CSV, SQLite, PostgreSQL and HTTP JSON connector scope and exact-update behavior.
- Version stored contracts as schema 2 / aivact-json/2; reject unsupported state versions explicitly.
- Add Go regression, race, fuzz, real database and process integration tests.
- Provide standalone commands, license inventories and checked archives.
- Update CI, Docker/Compose, Go installation and compatibility documentation.
- Group the public verifier under `pkg/aivact`, process tests under `tests/integration`,
  Docker assets under `deploy/docker`, and documentation by purpose. The local Go import
  changes from `aivact` to `aivact/pkg/aivact`; command names and persisted formats stay the same.
- Exclude internal test infrastructure and non-release assets from distribution.


## Unreleased record operations

- Add explicit inserts, deletes and disjoint identity mappings using schema 3 and exact-records/1; retain existing update contracts.
- Add status_code 0/1/2 alongside passed/failed/unknown, distinct from HTTP transport codes.
- Recompute stored expectations from approved operations before verification.
- Add lifecycle conformance checks and setup/access-boundary guides.
