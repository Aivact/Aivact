# Release evidence and boundaries

Start with the [current release acceptance report](release-acceptance.md) for
consolidated outcomes and remaining decisions.

Use this map when describing the first single-tenant Linux SQLite/PostgreSQL
profile. Evidence applies to its recorded revision and configuration. A product
capability, a tested deployment and an operational guarantee are different claims.

| Claim | Evidence and supported wording | Boundary |
| --- | --- | --- |
| Independent result verification | Original prepared tasks distinguish approved results, collateral changes and unavailable evidence; see [validation](validation.md) | Only configured records and fields are observed; a pass is a point-in-time observation |
| Controlled execution | SQLite/PostgreSQL text-record operations enforce approved authority, revision checks and replay rejection; see [controlled execution](controlled-execution.md) | Experimental; actors must not bypass the service with database credentials |
| Local Linux service operation | Non-root, read-only container checks include verdicts, overload rejection and process restart; see [local readiness](local-production-readiness.md) | Synthetic workload; not a production latency, availability or multi-day guarantee |
| Recovery with original evidence | SQLite and PostgreSQL restore drills reject stale business state and damaged contracts; restored pending approval invalidation is exercised | Backup encryption, retention, scheduling and application recovery targets remain operator responsibilities |
| Monitoring integration | Authenticated metrics reach Prometheus; metric-driven firing and resolved events reach a local webhook through Alertmanager | No built-in paging service; external recipient and production TLS acceptance remain separate |
| Provider deployment | Scoped AWS, Azure and Google deployments have [recorded evidence](enterprise-validation.md), including separate managed recovery drills | No blanket cloud certification, regional disaster recovery or automatic application-pool recovery claim |
| Platform compatibility | Recorded native CI and packaged checks apply to their tested OS/architecture and revision | Cross-building alone does not qualify a native target; advertised final artifacts need installation checks |
| Artifact integrity | Repeat builds, checksums and temporary-key tamper-rejection rehearsal passed | A test key is not the publisher identity; actual provenance and publication remain release gates |
| Security | Automated tests, bounded fuzzing and reachable-vulnerability checks provide evidence | No independent review has been completed; no sector certification or security SLA |

## Claims excluded from the initial profile

Do not describe the current alpha as universally production-ready, multi-tenant,
exactly-once across services, tamper-proof against administrators, or able to detect
unobserved reads from unchanged records. Source permissions and application
acceptance controls remain necessary. Other connectors can support independent
verification without supporting controlled writes.

SQLite approval persistence across an emulated Windows OS restart has scoped
[package evidence](package-validation.md). Native Windows reboot recovery,
Windows-hosted SQL Server, multi-day endurance,
automatic reconnection in a particular consuming application and regional loss
require their own acceptance evidence if advertised. They are not implied by
passing process-restart, native Linux SQL Server or provider-forced failover tests.

## Final acceptance

The maintainer selects the release scope and version, publisher identity,
repository protections and private reporting channel. The deployment owner sets
workload and recovery requirements and tests real alert delivery. An independent
reviewer assesses the security boundaries and significant fixes. Publication then
requires verification of the actual downloadable artifacts on supported targets.
See [the release checklist](../maintainers/release-checklist.md).
