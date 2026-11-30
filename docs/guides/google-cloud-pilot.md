# Deploy Aivact on Google Kubernetes Engine

Deploy a single-replica verifier with persistent state, restricted source access and an internal HTTP service. This guide uses the validated GKE configuration below.

## Deployment requirements

- Google Cloud CLI, Docker, kubectl and the GKE authentication plugin.
- A private registry image matching the node architecture, pinned by digest.
- A node service account with GKE node permissions and registry read access.
- NetworkPolicy enforcement and persistent storage supporting the required file permissions.

## Check the Linux runtime first

Cloud Shell provides a Linux development environment for preliminary checks. Use an ephemeral session, transfer a reviewed source archive without credentials or private records, and verify its checksum before extraction. Run from the source directory:

```sh
export GOTOOLCHAIN=go1.27.4
go test -race -count=1 -timeout=15m ./...
go vet ./...
go mod verify
```

The portable suite skips external database tests when their connection settings are absent. For an isolated PostgreSQL check, put the installed PostgreSQL `bin` directory on `PATH` and run:

```sh
go run ./tools/test-postgres -race -count=1 -timeout=10m ./internal/connectors ./pkg/controlledwrite
```

The runner starts a temporary loopback-only database and removes it after testing. Export logs and exit codes before ending the session, and remove the transferred source and test artifacts. These commands do not provision Google Cloud services. A passing Cloud Shell run establishes Linux runtime evidence; complete the GKE checks below to validate cluster storage, networking and workload configuration.

## Deploy

1. Enable the Kubernetes Engine, Compute Engine and Artifact Registry APIs in the target project.
2. Configure the VPC, subnet, private registry and node service account. Scope permissions to the deployment.
3. Build and publish the Linux image for the target architecture. Record the source revision and image digest.
4. Provision the GKE cluster. The validated configuration uses a zonal Standard cluster, two amd64 `e2-standard-2` nodes, 20 GiB standard boot disks and Calico NetworkPolicy.
5. Render `deploy/k8s/base`. Set the image digest, create the API token Secret and provision the source and state volumes. Mount state writable only for the preparation operator; mount sources and state read-only for the verifier.
6. Configure the source and approved operations. Prepare the contract with `aivact` before the acting application changes the source.
7. Confirm service connectivity and run the acceptance checks below before admitting production workloads.

Use explicit project, location and Kubernetes context parameters:

```sh
gcloud container clusters get-credentials CLUSTER --project=PROJECT --zone=ZONE
kubectl --context=CONTEXT -n NAMESPACE rollout status deployment/aivact
kubectl --context=CONTEXT -n NAMESPACE get endpointslices -l kubernetes.io/service-name=aivact
kubectl --context=CONTEXT -n NAMESPACE get pods,pvc,networkpolicy
```

Service routing can converge after pod readiness. Use bounded connection retries during startup; keep HTTP errors and verification verdicts distinct from connection failures.

See [deployment configuration](deployment.md) for manifests and service settings, and the [enterprise profile](enterprise-profile.md) for access control, recovery and operational requirements. Remote client connections require a trusted TLS gateway.

## Validate the workflow

Start with synthetic records. Approve a product price change, then verify each outcome:

| Scenario | Expected result | Status code |
| --- | --- | --- |
| Approved change has not occurred | `failed` | 1 |
| Approved change completed within scope | `passed` | 0 |
| Unapproved change detected | `failed` | 1 |
| Observation unavailable or incomplete | `unknown` | 2 |

For insertion, deletion and identity changes, prepare an explicit record contract and confirm that only the complete approved result passes.

Also verify that:

- Unauthenticated requests are rejected.
- Source and state mounts reject verifier writes.
- Prepared state survives an API pod restart.
- Token rotation accepts the replacement token and rejects the retired token after restart.
- NetworkPolicy admits authorized clients and blocks unauthorized clients and disallowed egress.

Retain the image digest, configuration, test outcomes and recovery procedure with the deployment record. Source permissions and audit logs remain necessary to control and investigate reads.

## Validated configuration

