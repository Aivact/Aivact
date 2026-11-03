# Managed PostgreSQL recovery

A database restore can recover an old approval as well as an old business record.
Keep the restored database isolated until its data and authority have been reconciled.
A successful provider restore is only one step in restoring the application safely.

## Example: restoring a product catalog

An operator approves two price changes. The first changes product P001 from 10 to
12. The second changes P002 from 20 to 22. Each approval is tied to the selected
record, its original revision and the exact permitted change.

| Stage | P001 | P002 | Required behaviour |
| --- | --- | --- | --- |
| First approved write committed | 12 | 20 | Reusing the first approval is rejected |
| Recovery point recorded; second approval pending | 12 | 20 | This is the intended restore state |
| Second approved write committed | 12 | 22 | Reusing the second approval is rejected |
| Provider failover completes | 12 | 22 | Fresh connection observes the committed state; replay stays rejected |
| Separate database restored to the recovery point | 12 | 20 | Earlier change retained; later change rolled back |
| Restored authority invalidated | 12 | 20 | Both old approvals are rejected; no business values change |

Aivact does not initiate provider backups or decide the recovery point. The operator
uses the provider's recovery service. Aivact enforces the approval state in the
selected database and independently verifies records against prepared contracts.

## Recovery procedure

1. Stop actor traffic to the recovery target. Restore to a separate database and
   keep it outside production routing.
2. Confirm the provider, database version, recovery timestamp and expected records.
   A logical table dump is not evidence of provider point-in-time recovery.
3. Review external effects that a database restore cannot reverse, such as payments,
   messages or shipments. Reconcile these with their authoritative systems.
4. Invalidate pending controlled-write approvals in the restored database using an
   operator credential. Supply the connection string through the environment:

   ```sh
   aivact-control --backend postgres --dsn-env RECOVERY_DSN invalidate
   ```

5. Confirm that earlier consumed approvals and newly invalidated pending approvals
   are rejected. Check that rejected execution leaves business records unchanged.
6. Reconcile verification contracts with the chosen recovery state. Do not accept
   a stale report as evidence of the restored database's current state. An unavailable
   or ambiguous observation must remain `unknown`.
7. Prepare fresh approvals for any intended work still outstanding. Verify the new
   results before releasing downstream activity, then reopen application routing.

Use a separate read-only role for verification. Operator credentials that can
prepare or revoke approvals must not be available to the actor. Keep the original
source isolated during validation to prevent two active writers.

## Connection and failover boundaries

For RDS and Azure PostgreSQL, use the database endpoint and a trusted CA with
`sslmode=verify-full`. For Cloud SQL, an authenticated Cloud SQL Auth Proxy may
provide the encrypted remote connection. Bind its local listener to a literal
loopback address. If using a plaintext loopback PostgreSQL connection, explicitly
permit that local hop; never extend the exception to a remote hostname.

A fresh successful connection after provider failover does not establish automatic
recovery by an application's existing connection pool. Qualify endpoint DNS refresh as well as new connections: a stale resolver can
continue directing traffic to the old primary. Test retry limits, transaction
outcome reconciliation and duplicate prevention in the actual application. Do not
blindly retry a write whose commit outcome is unknown. A provider-triggered failover
also does not establish survival of an entire zone or region outage.

Keep the controlled writer close to its database. Controlled-write transactions have
a bounded five-second execution context; a distant client can exhaust that window
across several database round trips. Treat a storage timeout as an outcome requiring
reconciliation, not permission to retry the write blindly. Qualify the actual network
path and workload before deployment.

Record provider operation time separately from measured application unavailability.
Publish only the topology, source revision and scenarios actually exercised.

## Test cleanup

Record exact ownership before provisioning. Remove the restored database, source
fixture, retained backups or snapshots, and fixture-only network resources. Verify
the resulting inventory against the baseline. A stopped instance or an unused
backup is not complete cleanup. Preserve unrelated workloads and recovery assets.

See the provider-specific evidence in the [AWS guide](aws-deployment.md),
[Google Cloud guide](google-cloud-pilot.md) and [Azure guide](azure-deployment.md).
