# AWS deployment qualification

EKS acceptance, workload identity, secret loading, monitoring and remote MCP
checks have passed on the tested Linux AMD64 configuration. Separate one-hour
race-enabled SQLite and PostgreSQL soaks and managed RDS PostgreSQL checks also
passed. Use the
[enterprise profile](enterprise-profile.md) for supported application boundaries
and the [validation record](../quality/enterprise-validation.md) for completed environments.

## Tested integration controls

| Area | Completed checks | Scope |
| --- | --- | --- |
| Application acceptance and recovery | 27 | Record operations, collateral-change rejection, authentication, protected mounts, restart persistence, token rotation, network isolation and graceful same-zone rescheduling |
| Workload identity | 4 | Exact-secret access, other-secret denial, unrelated-identity denial and secret rotation |
| Application secret loader | 3 | API token-file authentication, restart rotation and blocked startup when secret retrieval is denied |
| Monitoring | 5 | Restricted pods, authenticated metrics collection, invalid-credential rejection and firing/resolved webhook delivery |
| Remote MCP | 8 | Trusted TLS, approved results, exact subject/task access, invalid/expired tokens, disabled clients and identity-service outage rejection |

The tested snapshot is `461cc78`, built with Go 1.27.3. Its application image
digest is `sha256:51b19b4a2448735cc92234fd33abe1fdbd6fffa736f7c9b971f7d69660a6ddc7`.
The cluster uses EKS `1.35.9-eks-117f323` with native AMD64 workers on Amazon
Linux 2023. Monitoring delivery
uses a synthetic internal webhook. Remote MCP uses a test Keycloak issuer and
Caddy gateway reached through a local port-forward; public ingress and an
organisation's identity provider require separate acceptance.

## Database endurance and managed PostgreSQL

The race-enabled lifecycle workload completed one hour per backend, running
concurrently in separate namespaces. SQLite completed 21,100 cycles and
PostgreSQL completed 26,374. Each cycle approved and executed insertion, identity
change and deletion, while rejecting cancelled execution and replay. Both jobs
finished with exit code zero. PostgreSQL used hostname-verified TLS. Cycle counts
describe this workload, not an application throughput or availability guarantee.

RDS PostgreSQL 17.11 passed the controlled-write regression groups: committed
writes and audit, replay, stale state, revocation and expiry, competing connections,
constraint rollback, schema drift, containment, independent verification, database
permissions, unsupported triggers and explicit record operations. The fixture used
a private, encrypted Single-AZ database and hostname-verified TLS.

Additional RDS checks confirmed that a selected SQL reader role could read but not
update a test table, a logical table dump could be restored with its original value,
and a fresh client connection worked after a test session was terminated. These
checks do not establish managed snapshot/PITR restoration, automatic application
reconnection, Multi-AZ failover or a production least-privilege login configuration.

The application uses a `scratch` runtime. ECR basic OS-package scanning reported
that image format as unsupported, so it supplies no clean-scan result. A fresh
Go 1.27.3 source reachability scan reported no affected symbols or imported
packages, with one advisory in an uncalled dependency module. These results do
not replace an independent security review.

Managed SQL operations completed in a corrected fixture after an initial
operations-fixture failure. Kubernetes command expansion requires care with dollar
characters; ordinary SQL string literals avoid altering dollar-quoted values. The earlier result is preserved rather than relabelled.
An earlier infrastructure-interrupted soak remains recorded as incomplete. The
passing results above come from new full-duration executions against unchanged
product source. Test resources were removed and baseline resources preserved.

## Choose an integration path

| Application | Interface | Integration responsibility |
| --- | --- | --- |
| Script or scheduled job | CLI | Prepare the protected contract, run the business operation, verify, then inspect the exit status |
| Web application or service | Authenticated HTTP API | Call verification for a configured task and accept only `passed`; handle `failed` and `unknown` explicitly |
| MCP-compatible agent | MCP `verify_task` | Request independent verification; keep contract preparation outside the agent's write access |
| Approved SQLite or PostgreSQL writes | Controlled writer plus verifier | Validate approval before execution, then independently verify the observed result |

