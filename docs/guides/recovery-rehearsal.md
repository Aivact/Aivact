# Recovery rehearsal

Use synthetic records in an isolated instance before adopting a backup procedure.
The goal is to recover the original expectation and correctly distinguish complete,
incomplete and unavailable work. A backup command succeeding is not acceptance.

## Establish the recovery boundary

1. Stop new preparation and execution. Coordinate the business application's writers
   so the database snapshot and task inventory describe a known boundary.
2. Record the source revision, binary/image digest, source configuration, task IDs,
   approval states and committed business operations. Keep the inventory outside
   the actor's writable storage.
3. Preserve the original contracts and matching configuration with their ownership
   and permissions. On POSIX, contract storage is mode 0700 and contract files 0600.
4. Back up business data and execution tables together. For SQLite, use its online
   backup API or another supported consistent mechanism; do not copy a live database
   file while ignoring its WAL. For PostgreSQL, use a consistent database dump or
   the provider's supported backup method. Preserve required roles and secrets
   separately through the deployment's protected facilities.
5. Protect backups as business data. Configure encryption, access, retention and
   deletion through the backup system. Aivact does not provide these services.

## Exercise the original task

For a catalog example, prepare a contract that changes P001 from 10.00 to 12.00
while retaining P002 at 20.00. Save a pre-action snapshot. Commit the approved
change and save an approved-state snapshot. Keep the original task throughout.

| Rehearsal step | Required outcome |
| --- | --- |
| Verify before the approved change | `failed / 1`: required work is absent |
| Verify after the approved change commits | `passed / 0` |
| Change P002 to 99.00 | `failed / 1`: collateral drift |
| Restore only the original contract | Drift still fails; contract recovery does not recover business data |
| Restore approved business data and original contract | `passed / 0` |
| Interrupt or corrupt contract restoration | `unknown / 2` or a blocking error; never accept |
| Restore the original intact contract | Fresh verification can pass again |
| Restore the pre-action database snapshot | `failed / 1`: the required change is missing again |

Before reopening, compare the recovered task inventory, configuration, file modes
and contract hashes with the independently protected inventory. Check source
freshness and every outstanding operation. A valid hash alone does not prove that
a backup is current or that its original publisher was trusted.

## Reconcile execution approvals

A consistent snapshot can legitimately contain an approval that was pending at the
snapshot but consumed later. Keep the restored execution endpoint isolated.
Reconcile business records and execution events with evidence retained outside the
backup; invalidate restored pending authority using the operator procedure in
[controlled writes](controlled-writes.md). Prove that old approval IDs cannot
execute, and issue fresh approvals only after reconciliation.

Do not create replacement verification contracts merely to hide lost work. Binary
rollback does not undo business changes, and restoring a database can revive old
authority. See [managed recovery](managed-database-recovery.md) for provider drills.

## Evidence and limits

Local SQLite recovery exercised the table above, inventory and permission checks.
The PostgreSQL drill also exercised read-only and column-restricted roles,
uncommitted visibility, rollback, partial commits and permission revocation.
Contract-state and race-enabled approval-recovery tests complement those drills.
See [local readiness evidence](../quality/local-production-readiness.md).

These are consistent logical recovery checks. They do not establish backup encryption,
retention, scheduled execution, multi-day reliability, remote notification delivery
or recovery within a particular application's downtime and data-loss targets.
