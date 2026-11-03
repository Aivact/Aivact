# Connect Kubernetes to data sources

Aivact inside Kubernetes uses the same source configuration as the CLI. It needs network
access to the approved endpoint, a trusted certificate chain, and read credentials.
Preparation additionally needs write access to protected contract storage. Verification
mounts that storage read-only. The actor's write credentials stay separate.

```text
Operator Job -> reads source -> stores baseline and expected state on PVC
                                      |
Actor -> writes business data         |
                                      v
Client -> authenticated Aivact API -> reads protected contract
                                  -> reads database or HTTPS endpoint
                                  -> returns verdict and transition summary
```

## PostgreSQL configuration

Start with the [deployment guide](deployment.md) and the manifests in `deploy/k8s/base`.
Replace the example source configuration in the `aivact-config` ConfigMap with:

```json
{
  "root": "/data",
  "state": "/state/tasks",
  "sources": {
    "orders": {
      "kind": "postgres",
      "dsn_env": "AIVACT_ORDERS_DSN",
      "table": "orders",
      "columns": ["id", "status", "amount"]
    }
  },
  "recipes": {
    "approve-order": {
      "source": "orders",
      "key": "id",
      "updates": {"SYNTH-001": {"status": "approved"}}
    }
  }
}
```

Use synthetic rows first. Provision a PostgreSQL identity with SELECT on this table and
no INSERT, UPDATE or DELETE grants. Use a separately authorised actor for writes.
Set the connection URL through your secret manager, for example using this shape:

```text
postgresql://READER:URL_ENCODED_PASSWORD@DATABASE_DNS:5432/DATABASE?sslmode=verify-full&sslrootcert=/data/ca.pem
```

`DATABASE_DNS` may be `pg-source` for a Service in the same namespace, its fully qualified
Service name across namespaces, or the approved external database hostname. It must match
the server certificate. Mount the correct CA; do not disable certificate checks to fix DNS.

Add this environment entry to both the operator Job and API container:

```yaml
env:
  - name: AIVACT_ORDERS_DSN
    valueFrom:
      secretKeyRef:
        name: aivact-source-credentials
        key: postgres-dsn
```

Create that Secret through your cluster secret manager. Do not put credential values in
ConfigMaps, command history or tracked YAML. Kubernetes Secrets are not encryption by
themselves; restrict RBAC and configure encryption at rest for your cluster.

## HTTPS configuration

For an existing fixed JSON endpoint returning the complete selected record set:

```json
{
  "kind": "http",
  "url": "https://source.example.internal/verification/orders",
  "token_env": "AIVACT_SOURCE_TOKEN",
  "ca_file": "ca.pem"
}
```

Place this object under `sources.orders` in the preceding configuration. The endpoint
must return an array of objects with the configured key and fields. Store the raw bearer
token, without a `Bearer ` prefix, in a Secret and map it to `AIVACT_SOURCE_TOKEN` using
`secretKeyRef`. Omit `ca_file` when the certificate uses the system trust store.
The verifier performs an independent GET; it does not accept an agent-supplied success claim.
See the [HTTP bridge guide](http-source-bridge.md) for endpoint requirements.

## Other supported connectors

Use the same Secret injection and operator/verifier separation for other engines:

| Source | Configuration and credential reference | Typical port | Deployment requirement |
| --- | --- | --- | --- |
| MySQL / MariaDB | `kind: mysql`, `dsn_env`, `table`, `columns` | 3306 | InnoDB base table, verified TLS, SELECT-only reader |
| MongoDB | `kind: mongodb`, `uri_env`, `database`, `collection`, `columns` | 27017 | Supported replica-set snapshot reads, verified TLS, collection-specific find role |
| SQL Server | `kind: sqlserver`, `dsn_env`, `table`, `columns` | 1433 | Experimental connector, snapshot isolation enabled, verified TLS, SELECT-only reader |
| SQLite | `kind: sqlite`, `path`, `table`, `columns` | None | Read-only mounted database and compatible journal/storage semantics |
| CSV | `kind: csv`, `path` | None | Complete file under a read-only mounted source root |