Start with one application, one configured data source and a synthetic record.
For example, approve a product price change from 10 to 12. A write of 12 should
verify as `passed`; a write of 13 should return `failed`; an unavailable source
should return `unknown`. A commit receipt alone is not verification success.
Follow [application integration](application-integration.md) for the calling
sequence and [language clients](language-clients.md) for client examples.

The EKS design below is a deployment option, not a requirement for using Aivact.
A Linux process or container can use the same interfaces. Each deployment option
needs its own runtime, identity, storage and recovery evidence.

## Preflight gates

Confirm a usable temporary AWS session and verify the exact account and region
before provisioning. Console sign-in and a visible credit balance do not establish
service activation or launch permissions. Check service eligibility, quotas and
an inventory of existing resources. Confirm that account lifecycle and cost-control
policies permit the planned workload duration; an automatic worker stop interrupts
a timed qualification and must not be recorded as a pass. If CloudShell reports pending verification,
resolve that condition or use a valid temporary CLI session; do not delete an
existing CloudShell environment without first preserving its contents.

## Architecture

```mermaid
flowchart LR
  Operator[Operator prepares approved contract] --> State[(Protected EBS state)]
  Agent[Application or agent] --> Control[Controlled writer]
  Control --> Database[(PostgreSQL records)]
  Agent --> Gateway[TLS gateway]
  Gateway --> Verifier[Aivact API or MCP]
  Verifier -->|read only| State
  Verifier -->|verified TLS observation| Database
  Identity[EKS Pod Identity] --> Secret[Secrets Manager]
  Secret -->|scoped credential retrieval| Verifier
  Verifier --> Decision[Application decision]
  Verifier --> Metrics[Prometheus and Alertmanager]
```

The diagram describes integration responsibilities. The Secrets Manager loader
must be explicitly installed and tested; Aivact does not automatically retrieve
AWS secrets. The application decides what to do with a verification report.
A `passed` report checks observed results against a contract; it does not grant
permission for a later write. Source permissions govern reads. The controlled
writer separately checks approval, expiry, revocation, stale state and replay.

## Deployment sequence

1. Build a pinned Linux image from the intended source revision.
2. Install the [Helm chart](../../deploy/helm/aivact/README.md) or
   [Kubernetes manifests](../../deploy/k8s/base/kustomization.yaml) into a dedicated
   namespace. Configure gp3 EBS volumes with the EBS CSI driver and Delete reclaim
   policy for temporary fixtures. Use WaitForFirstConsumer for zone placement.
3. Restrict the Kubernetes API to the operator network. Keep database endpoints
   private and allow database traffic only from the selected workload network.
4. Give each workload a dedicated service account. Bind the required AWS identity
   to that namespace and service account, granting access only to the selected
   secret ARN. An unrelated identity or secret must be denied.
5. Prepare the state directory before starting the verifier. The published container
   includes `/state/tasks`; a mounted volume replaces that layout and must be
   initialised with the runtime user as owner. Mount protected contracts read-only
   in the verifier. Keep operator and verifier ownership consistent, with private state directories and
   `fsGroupChangePolicy: OnRootMismatch` where appropriate.
6. Use hostname-verified TLS for remote PostgreSQL. For RDS, use its endpoint
   hostname and the appropriate AWS CA bundle. Plaintext exceptions for loopback
   development do not apply to a remote database.
7. Configure the [remote identity policy](remote-identity.md) for HTTP MCP. Its
   loopback listener and trusted gateway share a pod; configure the exact public
   Host and resource URL. Test issuer outages and invalid tokens as well as success.
8. Collect authenticated metrics and test both firing and resolved alerts before
   relying on notification delivery.

Example PostgreSQL connection shape, with the password supplied through a Secret:

```text
postgres://test_writer:REPLACE_PASSWORD@DB_ENDPOINT:5432/qualification?sslmode=verify-full&sslrootcert=/ca/global-bundle.pem
```

Use a separate read-only database role for observation. A test using an administrative
fixture credential does not establish production least privilege.

## Acceptance examples

