# Local production-readiness rehearsal

This record covers local preparation against source candidate `cd5f594`. It adds
evidence for release handling and a bounded Linux operating profile; it does not
declare the alpha production-ready or replace independent security review.

## Artifact and installation checks

Two separate builds using Go 1.27.3 produced byte-identical Linux ARM64 and macOS
ARM64 archives and checksum manifests. The archives include dependency inventories
and license texts. All four macOS commands started natively. Linux ARM64 packaged
checks exercised preparation, failed/passed/unknown verdicts and same-version
removal/reinstallation while preserving the original contracts.

A loopback download rehearsal verified archive checksums. An ephemeral SSH test
identity verified the checksum manifest; changed manifest bytes, a wrong identity,
a wrong namespace and changed archive bytes were rejected. The test signing key
was removed. These checks validate the local procedure, not a real publisher
identity, source-bound release attestation or public installation URL.

## Sustained Linux API checks

The local Linux ARM64 container exercised 1,000 records with eight client workers
and two server verification slots. Each cycle covered passed, failed, unknown and
recovered passed verdicts, checking both names and numeric codes. The service
restarted every ten cycles; original contract hashes remained unchanged.

| Backend | Duration (seconds) | Cycles | Requests | Verdict responses | Busy responses | Restarts | Unexpected responses |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| SQLite | 900.89 | 282 | 18048 | 3861 | 14187 | 28 | 0 |
| PostgreSQL 17 | 902.13 | 287 | 18368 | 3523 | 14845 | 28 | 0 |

Verdict responses include deliberately failed and unknown observations; they are
not all successful business changes. Busy replies required HTTP 503 and the
specified retry header. This deliberately saturated configuration is not a
production throughput or latency guarantee. Neither API container was OOM-killed
under its 256 MiB limit. All owned containers, fixture volumes and networks were
removed and their absence checked.

SQLite state changes occurred inside a Linux volume. PostgreSQL used a synthetic
loopback fixture, not production remote authentication or TLS. Initial host-mount
and network fixture attempts failed and were retained in the test evidence; the
corrected fixtures passed before the sustained runs. These fifteen-minute checks
do not establish multi-day reliability, automatic failover or production SLOs.

## One-hour Linux API follow-up

Both backends completed a one-hour run on the same Linux ARM64 image and unchanged
runtime source. Each used 1,000 records, eight client workers and two server slots,
with passed, failed, unknown and recovered-passed phases. The runs overlapped;
these measurements are not isolated capacity benchmarks.

| Backend | Seconds | Cycles | Workload requests | Verdict responses | Expected busy replies | Service restarts | Unexpected responses |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| SQLite | 3602.02 | 1204 | 77056 | 10985 | 66071 | 120 | 0 |
| PostgreSQL 17 | 3602.61 | 1204 | 77056 | 9859 | 67197 | 120 | 0 |

Verdict responses include intentionally failed and unknown observations. Expected
busy replies were HTTP 503 with the required retry header; the high rejection
count reflects deliberate saturation, not a suitable production rejection target.
The table counts workload batches, not readiness probes or additional restart
checks. Original contract hashes remained unchanged and neither API container was
OOM-killed under its 256 MiB limit. Final exit codes were zero. Exact container IDs,
fixture volumes including the database's anonymous volume, and the custom network
were confirmed absent after cleanup. Unrelated resources and existing images were
preserved.

Frequent restarts test state preservation and recovery. They do not establish
uninterrupted-process leak freedom, multi-day endurance or production SLOs. Remote
TLS, real notification recipients and application-specific acceptance remain
separate gates.

## Recovery and monitoring rehearsal

The documentation revision `bdce6de` retains the same runtime and module hashes.
Additional local checks exercised the operator procedures against those binaries:

| Check | Result | Scope |
| --- | --- | --- |
| SQLite consistent backup and contract recovery | 9 checks passed | Native macOS ARM64 CLI; stale data and corrupt contracts block acceptance |
| PostgreSQL permissions, transactions and logical restore | 15 checks passed | Temporary native PostgreSQL 16 cluster and ARM64 CLI; original expectations retained |
| Contract-state recovery | 13 scenarios passed, none skipped | Missing, damaged, interrupted, restored and unsupported contract states |
| Approval recovery and rollback | 4 race-enabled tests passed | Restored-authority invalidation, process recovery, full SQLite storage and audit-write failure |
| PostgreSQL data and approval-ledger restore | 6 checks passed | Linux ARM64 with PostgreSQL 17; pending authority invalidated before reuse |
| Metric-driven alerts | 11 checks passed; 3 firing and 3 resolved notifications | Local Prometheus and Alertmanager to a synthetic webhook |

The Linux PostgreSQL restore retained the earlier committed change and restored a
later record and approval to their pre-execution state. Operator invalidation
rejected both old approval IDs without changing restored data. These are logical
restore checks, distinct from provider-managed recovery evidence.

The alert fixture exercised missing evidence, invalid collector credentials and
service shutdown/restart. Early host-bind source rewrite attempts returned unknown
instead of the expected settled value; the corrected Linux-volume fixture passed.
No runtime change suppressed those outcomes. Desktop shared-file propagation is
outside that pass. All recovery and alert fixtures were removed.

See [recovery rehearsal](../guides/recovery-rehearsal.md),
[observability](../guides/observability.md) and the
[release evidence map](release-evidence-map.md). External recipient delivery,
production TLS and application recovery targets remain separate acceptance work.

## Repeated controlled execution

A separate native macOS ARM64 race-enabled run exercised 900 seconds per backend:
6,743 complete SQLite cycles and 6,865 PostgreSQL 16 cycles. Every cycle inserted,
renamed and deleted an approved record, rejected a cancelled attempt before each
successful execution, rejected replay afterward, and checked that the final table
was empty. Both subtests passed without skips and the overall exit code was zero.
The owned PostgreSQL process stopped and its temporary directory was removed.

This evidence covers repeated library execution on the stated native platform.
It does not establish remote OAuth availability, Linux race-detector execution,
unbounded endurance, production capacity or the consuming application's behaviour.

## Security and publication checks

The recorded vulnerability scan reported no reachable known vulnerabilities and no
affected imported packages. It identified GO-2026-5932 in the uncalled
`golang.org/x/crypto/openpgp` package within the required module graph. Keep this
finding in the review inventory and rescan when dependency usage changes.

Current publication inspection and a known-credential-pattern scan of reachable
text history passed. Binary history and general confidentiality review are outside
the pattern scan. A follow-up source/history check also accepted the six explicitly allowed animation
assets by exact hash while retaining credential-pattern and path restrictions. This
does not inspect their rendered content. These checks are not independent security approval.

## Remaining decisions

The maintainer must establish the supported release scope, version, publication
location, publisher trust and vulnerability-reporting channel. The application's
workload, recovery targets and real alert recipient determine operational acceptance.
An independent reviewer must assess the security boundaries and verify significant
fixes. Actual published-version upgrade/rollback pairs need testing as releases exist.

See [release publication](../maintainers/release-publication.md),
[operational acceptance](../guides/operational-acceptance.md),
[the independent review scope](../maintainers/security-review.md) and
[the release checklist](../maintainers/release-checklist.md).
