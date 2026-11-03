# Verification and validation

Validation covers the engine, interfaces, connectors and deployment configurations described below. A passing test establishes the tested behavior and environment; it does not certify every deployment or replace independent security review.

## Coverage

| Area | Validated behavior |
| --- | --- |
| Engine | Approved updates, preservation rules, duplicate identities, incomplete observations and invalid input |
| Record operations | Insertion, deletion, identity changes, empty-source insertion and rejection of unapproved operations |
| Value fidelity | CSV byte preservation, SQLite scalar types, exact integers and database decimal representations |
| Interfaces | CLI verdict and exit-code agreement, MCP initialization and verification, HTTP authentication and readiness |
| Related records | Reserved generated values, consistent parent/child observations and restricted database roles |
| Containers | Non-root execution, read-only verifier mounts, protected contracts and token rotation |
| Kubernetes | Service startup, persistent contracts, allowed/denied traffic and cleanup |
| Distribution | Cross-platform archive builds, checksums, license inventory and native archive smoke tests on the recorded platform |

See [database validation](database-validation.md), [deployment validation](lab-validation.md), [enterprise validation](enterprise-validation.md) and [GKE validation](../guides/google-cloud-pilot.md) for environment-specific evidence.

## Reproduce

Use the recommended toolchain from the [installation guide](../guides/installation.md). PostgreSQL integration requires `initdb` and `pg_ctl` on PATH.

```sh
go run ./tools/test-postgres -race -count=1 ./...
go vet ./...
go mod verify
go run golang.org/x/vuln/cmd/govulncheck@v1.8.0 ./...
go run ./tools/check-publication
make coverage
```

See the [test matrix](test-matrix.md) for connector opt-ins, fuzz targets and process tests. An ordinary suite can skip external database checks when their fixture settings are absent. Record executed and skipped checks separately.

## Interpret results

Coverage applies to the selected packages and measured source revision. Cross-compilation does not establish native runtime compatibility. Benchmarks require a matched workload and platform; cumulative allocations are not peak resident memory. Dependency scans identify known advisories and must be repeated for each release.

Generated values must be reserved before approval. Related-table verification covers the records exposed through one consistent observation. Source permissions control reads; independent source logs record access attempts. Native x86-64 SQL Server, cloud integrations beyond the recorded GKE and EKS configurations, and independent security review remain separate qualification requirements.