**26 acceptance checks passed** on GKE `1.35.8-gke.1225000` with Calico, amd64 nodes and `standard-rwo` persistent disks. Product revision: `717a0a8d691c0620923d79fbb814601ab24bf338`.

The acceptance suite was also repeated with the Go 1.27.2 build: **26 passed, zero failed and zero skipped**, on the same GKE version. The application image digest was `sha256:9d6837c6a65c16fc698bf2ee680ee086fed688c9b25286c6b2b96d0bead56e4b`. The runtime source matched the Linux Cloud Shell test inputs.

The RWO workflow placed the operator, actor and verifier on one node. Validation covered contract preparation, approved and collateral changes, record operations, authentication, read-only mounts, pod restart persistence, token rotation and network restrictions. Startup connections required bounded transport retries.

A subsequent integration run passed 29 baseline and recovery checks, five Google workload identity/secret checks, three application secret-loader checks, five monitoring checks and eight remote MCP checks. A fresh-volume repeat of the MCP fixture also passed all eight checks.

| Integration | Verified result | Boundary |
| --- | --- | --- |
| Node rescheduling | Original contract remains usable after a graceful drain and same-zone RWO reattachment; approved state passes and collateral changes fail | Two nodes in one zone; no abrupt node failure or zone outage |
| Google identity | Intended workload can access its secret; another identity and an unrelated secret are denied; new version is readable and disabled version rejected | Per-secret Google API permissions; application loading is covered separately below |
| Application secrets | Init loader writes a protected token file; restart accepts the replacement and rejects the retired token; a disabled secret prevents startup | Tested init-loader pattern; no automatic hot reload or general secret-controller qualification |
| Monitoring | Authenticated scrape, invalid-credential rejection and firing/resolved delivery through Prometheus and Alertmanager | Synthetic in-cluster webhook; no external notification provider |
| Remote MCP | Approved verification through trusted TLS; exact subject/task authorization; invalid, expired and disabled-client tokens rejected; introspection outage denies access | Keycloak and Caddy test fixtures; internal service reached through port-forward; no public ingress or production identity-provider HA |

The remote MCP fixture used Keycloak 26.8.0 and Caddy 2.11.7. Monitoring used Prometheus 3.2.1 and Alertmanager 0.28.1. These identify tested versions, not a recommendation to deploy a historical version without a current security review.

The race-enabled controlled-write workload passed separate one-hour stages: SQLite completed 16,694 insert/rename/delete cycles and PostgreSQL 17.11 completed 20,692. Each cycle checked cancellation and replay rejection. PostgreSQL used hostname-verified TLS with an explicit CA; the observed session used TLS 1.3. The initial PostgreSQL fixture was rejected for a non-loopback plaintext connection before its workload began; the corrected TLS stage passed. This is evidence from separate backend executions, not a continuously passing two-hour combined job.

Abrupt node or zone failure, multi-day endurance, public ingress and production identity-provider availability remain outside this qualification. Cloud SQL has separate managed-database evidence below. Validate integrations beyond this scope before including them in a supported deployment.

## Qualify additional integrations

Use these scenarios to qualify a deployment. Completed Kubernetes scope is listed above; the separate Cloud SQL qualification is described below. Run with synthetic data and record the deployed versions, image digests, elapsed time and evidence for each outcome.

