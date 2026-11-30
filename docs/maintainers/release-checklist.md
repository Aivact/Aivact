# Release checklist

These boxes are final publication gates across the advertised release targets. Completed
local Linux work is recorded separately in [Linux release validation](../quality/linux-release-validation.md);
an open publication gate does not negate its completed local subchecks.

## Completed candidate evidence

The reviewed organization candidate passed post-merge CI, including both supported
Go toolchains on Linux, Intel macOS and Windows, live PostgreSQL integration,
distribution and Windows isolation. Evidence is bound to immutable source revisions
in the maintainer’s release record. Repeat affected checks when dependencies or
release inputs change.

- [x] Go module path configured as `github.com/Aivact/Aivact`.
- [x] Formatting, static analysis, module verification and race-enabled OS tests.
- [ ] Requalify native Linux, macOS and Windows packages with the Go 1.26.11 and 1.27.4 security refresh. Previous evidence covers the earlier toolchains.
- [x] Live PostgreSQL 14 and 17 integration and controlled-write regressions.
- [x] Reachable-vulnerability scan and bounded security/fuzz checks.
- [x] Container smoke, six-target archive build, publication inspection and checksums.
- [x] Separate Windows deployment and documentation workflows.
- [x] Scoped AWS, Google and Azure deployment evidence, with managed PostgreSQL
      recovery results and owned-resource cleanup documented separately.

See the post-merge checks (evidence retained by the maintainer),
Windows deployment (evidence retained by the maintainer)
and documentation (evidence retained by the maintainer).
Cross-built archives are not evidence of native execution on every architecture.
The [local production rehearsal](../quality/local-production-readiness.md) adds
repeat-build, packaged-installation and tamper-rejection evidence.
Use the [release evidence map](../quality/release-evidence-map.md) to keep capability
claims separate from environment qualification and operational guarantees.

Current outcomes and remaining decisions are consolidated in the
[release acceptance report](../quality/release-acceptance.md). Distribution evidence is in the
[package validation report](../quality/package-validation.md).

## Publication and production gates still open

- [ ] Final release version, immutable revision, compatibility scope and changelog approved.
- [ ] Workload, concurrency, latency, capacity and recovery targets accepted for the
      intended deployment; representative endurance and real operator alert delivery verified.
- [ ] Repository/release protections enabled and delivery to the security contact in
      [SECURITY.md](../../SECURITY.md) tested.
- [ ] Installation channels selected and versioned archives, container images and Helm
      packages prepared according to the [distribution plan](distribution-plan.md).
- [ ] npm launcher, Homebrew tap and Windows package-manager distribution implemented,
      with installation, integrity, upgrade and removal checks.
- [ ] Website published with verified documentation, installation, support and release links.
- [ ] Publisher identity, signing/attestation policy and registry permissions established.
- [x] GitHub organization and npm namespace established.
- [ ] Final publisher access and ownership references verified before publication;
      repository transfer, module paths, release URLs, registry access, website links
      and workflow permissions checked under the final ownership.
- [ ] Distribution accounts prepared: npm publisher and organization scope; GitHub
      organization, Releases, Homebrew tap, Scoop bucket and OCI registry namespace.
      Track winget and Chocolatey as additional channels requiring their own packaging
      and validation before advertising availability.
- [ ] Final artifacts authenticated, installed from real publication URLs and checked
      on every advertised native target; source/history reviewed for publication suitability.
- [ ] Actual released-version upgrade and rollback pairs qualified as releases exist.
- [ ] Final production gate: independent security review completed and significant
      findings resolved, with affected tests repeated on the release candidate.
- [x] Establish one current release acceptance report and update its entry-point links.
- [ ] Refresh that report against the final approved candidate before publication;
      update documentation links to it and retain detailed historical evidence privately.
      Include supported scope, artifact identity, outcomes, exclusions and remaining actions,
      without a development timeline or first-commit narrative.