Follow the [MySQL](mysql.md), [MongoDB](mongodb.md), [SQL Server](sqlserver.md) and
[connector quickstarts](connector-quickstarts.md) for exact configuration objects and
supported types. Replace local demonstration endpoints with the approved Service or
external DNS name. Do not carry loopback plaintext flags into cluster configurations:
`localhost` inside a Pod refers to that Pod, not the host or another database Pod.
Secrets supply credentials, ConfigMaps supply non-secret configuration, and network policies
allow only the relevant destination. These instructions do not imply that every connector
has been runtime-tested in Kubernetes; the evidence boundary below names the tested paths.

## CA mounts and file sources

The HTTP connector deliberately rejects symlink paths. Kubernetes projected Secret and
ConfigMap files normally use symlinks. Copy an approved CA into an `emptyDir` in an init
container, then mount that volume read-only in Aivact.
Choose a reviewed init image that includes `sh` and `cp` and pin it by digest:

```yaml
initContainers:
  - name: stage-ca
    image: registry.example.internal/reviewed-helper@sha256:REPLACE_WITH_DIGEST
    command: [sh, -c, "cp /projected/ca.pem /data/ca.pem && chmod 0444 /data/ca.pem"]
    securityContext:
      runAsNonRoot: true
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      capabilities: {drop: [ALL]}
    volumeMounts:
      - {name: projected-ca, mountPath: /projected, readOnly: true}
      - {name: source-ca, mountPath: /data}
volumes:
  - name: projected-ca
    secret: {secretName: aivact-source-ca}
  - name: source-ca
    emptyDir: {}
```

Merge these entries into the Pod template, with the existing non-root UID, fsGroup and
seccomp settings. Mount `source-ca` at `/data` read-only in Aivact and remove the original
mount at that path. Preserve the config, token and state mounts. Restart Pods after CA or
environment Secret rotation; the copied CA is a startup snapshot.

CSV and SQLite instead need a source volume mounted at the configured root. Keep it
read-only for Aivact and use a separate writable mount for the actor. Files outside this
root are rejected. SQLite database and journal visibility must be validated for the chosen
storage driver; a local test does not qualify every network filesystem.

## Network policy

The base deployment restricts egress. Add only the required destinations and ports, along
with DNS. For a database Pod in the same namespace, an additional policy can permit:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: aivact-database-egress
spec:
  podSelector:
    matchLabels: {app: aivact}
  policyTypes: [Egress]
  egress:
    - to:
        - podSelector:
            matchLabels: {app: pg-source}
      ports:
        - {protocol: TCP, port: 5432}
```

Policies are additive. Apply equivalent access for the operator Job's labels. Cross-namespace
sources also need a namespace selector. External endpoints need a reviewed egress gateway,
CNI-specific hostname policy or maintained destination IP rules: ordinary NetworkPolicy
cannot express a DNS hostname. Also configure any database-side firewall and ingress policy.
Use TLS even when the network policy permits the connection.

## Prepare, act and verify

Run `aivact --config /etc/aivact/config.json prepare approve-order` in the operator Job
before the actor starts. Save its task ID. The operator has a writable state mount; the
API uses the same PVC read-only. Verify through `POST /v1/tasks/TASK_ID/verify` with the
API token. Database credentials, source bearer token and API token are different secrets.

An unchanged pending value should fail, the approved update should pass, and a collateral
change within scope should fail. Wrong credentials, an untrusted CA, blocked network access
or an unavailable source should return unknown. A process exit of 1 for a failed verdict
and 2 for unknown is intentional, not a Kubernetes crash. Avoid automatic retries of actor
writes based only on a Job failure.

A ready API does not establish that every data source is reachable. Verify a prepared
synthetic contract to test the entire path. A pass only covers the source observation and
approved scope; it does not establish which actor caused it.

## Evidence boundary

The private local Kubernetes tests cover CSV deployment plus PostgreSQL and a PostgreSQL-backed
HTTPS source, Secret injection, TLS, read-only credentials and source failure handling.
MySQL/MariaDB, MongoDB and SQL Server have separate real-engine tests; those are not evidence
of running those engines inside Kubernetes. Managed cloud identity, multi-node failover,
replica lag and your organisation's network/storage policies require deployment-specific tests.