| Integration | Example and acceptance criteria |
| --- | --- |
| Node recovery | Approve a catalog price change from `10` to `12`. Drain the hosting node, confirm the verifier moves to another node and the persistent volume reattaches, then verify the same contract. Repeat a collateral change and confirm `failed`. Record interruption and recovery time. A graceful drain establishes rescheduling evidence; it does not establish sudden node loss or zone recovery. |
| Workload Identity and secrets | Give the verifier's Kubernetes service account access to one synthetic Secret Manager secret. Confirm that access succeeds, a different service account is denied, and an unrelated secret is inaccessible. Rotate the secret and verify the documented reload procedure. Use no service account key files. |
| Remote MCP authorization | Give a machine client permission to verify one catalog task. Confirm that the permitted task is accessible while another task, an expired token and a revoked token are rejected. Interrupt introspection and confirm access is denied. Use trusted TLS and the [remote identity configuration](remote-identity.md). |
| Monitoring and alerts | Scrape authenticated metrics with Prometheus. Trigger a synthetic alert, record its arrival at a test webhook through Alertmanager, then restore health and record the resolved notification. Confirm that invalid scrape credentials are rejected. See [observability](observability.md). |
| Sustained workload | Run approved insertion, identity change and deletion cycles for a defined one-hour window per backend, including cancellation and replay rejection. Record cycle counts, errors and resource use. Missing completion or missing evidence is not a pass. |
| Cloud SQL recovery | Prepare an approved inventory update against Cloud SQL PostgreSQL, then initiate a planned HA failover. During unavailable observations, require `unknown` or an explicit transport error, never an inferred pass. After reconnection, verify the approved state and reject collateral changes. Exercise controlled-write replay checks separately. |

Google Workload Identity authorizes access to Google APIs. It does not replace the OAuth introspection and task policy required by remote MCP. Cloud SQL authentication and database grants also need separate configuration; a successful Google API call does not establish database access.

Use a regional HA database for the Cloud SQL failover scenario. Record its topology and database version. A planned database failover does not establish recovery from regional loss. Each one-hour backend run establishes evidence for that duration and workload only.

For the catalog example, the acting application changes the record after approval. Independent verification reads the resulting source state. Its `passed` result allows the caller to continue a downstream step; it does not itself grant general permission to write or read the database.

## Integration examples

### Google workload identity and secret access

Use a dedicated Kubernetes service account for each workload. Enable Workload Identity Federation on the cluster and its node pool, then bind Secret Manager access to the specific workload principal and secret. Replace the uppercase placeholders:

```sh
kubectl --context=CONTEXT -n NAMESPACE create serviceaccount verifier

gcloud secrets add-iam-policy-binding SECRET \
  --project=PROJECT \
  --role=roles/secretmanager.secretAccessor \
  --member="principal://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/PROJECT.svc.id.goog/subject/ns/NAMESPACE/sa/verifier"
```

Set `serviceAccountName: verifier` in the pod specification. Use the GKE metadata server through a supported Google authentication library to obtain credentials. Do not distribute service account keys.

This configures Google API access. Aivact does not automatically retrieve Secret Manager values. The tested integration uses an init loader with the pod's workload identity to fetch the selected secret version, write a mode `0600` file owned by the verifier UID, and exit successfully before the application starts. Failed retrieval prevents startup. The token volume is memory-backed and mounted read-only in the application container:

```yaml
# Relevant fields in the pod specification; configure the init loader separately.
volumes:
  - name: api-token
    emptyDir:
      medium: Memory
containers:
  - name: api
    # Set the application image, command and other mounts for your deployment.
    env:
      - name: AIVACT_API_TOKEN_FILE
        value: /run/secrets/aivact/api-token
    volumeMounts:
      - name: api-token
        mountPath: /run/secrets/aivact
        readOnly: true
```

Mount that volume writable only in the init loader. Do not print secret values or metadata-server access tokens. Use bounded retrieval retries and trusted HTTPS to Secret Manager.

For rotation, add the replacement secret version, restart the deployment so the loader fetches it, and verify that the new token succeeds while the retired token is rejected. Aivact loads its API token at startup; this pattern does not hot-reload it. If the selected version is disabled, the tested loader leaves the application unstarted rather than substituting a cached credential. Other secret controllers and reload mechanisms require their own acceptance tests.

### Remote verification of a catalog update

Prepare a contract for the approved catalog change. Configure an exact subject-to-task policy using the [remote MCP example](remote-identity.md). Run the TLS gateway beside the MCP process in the same pod; the gateway forwards to the loopback MCP listener. Set the gateway Host and policy resource URL consistently. Keep the configured identity issuer reachable over trusted TLS from the verifier. Preserve owner-only state permissions across volume attachment: use `fsGroupChangePolicy: OnRootMismatch` with a consistent operator/verifier UID and GID. Confirm the prepared tasks directory remains mode `0700`; do not relax the verifier's permission check to accommodate a widened mount.