| Scenario | Expected result | What it establishes |
| --- | --- | --- |
| Retail price approved from 10 to 12; actor writes 12 | `passed` | Observed change matches the prepared contract |
| Actor writes 13 or changes an unrelated selected field | `failed` | Selected collateral changes are rejected |
| Approved product creation, deletion or identity change | `passed` only for the specified record operation | Explicit record lifecycle verification |
| Database cannot be observed consistently | `unknown` | Missing evidence is not accepted as success |
| Expired, revoked or replayed controlled-write approval | Execution rejected | Approval is enforced before the controlled write |
| Different service account requests the secret | Access denied | Workload identity scope |
| Pod restarts and rereads the original contract | Original contract remains valid | Persistence across a process replacement |
| Pod moves to another worker in the same zone | Contract remains available | Same-zone RWO volume reattachment |
| Approved update violates a database uniqueness constraint | Transaction rolls back; original price remains | Failed execution does not leave a partial approved write |
| Reporting role attempts to change the catalog price | Database denies the update | SQL role permissions restrict writes independently of verification |
| A synthetic catalog table is dumped, deleted and restored | Original price of 10 is recovered | Logical table restoration, not managed snapshot/PITR recovery |
| A test database session is terminated | A new client connection succeeds | Fresh connectivity, not automatic application failover |

For runnable product examples, see [controlled writes](controlled-writes.md),
[record operations](record-operations.md) and [connector quickstarts](connector-quickstarts.md).

## Evidence and cleanup

Record source and image digests, runtime versions, exact cases, elapsed workload,
cycle counts, exit status and cleanup results. Record failures and skipped checks
separately. A local template check or image build is not an AWS test result.

Capture existing resources before provisioning. Maintain exact ownership records
for clusters, nodes, storage, database fixtures, secrets, images and IAM resources.
Delete test workloads and allow CSI volume cleanup before deleting the cluster.
Delete only test-owned resources, then compare the remaining inventory with the
baseline. Stopped instances and retained disks or backups are not complete cleanup.

## Unqualified configurations

Automatic application connection-pool recovery, availability-zone loss, multi-day
endurance and production identity-provider availability remain unqualified here.
The separate RDS PITR and provider-forced failover evidence is recorded below.
EKS availability and database options depend on the selected account and region.
An EC2-hosted Kubernetes test does not qualify EKS. SQL Server requires separate
supported-runtime evidence. These distinctions remain until the corresponding
checks execute successfully.

AWS references: [Pod Identity](https://docs.aws.amazon.com/eks/latest/userguide/pod-id-association.html),
[cluster networking](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-properties-eks-cluster-resourcesvpcconfig.html),
and [RDS Multi-AZ](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html).

## Managed RDS recovery

A separate RDS PostgreSQL 17.11 Multi-AZ fixture passed live connector,
query-selection and controlled-write race tests. It used an encrypted gp3 volume
and `db.t4g.small` instances. The source was restricted to the operator's exact
network address and connections used `sslmode=verify-full` with the regional RDS
CA. A separate Single-AZ target was restored to a selected point in time.

The [catalog recovery example](managed-database-recovery.md) passed: the forced
failover moved the primary to its other configured zone, preserved committed data
and rejected a consumed approval. PITR retained the earlier approved change and
excluded the later change. Operator invalidation revoked restored pending
authority; both old approvals were then rejected without changing business data.

The original macOS client continued resolving the old endpoint address after
failover. Independent resolvers returned the replacement address. The remaining
checks used a Linux ARM64 client with an explicit resolver and the same runtime
source, preserving TLS hostname verification. Integration tests ran from macOS;
post-failover and restore assertions ran from Linux. Source and test hashes
remained unchanged across that handoff.

This qualifies a fresh connection after correcting resolver state. It does not
qualify automatic DNS-cache refresh, connection-pool recovery, whole-zone outage
tolerance or a production availability target. Include endpoint DNS TTL handling
and uncertain transaction outcome reconciliation in application acceptance.
Do not retry an ambiguous write solely because a new connection succeeds.

Both recovery databases were deleted. The final inventory contained no owned
manual snapshots or retained automated backups, and the fixture network stack
was deleted. Unrelated resources were preserved.
