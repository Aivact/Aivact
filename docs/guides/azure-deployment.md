# Deploy Aivact on Azure Linux

Aivact can run as a Linux process or container on an Azure virtual machine. Start
with one application, one configured source and a protected contract directory.
Use the [Linux deployment profile](linux-production-profile.md) and
[application integration guide](application-integration.md) for the supported
SQLite and PostgreSQL calling sequence.

## Architecture

```mermaid
flowchart LR
  Operator[Preparation operator] --> Contract[(Protected contract state)]
  App[Application or agent] --> Writer[Controlled writer]
  Writer --> Source[(SQLite or PostgreSQL)]
  App --> Gateway[Authenticated TLS endpoint]
  Gateway --> Verifier[Aivact verifier on Azure Linux]
  Contract --> Verifier
  Source --> Verifier
  Verifier --> Result{Observed result}
  Result -->|passed| Continue[Continue downstream workflow]
  Result -->|failed or unknown| Stop[Stop and investigate]
```

The operator approves the intended change before execution. The controlled writer
checks approval validity before writing. Verification then compares observed data
with the protected contract. A verification result is not permission to perform a
new write. Read permissions remain the responsibility of the source system.

## Configure the deployment

1. Use a supported Linux image and a build matching the VM architecture. Pin the
   application image by digest and retain its source revision.
2. Separate preparation, execution and verification identities. Keep configuration,
   contracts and credentials outside the acting application's write permissions.
3. Mount source data and contract state read-only for the verifier. Grant writes
   only to the specific operator or controlled execution process that needs them.
4. Keep the verifier listener private. Use authenticated HTTPS for remote clients;
   do not expose an unauthenticated listener or a database port to the internet.
5. For remote PostgreSQL, verify both the issuing CA and server hostname. A local
   loopback fixture with trust authentication does not validate that deployment.
6. Configure log retention, process restart, backup and restoration for the chosen
   source and contract storage. Recheck the original contract after a restart.

See [deployment configuration](deployment.md), [remote identity](remote-identity.md)
and [production controls](production-controls.md) for configuration and trust boundaries.

## Validate with a product catalogue

Approve changing a synthetic product price from `10` to `12`, preserving every
other selected field and record. Prepare the contract before changing the source.

| Observation | Expected verdict | Integration response |
| --- | --- | --- |
| Price remains `10` | `failed` | The approved result has not occurred |
| Price becomes `12`, other selected data unchanged | `passed` | Continue the dependent workflow |
| Price becomes `13` or another selected record changes | `failed` | Stop and investigate |
| Source cannot be read or evidence is incomplete | `unknown` | Stop; retry only under an explicit recovery policy |

For controlled writes, also exercise expired and revoked approvals, stale state,
replay rejection and rollback after a database constraint failure. Use explicit
record contracts to approve creation, deletion and identity changes. Confirm the
complete selected result through independent verification after execution.

## AKS integration

Use the repository's [Kubernetes base](../../deploy/k8s/base) as the application
starting point. Replace its deliberately invalid image reference with a reviewed
registry digest. Configure the selected source and recipe, then prepare the
contract using the separate operator identity before exposing verification to the
acting application.

1. Use an overlay to select the Azure Disk CSI storage class for source and
   contract claims. Keep the verifier's mounts read-only and retain the non-root
   security context, dropped capabilities and read-only root filesystem.
2. Keep the service internal. Permit only the application clients that need it,
   and test both permitted and denied traffic with the installed network-policy
   engine. Discover the actual policy-controller namespace rather than assuming
   it is `kube-system`.
3. Use an authenticated TLS gateway for remote HTTP or MCP clients. Bind MCP
   access to the expected issuer, audience, subject and task. Treat an unavailable
   identity service as a rejection, not anonymous access.
4. When using Key Vault, bind a dedicated service account to a scoped workload
   identity. Retrieve only the required secret into a protected token file and
   set `AIVACT_API_TOKEN_FILE` to that file. Aivact consumes the file; the loader
   owns the Azure-specific retrieval. Do not grant the verifier broad vault access.
5. Replace the API process after rotating its token file. Check that the new token
   works and the retired token is rejected. If initial retrieval fails, prevent
   API startup instead of substituting an empty or default credential.
6. Verify the same prepared task after restarting a pod and after a deliberate
   same-zone move to another worker. ReadWriteOnce disk reattachment does not
   establish zone-loss recovery or simultaneous multi-writer support.

For managed PostgreSQL, use `sslmode=verify-full` with a trusted root bundle and
the service's DNS hostname. Restrict network access to the deployment's required
addresses and use a dedicated source-reader identity. Controlled execution requires
its own explicitly scoped writer permissions. A logical table restore and a fresh
connection after a disconnect are different checks from managed point-in-time
recovery and automatic application reconnection.

These configuration steps describe the integration contract. Completed provider
checks are listed below; an integration example alone is not qualification evidence.

## Integration scenarios

