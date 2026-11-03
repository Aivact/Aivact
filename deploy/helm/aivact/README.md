# Aivact Helm package

Local single-node Minikube lifecycle checks passed: install, configuration upgrade, rollback and uninstall, with operator-owned claims and secret preserved. This is not managed-cloud or cross-version data-format qualification. This chart deploys one verify-only service; it does not create source databases, prepare contracts or configure provider identity.

Prerequisites: Helm 3, a compatible Kubernetes cluster, a reviewed image digest, existing source and protected-state PVCs, and an existing Secret containing `api-token`. Prepare contracts separately before service startup. Match configured roots to preparation roots. The mounted state is read-only to the service.

Create an operator-owned values file with:

```yaml
image:
  repository: registry.example.internal/aivact
  digest: sha256:REPLACE_WITH_REVIEWED_64_HEX_DIGEST
stateClaim: prepared-state
sourceClaim: business-source
tokenSecret: service-token
config:
  root: /data
  state: /state/tasks
  sources:
    products: {kind: csv, path: products.csv}
  recipes:
    price-update:
      source: products
      key: id
      updates:
        P001: {price: '49.90'}
```

Include `config` with the reviewed Aivact configuration mapping. No credentials belong in values; use protected secret references. The schema deliberately rejects empty defaults and invalid image digests.

```sh
helm lint deploy/helm/aivact -f /path/to/reviewed-values.yaml
helm template aivact deploy/helm/aivact -n aivact-system -f /path/to/reviewed-values.yaml
helm upgrade --install aivact deploy/helm/aivact -n aivact-system --create-namespace -f /path/to/reviewed-values.yaml --wait --timeout 5m
helm history aivact -n aivact-system
helm rollback aivact 1 -n aivact-system --wait --timeout 5m
helm uninstall aivact -n aivact-system --wait
```

Review the rendered resources before installation. Uninstall preserves externally owned claims and secrets. Back up state according to the storage provider's supported method. Helm rollback changes deployment configuration; it is not a data-format migration or a guarantee of cross-version compatibility.

Ingress permits same-namespace pods labelled `aivact-client: 'true'`; egress defaults to denied. Configure narrow DNS and source egress rules where needed. A compatible policy-enforcing CNI is required. The chart has no remote TLS termination; provide a trusted gateway. Registry authentication must be arranged separately.

## Optional remote MCP gateway

The API remains on port 8080. To add machine-client MCP, enable the Caddy sidecar on port 8443; the MCP process binds only to pod loopback. Build the gateway using `deploy/docker/gateway.Dockerfile`, then supply that reviewed image by digest and two existing Secrets:

- `remote-auth`: `authorization.json`, `client-secret`, and optionally `ca.pem` for a private identity-provider CA. The policy's `client_secret_env` must be `AIVACT_IDP_SECRET`; its `ca_file`, when used, is `/run/oauth/ca.pem`.
- `remote-tls`: a Kubernetes TLS Secret containing `tls.crt` and `tls.key`.

```yaml
remoteMCP:
  enabled: true
  authSecret: remote-auth
  tlsSecret: remote-tls
  resourceHost: verify.example:8443
  gatewayImage: YOUR_REGISTRY/aivact-gateway@sha256:REPLACE_WITH_REVIEWED_DIGEST
```

Use an actual SHA-256 digest; the placeholder is deliberately rejected. The resource URL in the policy must match the externally used HTTPS hostname, port and `/mcp` path. Both source and contract mounts stay read-only. The chart references Secrets and never creates or deletes them. Rotate the credential or policy and explicitly restart the deployment after updating the Secret.

```sh
kubectl --context YOUR_CONTEXT -n YOUR_NAMESPACE rollout restart deployment/YOUR_RELEASE
kubectl --context YOUR_CONTEXT -n YOUR_NAMESPACE rollout status deployment/YOUR_RELEASE
```

Configure narrow egress to the identity provider and source, plus required DNS. Default egress denial will block introspection. Ingress permits labeled client pods on the selected ports; expose the gateway through a separately reviewed service or ingress arrangement. The gateway readiness probe checks MCP resource metadata using the configured `resourceHost`, which must equal the policy URL authority. Kubernetes HTTPS probes do not validate certificate trust and this probe does not check identity-provider availability. Acceptance must include a real authenticated tool call.

The local chart tests cover invalid values, missing-secret upgrade rollback, remote metadata through TLS, unauthenticated rejection, a real in-cluster Keycloak token, and identity-network denial/recovery. Established network flows are closed by a controlled verifier restart before testing the denied route. Real token lifecycle behavior is also exercised with a local Keycloak/Caddy host fixture. Managed-cluster identity still requires its own qualification. See [remote identity](../../../docs/guides/remote-identity.md).

The supplied gateway Dockerfile removes the upstream binary file capability for binding low ports. This avoids an execution failure under `capabilities.drop: [ALL]` and `no-new-privileges`; do not weaken those controls to run the unmodified upstream image.

## Versioned chart archive

The chart version matches the application prerelease. Create a local archive with
`helm package deploy/helm/aivact -d dist/helm`. The archive can be used instead of
the chart directory in the commands above. No OCI chart is published yet. See
[package preparation](../../../docs/maintainers/package-preparation.md) for the
release rehearsal and publication requirements.
