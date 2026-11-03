# Controlled execution deployment

Deploy the experimental execution profile separately from the verifier. Use a dedicated
namespace and service account with no Kubernetes API permissions. Actors call its TLS
service and cannot mount the executor's data, read Secrets or execute inside the pod.

`deployment.yaml` is a starting template, not a directly installable release. Replace the
application and gateway images with reviewed digests, configure the internal TLS hostname, and create:

- `control-database`: a pre-populated SQLite PVC with the protected existing database and approvals.
- `control-auth`: a ConfigMap containing `control-auth.json`, with exact subject/approval bindings.
- `control-secrets`: a Secret containing `introspection-secret`, `identity-ca.pem`, `tls.crt` and `tls.key`.

Build the gateway with `deploy/docker/gateway.Dockerfile`. It removes the upstream
low-port file capability so Caddy can run on port 8443 with all capabilities dropped
and privilege escalation disabled. Do not substitute the unmodified upstream image.
The local deployment check uses this gateway, a SQLite PVC and real Keycloak tokens;
it verifies execution, replay rejection, independent verification and pod restart.
Qualify the chosen storage driver and identity configuration separately.

Use the [controlled-write guide](../../../docs/guides/controlled-writes.md) for authority
creation and policy. For PostgreSQL, replace the SQLite flags and data mount with
`--backend postgres --dsn-env AIVACT_WRITE_DSN` and mount/inject the verified connection
configuration only into the executor. Keep the TLS gateway separate from database credentials.

Use one replica and Recreate for SQLite. The included NetworkPolicy allows caller namespaces labelled `aivact-control-client=true`,
identity namespaces labelled `aivact-control-identity=true`, PostgreSQL namespaces labelled
`aivact-control-source=true`, and cluster DNS. Review those selectors and ports before
deployment. For external identity or database services, replace the corresponding rules
with narrowly scoped network-policy rules supported by the cluster; the template does not
allow arbitrary Internet egress. The
loopback connection between the gateway and executor stays within the pod. Preserve Host;
the configured HTTPS resource must match the hostname clients use.

Before accepting traffic, test a valid execution, denied subject, verification-only token,
replay, expired and revoked approval, identity outage and source outage. Verify the result
independently. Restart and restore using the isolation/invalidation procedure. Monitor
service errors and export lifecycle events to protected logging; do not put record values
or credentials into logs. Kubernetes placement alone does not establish access isolation.