| Scenario | Application action | Required control and expected result |
| --- | --- | --- |
| Retail price update | Request an approved price change | Protect the original contract; verify `passed` only when the selected result matches exactly |
| Supplier record lifecycle | Create a supplier, change its key, or delete an obsolete record | Approve each operation explicitly; preserve all other selected records |
| API authentication | Call the verification endpoint | Reject missing or incorrect credentials; do not expose the listener without authentication |
| API restart | Replace or restart the verifier process | Reuse the protected persistent contract rather than approving a new baseline |
| Token rotation | Replace the token and restart the API | Reject the old token and accept the replacement; existing contracts remain unchanged |
| Restricted observer | Run the verifier under a separate identity | Source and contract mounts are read-only; preparation through the verifier mount must fail |
| Managed secret loading | Fetch a token using the workload identity | Grant access to only the required vault secret; fail closed if retrieval is denied or unavailable |
| Remote database connection | Observe a managed PostgreSQL source | Verify the server hostname and trusted CA, and use a dedicated reader role |

These scenarios use synthetic records and explicit configuration. The managed
secret and PostgreSQL checks below establish the selected Azure integration,
not every possible deployment of those services. A source read itself does not imply permission to
change a record. Source access controls must reject unauthorised reads independently
of Aivact's verification result.

## Qualification boundary

The Ubuntu AMD64 VM completed the PostgreSQL 17-backed race suite with 300
passing tests/subtests and no failures. Separate five-minute controlled-write
workloads passed 1,255 SQLite cycles and 2,237 PostgreSQL cycles. Each cycle
exercised insertion, identity change and deletion, plus cancellation and replay
rejection. The focused PostgreSQL 14 suite passed 57 tests/subtests with no
failures. All VM-stage test containers and cloud test resources were removed; the final
resource and resource-group inventories matched the original baseline.
This VM result alone does not qualify managed Azure services, multi-zone recovery
or production capacity. Managed integration results are recorded separately below.

The tested revision is `017de9fd0c674ba00877c42680fc9362ee7ead91`, using Go
1.27.3, PostgreSQL 17.11 and 14.24, Ubuntu 24.04 and Docker 29.1.3 on Linux AMD64.
The qualification image ID is
`sha256:c258dadfd5301af4d061756cda92123456020a51e1bb5179ae3781ce823b7cf9`.
This is a test image, not a published runtime image.

Five live connector tests for MongoDB, MySQL and SQL Server were skipped. The
full suite also skipped its opt-in soak, which was executed separately as recorded
above. These results do not qualify those other connectors on Azure. The isolated
PostgreSQL fixture used local loopback transport, not remote hostname-verified TLS.
Five minutes per backend establishes a bounded lifecycle result, not long-duration
endurance or a throughput guarantee.

Retain the exact runtime versions, test exits, skipped integrations and cleanup
evidence. Remove only resources recorded as belonging to the test. Check for
provider-created resources outside the test group, such as a regional Network
Watcher, and establish ownership before removing them.

## Managed integration results

The AKS application fixture passed all 27 checks with no skipped cases on
Kubernetes 1.36.4 and two Linux AMD64 workers. The checks cover authentication,
read-only verifier mounts, exact and collateral changes, explicit record creation,
deletion and identity changes, restart persistence, token rotation, actual allowed
and denied Calico traffic, and graceful same-zone disk rescheduling.

The workload-identity fixture passed five checks: permitted secret retrieval,
denial for a different secret, API authentication from a loaded token file,
rotation followed by rejection of the retired token, and prevention of API startup
when the required secret is disabled. These are integration checks of the loader,
Azure permissions and Aivact's token-file interface, not a claim that Aivact itself
manages vault permissions.

The monitoring fixture passed five checks: restricted monitoring pods,
authenticated metrics collection, rejection of an incorrect scrape credential,
and firing and resolved notifications to a synthetic internal webhook. External
notification delivery and production alert routing require separate validation.

Remote MCP passed eight checks through a trusted TLS gateway: an authorised
pending change reports `failed`, the approved result reports `passed`, another
subject and an unapproved task are denied, invalid and expired tokens are
rejected, disabling the client rejects its token, and an introspection outage
fails closed. The fixture used Keycloak 26.8.0 and Caddy 2.11.7 with an isolated
local port forward. It does not establish public ingress, customer identity-provider
compatibility or production identity-provider availability.

Azure Database for PostgreSQL 17.11 passed four check groups using a Burstable
B1ms server and a firewall restricted to the workers' exact outbound address.
The race-enabled controlled-write suite passed 21 tests/subtests with no skips,
including replay, stale state, revocation and expiry, competing connections,
constraint rollback, schema drift, containment, explicit record operations and
independent verification. Connections verified the CA and database hostname.
A separate reader could read the approved table but could not update it. A logical
table backup restored the expected value, and a fresh connection succeeded after
the test session was terminated. This does not establish managed point-in-time
restore, high-availability failover or automatic application reconnection.

Azure SQL Basic passed two check groups. The unchanged snapshot connector read
the synthetic record over verified TLS and preserved the decimal value
`9007199254740993.1200` in three fresh pods. The contained reader was denied both
an update to the source and a read of an unrelated table.

