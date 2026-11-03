# Docker, Kubernetes and cloud deployment

Deployment files are a single-tenant alpha foundation. Local Docker and Minikube pilots
exercise synthetic workloads; they do not certify arbitrary storage, cloud platforms or
enterprise isolation. Use the recorded validation scope and reproduce the checks on your
chosen deployment before accepting real work.

## Service process

Build/install the Go commands, prepare contracts using the operator CLI, and run `aivact-api`.
Set `AIVACT_CONFIG` and exactly one of `AIVACT_API_TOKEN_FILE` or `AIVACT_API_TOKEN`.
The token must contain 32 to 512 printable non-space ASCII characters; generate a random one.
Mount it as a secret rather than embedding it in images/configuration. Rotation currently
requires a restart. The default bind is loopback port 8080; containers bind all interfaces
inside their network namespace. Remote traffic must use a trusted TLS proxy/service mesh.

`AIVACT_MAX_CONCURRENT` is 1 to 8 (default 2). Extra verification calls return 503 with
Retry-After. This is a concurrency bound, not rate limiting. Configure request/header/connection
limits, authentication policy and throttling at the gateway. Access logs are disabled by
default; metadata-only verification events and authenticated metrics exclude values and IDs.
Health readiness checks local directories, not connectivity or correctness of every source.

## Docker

From the repository root, run `docker build -f deploy/docker/Dockerfile -t aivact:local .`
after the Go test and publication checks. The Dockerfile lives beside the Compose file;
the build context remains the repository root. It pins Go 1.27.3's builder image digest and builds all four commands with
CGO disabled. The scratch runtime contains the commands, CA certificates and license
inventory, runs as UID/GID 10001, and has no Python interpreter or shell. `.dockerignore`
allows only the required Go source, module files, schemas and legal documentation/tooling.
The build context excludes credentials, runtime state and generated reports.
Refresh the pinned builder deliberately and scan the resulting image. The service's
`--healthcheck URL` helper supports the Compose probe without an extra runtime utility.

`deploy/docker/compose.yaml` provides an operator preparation profile and an API service.
The API mounts sources, state, config and token read-only; only the operator can write state.
Before running, set absolute `AIVACT_SOURCE_DIR` and `AIVACT_API_TOKEN_PATH`. Compose
defaults to a project-scoped `aivact-state` named volume. The image initializes a new
volume with `tasks/` owned by UID/GID 10001 and mode 0700, allowing the non-root operator
to prepare contracts without a privileged initializer. Existing volumes are not repaired
automatically. Set an absolute `AIVACT_STATE_DIR` only to explicitly select a bind mount;
provision its ownership and permissions yourself. Review `config.example.json` and seed synthetic
`products.csv` first. Preparation and verification must use identical `/data` and `/state`
paths because contracts bind the source root.

```sh
docker compose -f deploy/docker/compose.yaml config --quiet
docker compose -f deploy/docker/compose.yaml --profile operator run --rm prepare
docker compose -f deploy/docker/compose.yaml up api
```

Capture the task ID from preparation, let the actor change the source, then verify through
the API. Preparation requires no service token. The API refuses to start before its state
directory exists. Bind ports remain loopback in this example.

The local Docker Desktop pilot found that host-shared bind mounts did not provide the
same cross-UID permission enforcement as a Linux filesystem; host-side updates also
produced transient unreadable observations. The verifier returned unknown rather than
accepting ambiguous evidence. Do not use Desktop bind mounts as a hostile-actor security
boundary. The private runtime suite uses Linux volumes for source, state and token files,
and exercises actual cross-UID refusal and token rotation after restart. For deployment,
use storage whose permission and update semantics you have tested. A read-only mount
protects against writes from that container; it does not make the mounted data confidential
from other identities that have separately been granted access to the same storage.

## Kubernetes

`kubectl kustomize deploy/k8s/base` renders the base. It defines a restricted namespace,
non-root pod, dropped capabilities, read-only filesystem and data mounts, resource limits,
probes, disabled service-account token automount, ClusterIP service and default-deny egress.
Only appropriately labeled pods in the same namespace are admitted by its ingress policy.
A CNI that enforces NetworkPolicy is required.

The pod disables service-link environment injection and explicitly sets `AIVACT_PORT=8080`.
Otherwise Kubernetes can inject an `AIVACT_PORT=tcp://...` value for the `aivact` Service,
which is not a valid numeric API port. Preserve these settings in custom overlays.

