# Managed Kubernetes deployment readiness

The standard manifests in `deploy/k8s/base` are intended as a starting point for AKS, EKS and GKE. Local Kubernetes environments and the recorded [GKE](google-cloud-pilot.md) and [EKS](aws-deployment.md) configurations have been exercised. Their guides distinguish completed application, identity, secrets and monitoring checks from pending database and recovery coverage. AKS remains unqualified. Results apply to the tested configurations, not every managed-cluster option.

## Required operator configuration

| Component | Configure before deployment |
| --- | --- |
| Image | Replace the deliberately invalid image with an accessible, reviewed image digest; supply pull credentials if required |
| Storage | Select a storage class supporting the declared access mode and permissions; validate mounting and recovery of contracts and source data |
| Network | Use a CNI that enforces NetworkPolicy; add only required source and DNS egress; retain restricted ingress |
| Authentication | Mount the service token and separate read-only source credentials from approved secret storage |
| TLS | Place remote HTTP traffic behind a trusted TLS gateway and configure source CA trust |
| Preparation | Run trusted preparation separately; the verification service mounts prepared state read-only |
| Monitoring | Permit the collector through the ingress policy and authenticate its metrics requests |

The API is single-tenant with one replica and a Recreate strategy in the base manifests. Do not simply increase replicas and assume availability, storage sharing or tenant isolation. Database sources require an operator overlay with the actual connection configuration and secrets; the base fixture is not a complete cloud database deployment.

## Inspect locally

```sh
kubectl kustomize deploy/k8s/base > rendered.yaml
```

Inspect the rendered namespace, image, claims, policies and mounts before applying. Rendering confirms template construction, not runtime compatibility. Do not commit a rendered file containing secret values.

## Acceptance on the target cluster

Use a dedicated namespace and synthetic data. Exercise preparation, unchanged-state rejection, approved-update acceptance, collateral-change rejection, wrong credentials, untrusted CA, denied verifier writes, denied network access, source outage, restart and recovery. Confirm actual storage ownership and network-policy enforcement, then remove only the resources created for the pilot.

Provider workload identity, managed secret injection, load balancers, storage failure modes and managed database failover need actual provider tests. A local simulator or a GitHub-hosted runner alone cannot establish those guarantees. Use the GKE and EKS records for the configurations already exercised. Unrecorded provider configurations remain unqualified; local development does not require a provider account.