**SQL startup requirement:** two immediate observations timed out while opening
the initial TCP connection. A bounded endpoint-readiness init container preceded
the successful runs. Keep Aivact's five-second observation timeout and certificate
verification; gate startup on database availability and handle unavailable evidence
as `unknown`. Readiness is a deployment prerequisite, not permission to write or
a guarantee of later availability. This result qualifies the selected Azure SQL
snapshot-reader configuration, not a native SQL Server host, controlled SQL Server
writes, managed restore or all SQL Server data types.

The managed application image was built from the same product revision above:
`sha256:51b19b4a2448735cc92234fd33abe1fdbd6fffa736f7c9b971f7d69660a6ddc7`.
The controlled-write test image was
`sha256:436fd305175b575bec51acebceb5af542d170cce9eb1d9de4a8d9486cdf56a25`;
the SQL connector test image was
`sha256:fad2156b81e10ff924892b0f25f47b14e2fcea47a3e214da9683a402fe8598ce`.
These identify the tested artifacts; they are not public registry download links.

The managed results alone do not establish a standalone VM service profile. The subsequent native VM checks below supersede the earlier attempt that stopped before testing because restricted SSH was unavailable. Multi-zone outage, long-duration capacity and independent security review remain separate qualification work.

All owned managed test resources were removed after qualification, including
namespaces, volumes, databases, registry, cluster, managed node group and the
synthetic vault. Vault purge was verified. Final resource and resource-group
inventories matched the original baseline, with no missing or additional resources.

## Recovery acceptance example

Use a synthetic product with price `10.00` and revision `0`. Approve a change to
`12.00`, then record a database recovery point before execution. Execute the
approval once and confirm price `12.00`, revision `1`, and a consumed approval.
A second execution must be rejected.

For a managed failover drill, retain the same endpoint and perform the provider's
supported failover operation. After connectivity returns, check the business row,
approval state and execution events together. Reject reuse of the consumed
approval. A successful fresh connection does not establish that an application
with an existing connection will reconnect automatically; test that integration
separately. Record the failover mode and zones rather than describing every
failover as a zone outage.

For point-in-time recovery, restore into a separate isolated server. At the
pre-execution recovery point, the expected price is `10.00` and revision is `0`.
The old approval may also be restored as pending. Keep the execution endpoint
closed, invalidate pending approvals with the trusted operator's
`aivact-control invalidate` command, and reconcile the restored records against
execution evidence retained outside that backup. Confirm the old approval cannot
execute and the record remains unchanged. Prepare a new approval only after
reconciliation; independently verify any subsequent business change before
acceptance.

Restoring a database does not undo external payments, messages or other effects.
Reconcile those systems separately. The recovery example defines acceptance
criteria; passing evidence must identify the particular deployment and test run.

## Native VM service and SQL Server checks

Revision `710399d` passed a native Linux AMD64 deployment fixture on Ubuntu 24.04.
All four commands built and started. A non-root systemd verification service used
protected contracts and a loopback listener, with `ProtectSystem=strict` and
`NoNewPrivileges=true`. The state directory retained owner-only permissions;
group-accessible state is correctly rejected during preparation.

After a provider-initiated VM restart, a changed Linux boot ID confirmed a new
operating-system boot. The service started automatically and returned a fresh
`passed / 0` verdict. A separate actor could not read its token or write its state.
A previously executed SQLite approval was rejected on replay, and its business
record retained exactly one revision increment. This qualifies the tested planned
restart; it does not simulate abrupt power loss or establish Windows reboot behavior.

The same native host passed the [SQL Server connector fixture](sqlserver.md),
including its live Go test, exact decimal comparisons, record operations and
verified TLS failure handling. The SQL Server container was removed after testing.

## Managed PostgreSQL recovery evidence

PostgreSQL 17 on the selected zone-redundant General Purpose configuration passed
one provider-forced failover. A fresh connection observed the committed record and
revision, and execution rejected the consumed approval. The provider operation
completed in approximately 364 seconds; this measures the control-plane operation,
not application downtime. Automatic reconnection of an existing application session
and a whole-zone outage were not tested.

A separate point-in-time restore recovered a second product to its pre-execution
price and revision while preserving the first product's earlier committed change.
The restored pending approval was invalidated before execution; reuse was rejected
and the restored row remained unchanged. The earlier consumed approval also remained
non-replayable. The fixture used hostname-verified TLS and firewall rules restricted
to its operator address.

Wait for the first advertised backup before choosing a recovery marker. In this
fixture, the first candidate marker preceded that interval and was not restorable;
a fresh marker on the same server was used for the successful drill. Record the
actual target time and reconcile both business records and approval state. These
results qualify the selected Azure configuration and do not qualify another
provider's restore or failover implementation.

Cleanup of the native VM and managed recovery stages was verified against the
original subscription inventory. The test VMs, disks, private transfer storage,
networking, source/restore databases and automatically created regional Network
Watcher were removed. Final resource and resource-group inventories were empty.