The image reference intentionally uses `registry.invalid` until an operator supplies a
reviewed registry digest. Before applying anything: choose a cluster/storage class, supply
a token Secret named `aivact-api-token` with key `api-token`, provision source data and
state PVCs, replace the example contract, and review storage permissions. Never commit
Secret values. ConfigMap names are stable; configuration changes require an explicit restart.

`deploy/k8s/prepare-job.yaml` is a separate operator job; it is not included in the base and
must not be accessible to an acting agent. Replace its image too. It mounts state writable
and prepares the configured recipe. Job and service use the same UID and mount paths.
The PVC root may use fsGroup permissions, but `tasks/` must remain 0700 owned by UID 10001;
validate CSI/fsGroup behavior before rollout. The service mounts that state read-only.

Replicas remain 1 with Recreate and ReadWriteOnce volumes. This is not HA; do not add an HPA
until storage, tenant authorization and worker coordination are implemented. No Ingress,
public load balancer, cloud account privileges or cluster RBAC grants are created. Add only
explicitly reviewed source/DNS egress rules in an environment overlay.

## Cloud-provider mapping (design targets)

| Platform | Intended hosting/identity boundary | Work still required |
| --- | --- | --- |
| AWS | EKS/private networking, EKS Pod Identity, scoped RDS/S3 access | AWS SDK credential-provider adapter, IAM policy, rotation and source conformance tests |
| Azure | AKS/private networking, Entra Workload ID, scoped database/blob access | Azure SDK adapter, identity/RBAC policy and conformance tests |
| Google Cloud | GKE/private networking, Workload Identity Federation, scoped database/storage access | Google SDK adapter, IAM policy and conformance tests |
| On-premises | Kubernetes or isolated service account; internal CA and secret management | Environment-specific storage, identity, backup and failure tests |

These identity systems do not become integrated merely by deploying a pod. Current database
credentials and HTTP bearer tokens are operator-supplied environment references; provider
SDK identity exchange/refresh is not implemented. Generic HTTPS/PostgreSQL connectivity
may work with managed services, but each provider's TLS, authentication, pagination and
consistency behavior must be tested before a supported integration is claimed.

Primary references: [Kubernetes application security](https://kubernetes.io/docs/concepts/security/application-security-checklist/),
[Docker build guidance](https://docs.docker.com/build/building/best-practices/),
[AWS EKS Pod Identity](https://docs.aws.amazon.com/eks/latest/userguide/pod-identities.html),
[Azure Workload ID](https://learn.microsoft.com/en-us/azure/aks/workload-identity-overview),
and [GKE Workload Identity](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/workload-identity).

## Google Kubernetes Engine pilot acceptance

Validate the deployment with synthetic records in an isolated environment. Define the target region, resource configuration, acceptance criteria and teardown procedure.

1. Build and scan the supported image, record its digest and upload it to a private registry. Install the single-instance Helm profile with an explicitly selected Kubernetes context.
2. Verify the service account, secret mounts, persistent volume ownership, non-root execution and restricted network routes. Configure DNS and source egress explicitly. Test a denied route as well as successful connectivity.
3. If using Google workload identity, test the precise service-account permissions and secret delivery integration. Kubernetes workload identity does not by itself authenticate Aivact to a database or add native Google credential support to a connector.
4. Run synthetic update, insertion, deletion and identity-change cases through the chosen interface. Include unchanged data, collateral changes, unknown source state, invalid credentials, invalid source certificates and verifier write denial. Test reserved values and a consistent parent/child observation if those are in the deployment scope.
5. Exercise the configured remote identity service and task permissions, including denied tasks, expired credentials and identity-service outage. Collect metrics and confirm that an alert reaches its intended destination.
6. Restart the service, restore its contract state, interrupt source connectivity and verify recovery against the original task. Record persistent-volume behavior; do not infer multi-node failover from a single-instance restart.
7. Remove the test deployment and inspect the project for remaining clusters, disks, snapshots, load balancers, addresses, registry storage and logging resources.

Record versions, image digest, configuration, expected results, actual results and cleanup evidence. A GKE pass applies to that tested configuration. AKS, EKS and other providers require their own identity, networking, storage and recovery checks.

Provider references: [Workload Identity Federation](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/workload-identity) and [network policy configuration](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/network-policy).

## Google Cloud deployment

See the [Google Cloud deployment guide](google-cloud-pilot.md) for image preparation, deployment, acceptance and resource retirement. The guide records the current qualification status and distinguishes portability checks from managed-service validation.