The client obtains an access token and calls `verify_task` with the prepared task ID. Before the change, verification returns `failed`. After the acting application completes the approved change, it returns `passed`. An unrelated subject receives a tool error, and unavailable introspection denies access. These authorization errors are distinct from business verification verdicts.

### Operational monitoring

Use the authenticated [Prometheus configuration](observability.md) to scrape the verifier. Route a synthetic alert through Alertmanager to a test webhook and retain both firing and resolved notifications. Set explicit CPU and memory requests for the collector and receiver so scheduling reflects their intended footprint. Account for the cluster DNS path in restrictive egress policies. Then configure the intended operational receiver and test its delivery separately. An in-cluster webhook check does not establish email, paging or external network delivery.

### Controlled-write PostgreSQL workload

Remote controlled-write connections require hostname-verified TLS. For a synthetic PostgreSQL fixture, mount its CA certificate into the test container and use `sslmode=verify-full` with `sslrootcert`. The certificate must match the database hostname. Plaintext is supported only for an explicitly permitted literal loopback address; a Kubernetes Service name is not loopback.

Set `AIVACT_TEST_POSTGRES_DSN` through a protected Secret. From a Linux test image containing the source and supported Go toolchain, first run a short connection and lifecycle check:

```sh
AIVACT_CONTROL_SOAK_SECONDS=10 go test -race -count=1 \
  -run '^TestControlledSoak$/postgres$' -timeout=2m ./pkg/controlledwrite
```

After that passes, run the timed stage:

```sh
AIVACT_CONTROL_SOAK_SECONDS=3600 go test -race -count=1 -v \
  -run '^TestControlledSoak$/postgres$' -timeout=65m ./pkg/controlledwrite
```

Use a dedicated test database: the suite creates control tables and synthetic business records. Retain the completed cycle count, subtest result and process exit code. A skipped database stage or a connection rejection does not qualify the workload. These checks exercise the controlled-write implementation in the test container; they do not establish HTTP throughput, Cloud SQL integration or database failover.

## Retire a deployment

Preserve required evidence according to the retention policy. Remove deployment-owned workloads, volumes and registry artifacts, then check for unused disks, addresses and forwarding rules. Delete a cluster only when no other workload depends on it.

## Managed Cloud SQL recovery

A separate regional Cloud SQL PostgreSQL 17.11 deployment passed the live
connector, query-selection and controlled-write race tests, including explicit
record operations and database permission boundaries. The tested database used
Enterprise edition, two vCPUs, 7.5 GiB memory and an encrypted SSD. The client
connected through Cloud SQL Auth Proxy v2.26.3 using authenticated TLS, with its
local listener restricted to loopback. These checks qualify that client path,
not GKE-to-Cloud-SQL workload identity or connection pooling.

The [catalog recovery example](managed-database-recovery.md) passed a forced
regional HA failover and an actual point-in-time clone. The restored database
retained the earlier approved price change and excluded the later change.
Invalidating restored pending authority rejected both old approvals without
changing the recovered business records. Integration used source revision
`4064297`; continuation used unchanged runtime and test source.

Wait until the selected timestamp lies inside the provider's recovery window.
If the CLI stops waiting while its operation remains active, inspect and continue
that operation; do not create a duplicate restore or assume failure. Wait for
operations to finish before deletion. The fixture administrator login was rotated
before checking the restored database; business records and approval state were
not replaced.

Keep the controlled writer near the database. A long-distance client exceeded the
bounded transaction timeout in an earlier attempt. The subsequent regional path
passed without weakening that timeout. Permission-test operators explicitly
received membership in their synthetic test roles; production role design still
requires application-specific qualification.

This establishes provider-forced failover followed by a fresh connection and a
bounded PITR scenario. It does not establish automatic pool reconnection,
whole-zone or regional outage tolerance, production capacity or independent
security review.

The recovery source and clone were deleted. The isolated test project had no SQL
instances remaining, its billing link was removed, and project deletion was
requested. Existing projects were not changed.