Arrange the reviewer in parallel with packaging and operational work. Listing the
review last does not defer fixing known security issues or permit unsupported
production claims. Prerelease publication must retain its explicit alpha status.

Local rehearsal can validate procedures and reject tampering. It cannot establish
an external publisher identity, a working public URL, an independent review or an
application's production requirements. Use [release publication](release-publication.md)
and [operational acceptance](../guides/operational-acceptance.md) to close these gates.

This checklist records remaining release gates; it is not an assertion of industry
certification, enterprise readiness, security audit or deployment validation.

## Repository protection before release

Route release changes through pull requests.
Before enabling this policy, confirm the repository plan supports the required rules and
record the settings applied. Protect main against direct pushes, force pushes and deletion;
require the relevant successful CI checks and resolved review conversations before merge.
Keep bypass permissions minimal. Introduce required independent approval when a reviewer
is available; the sole maintainer cannot approve their own pull request. Until then, use
PRs and required checks without implying independent review. Dependency-update PRs follow
the same checks. Do not suppress failing tests or notifications to make the repository
appear healthy. This checklist records a future change, not protection already enabled.

## Scoped Linux release target

Use the [Linux release profile](../guides/linux-production-profile.md) for the first
single-tenant SQLite/PostgreSQL deployment. The [security review scope](security-review.md)
defines the independent review still required. Checklist items above are final publication
gates across supported targets; recorded scoped passes are not lost when a gate
remains open for the final release or another architecture.

## Remaining release decisions

| Gate | Required evidence |
| --- | --- |
| AWS deployment | EKS integration, RDS PostgreSQL and owned-resource cleanup have recorded evidence in the [AWS guide](../guides/aws-deployment.md). Subsequent managed PITR and provider-forced Multi-AZ failover passed with explicit resolver correction; automatic application reconnection remains a separate gate |
| Azure deployment | AKS integration, workload identity, secrets, managed PostgreSQL, Azure SQL and cleanup have recorded evidence in the [Azure guide](../guides/azure-deployment.md). Subsequent native Linux service/reboot, PostgreSQL PITR and provider-forced HA failover checks passed. Windows reboot, abrupt power loss and automatic application reconnection remain separate gates |
| Managed databases | Preserve the tested RDS and Azure database scope. RDS, Azure PostgreSQL and Cloud SQL have bounded PITR and provider-forced HA evidence. Preserve each tested topology and client boundary; automatic pool recovery and regional loss remain separate |
| SQL Server | Native x86-64 Linux connector checks passed; see the [SQL Server scope](../guides/sqlserver.md). Windows-hosted SQL Server and broader type/authentication support remain separate |
| Windows deployment | Hosted separate-user isolation, command startup and process recovery passed in the recorded hosted qualification. Emulated desktop package lifecycle and OS restart persistence passed separately. Native Scoop package lifecycle has separate passing evidence; abrupt power-loss recovery remains outside that scope |
| Publication | Select a release revision and tag, verify reporting/repository controls, authenticate artifact provenance, publish and test real installation URLs |
| Compatibility | Test actual released-version upgrade and rollback pairs as releases become available |
| Extended operations | Multi-day endurance, abrupt node/zone failure and production alert delivery where those deployment claims are required |
| Security review | Independent review of approval boundaries, replay/revocation, credentials, isolation and exposed interfaces |

AWS, Azure and managed-database evidence is needed to claim those deployments as
qualified. It is not a prerequisite for a narrowly scoped local alpha release.
Production security, availability and regulatory claims require their own evidence.

## Deferred adoption work

- [ ] Enable **Sponsor this project** after adoption is established and the maintainer
      approves activation. Prepare the GitHub Sponsors organization profile, eligibility and payout setup,
      sponsorship tiers and benefits, then add verified repository and website links.
      Verify activation and any initial sponsorship separately; do not display an
      unconfirmed sponsor badge or imply independent endorsement. Keep funding separate
      from testimonials, certification and security review. This is not a production gate.
