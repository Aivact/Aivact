# Controlled writes

`aivact-control` executes approved text-record operations through SQLite or PostgreSQL.
It checks current authority and record state, applies the exact operation, maintains the
record revision and identity generation and consumes the approval in one transaction. The existing `aivact`, HTTP
verification and MCP verification interfaces remain read-only.

This is an experimental, single-tenant profile. An operator approves changes locally;
actors use a separate OAuth-protected HTTP endpoint. The actor must not have database
credentials, access to database files or access to the operator commands.

## Flow

```mermaid
sequenceDiagram
    participant O as Trusted operator
    participant V as Independent verifier
    participant A as Agent
    participant G as Execution service
    participant I as Identity provider
    participant D as Database
    O->>V: Prepare exact expected change and next revision
    O->>D: Approve immutable operation with expiry
    O->>G: Configure subject-to-approval policy
    A->>G: POST /execute with approval ID and token
    G->>I: Introspect token, audience and execution scope
    G->>G: Check subject permission for approval ID
    G->>D: Check authority, schema, full record and revision
    D->>D: Apply operation, advance generations, consume approval and append event atomically
    G-->>A: Commit receipt
    V->>D: Read authoritative state independently
    V-->>O: Passed, failed or unknown
```

## Runnable example

```sh
go run ./examples/controlled-write
```

This synthetic SQLite example prepares verification, approves and executes an update, insertion, identity change and deletion,
independently verifies each, rejects replay and removes its temporary data. Expected output
includes `execution: committed`, `verification: passed`, `status_code: 0` and `replay: rejected`.
The example combines trusted roles for demonstration; deploy actors separately.

Build all commands with `make build`, or install them with `make install`. No Python
runtime or shell is required by the installed commands.

## Operator commands

Create a request file containing approved values:

```json
{
  "table": "products",
  "key": "id",
  "id": "P001",
  "version": "revision",
  "changes": {"price": "12.00"}
}
```

For SQLite, the protected existing table can use:

```sql
CREATE TABLE products (
  id TEXT NOT NULL PRIMARY KEY,
  revision INTEGER NOT NULL,
  price TEXT NOT NULL,
  name TEXT NOT NULL
);
INSERT INTO products VALUES ('P001', 0, '10.00', 'Item');
```

Prepare the verifier contract before execution. Its approved updates must include both
`price: "12.00"` and `revision: 1`. Then approve the execution request:

```sh
aivact-control --database /data/products.db --request request.json --ttl 5m approve
```

Save the returned `approval_id`. The following commands are **operator-only**:

```sh
aivact-control --database /data/products.db status APPROVAL_ID
aivact-control --database /data/products.db revoke APPROVAL_ID
aivact-control --database /data/products.db execute APPROVAL_ID
aivact-control --database /data/products.db --after 0 --limit 100 events
```

`execute` is useful for local acceptance checks. Agents should use the authenticated
endpoint instead. Flags precede the command. Exit 0 means the command succeeded; exit 2
means rejected or unknown. A commit receipt is not an independent verification verdict.

## PostgreSQL

Use a dedicated, operator-managed database. Tables are in `public`; use `BIGINT NOT NULL`
for the revision and the same text columns and primary key as above. Provision through
an administrative connection, then separate the actor, verifier and execution identities.
The execution identity owns its control tables and receives only the required SELECT, INSERT, UPDATE and DELETE privileges on the approved business table.
The verifier receives only the required SELECT access. The actor receives no direct
business-table or control-table privileges.

Supply the DSN through a protected environment variable rather than command arguments:

```sh
aivact-control --backend postgres --dsn-env AIVACT_WRITE_DSN \
  --request request.json --ttl 5m approve
```

Use the same backend flags for `status`, `revoke`, `execute`, `events`, `invalidate` and
`serve`. Remote DSNs require hostname-verified TLS without downgrade fallbacks, for example
`sslmode=verify-full` with the appropriate trusted CA. `--allow-loopback-plaintext` permits
an explicit `sslmode=disable` only to a literal loopback IP for local fixtures.

For indexed identity lookup, use an index on `id COLLATE "C"` (substituting the actual
identity column). Matching is bytewise; an index with different collation may not serve
the lookup.

The current adapter locks its control table and target table during execution. This
provides a clear transaction boundary but serialises controlled operations and briefly
blocks other writers. It is not a high-throughput row-locking implementation. Qualify
contention and timeouts against the intended workload.

## Authenticated execution

Configure a separate machine-client resource and scope, distinct from verification:

```json
{
  "resource": "https://control.example.internal/execute",
  "issuer": "https://identity.example.internal",
  "introspection_url": "https://identity.example.internal/oauth/introspect",
  "client_id": "aivact-control-resource",
  "client_secret_env": "AIVACT_CONTROL_INTROSPECTION_SECRET",
  "ca_file": "/run/secrets/identity-ca.pem",
  "tasks": {
    "approved-service-subject": ["0123456789abcdef0123456789abcdef"]
  }
}
```

Here `tasks` contains **execution approval IDs**, not verifier task IDs. Replace the
synthetic ID with the one returned by `approve`. Policies are loaded at startup; restart
when changing the allowlist. Tokens are introspected on every request. Require exact
resource audience, issuer, subject, expiry and scope `aivact:execute`; a verification-only
token cannot execute changes. Identity-provider outages block execution.

```sh
aivact-control --database /data/products.db \
  --auth-config /etc/aivact/control-auth.json --listen 127.0.0.1:8082 serve
```

Place the loopback listener behind a TLS gateway that preserves the configured Host.
In Kubernetes the gateway can share the pod network while mounting no database or
credentials belonging to the executor. Do not grant actors pod-exec or secret-read access.
See the [execution deployment template](../../deploy/k8s/control/README.md).

Clients send only the approval ID:

```http
POST /execute HTTP/1.1
Host: control.example.internal
Authorization: Bearer ACCESS_TOKEN
Content-Type: application/json

{"approval_id":"0123456789abcdef0123456789abcdef"}
```

There is no HTTP approval, revocation, arbitrary SQL or value-replacement operation.
Caller-provided extra fields, duplicate JSON keys, wrong Host, browser Origin, missing
scope and unapproved IDs are rejected. At most eight requests enter the protected handler.
Configure gateway rate limits separately.

| Result | HTTP response | Meaning |
| --- | --- | --- |
| Commit | 200 with `execution: committed` | Run independent verification before acceptance |
| Invalid token | 401 | No execution |
| Missing scope or approval permission | 403 | No execution |
| Expired, revoked or consumed approval | 409 with `execution: denied` | No new execution |
| Stale record or schema | 409 with `execution: stale` | Obtain a new reviewed approval if appropriate |
| Unsupported data/schema | 422 | No execution |
| Capacity or storage uncertainty | 503 | Reconcile before issuing new authority |

## Data contract and limits

Both adapters support one record operation per approval, an explicit non-null text primary
key, a nonnegative integer revision, and non-null text data columns. The `changes` map
cannot contain the key or revision. The executor controls those fields. Up to 100 columns
and bounded text values are accepted. TTL is between one second and 24 hours; the service
clock must be trustworthy.

| Operation | Request fields | Preconditions and result |
| --- | --- | --- |
| `update` (default) | `id`, nonempty `changes` | Existing full record unchanged since approval; changed fields applied, revision incremented |
| `insert` | New `id`, `changes` containing every data column | Destination absent at approval and execution; exact record inserted with revision 0 |
| `delete` | Existing `id`; omit `changes` | Full record and revision still match; only that record removed |
| `rename` | Existing `id`, `new_id`; omit `changes` | Destination absent, source unchanged; identity replaced, other data preserved, revision incremented |

The receipt includes `operation` and `revision`. For deletion the revision is a logical
successor in the receipt; no business row remains. Insertion uses explicit values for every
data column, so defaults and generated values cannot expand the approved result.

Example insertion request for the table above:

```json
{"operation":"insert","table":"products","key":"id","id":"P003","version":"revision","changes":{"price":"5.00","name":"New"}}
```

To rename it, approve a new request:

```json
{"operation":"rename","table":"products","key":"id","id":"P003","new_id":"P004","version":"revision"}
```

To remove the renamed record, approve another request:

```json
{"operation":"delete","table":"products","key":"id","id":"P004","version":"revision"}
```

Each request goes through the same `approve`, authenticated execution and independent
verification sequence. Prepare insertion verification with the complete new row, including
revision 0. For a rename that increments revision, express the verifier's exact result as
an approved deletion of the old ID and insertion of the complete new row with the next
revision. A plain verifier `renames` rule preserves all other fields, including revision,
and would correctly reject that increment. Deletion verification names the deleted ID.
The runnable example demonstrates all four sequences.

SQLite rejects triggers, virtual tables, generated columns and incoming or outgoing foreign keys.
PostgreSQL additionally rejects partitioned/inherited tables, row-level security, rewrite
rules, check/exclusion constraints and identity columns in this profile. It supports
primary-key and unique constraints. Both abort on uniqueness conflicts rather than
replacing unrelated records. Unsupported schemas require a different qualified adapter.

Protected per-identity generation counters survive deletion and advance atomically with
execution. A gateway-mediated deletion and recreation cannot revive an older approval,
even when the row has identical values and revision. Renames advance both identities;
unrelated record approvals remain valid. Retain this control table with the grant ledger.
All external legitimate writers must advance revisions monotonically and coordinate
record deletion/recreation with this authority model. Direct writes that bypass the
gateway are not covered by its generation counters. The full row is compared as well as the revision.
Trusted administrator changes remain outside the enforcement boundary. A record receipt
does not prove who originally proposed the change or that external business side effects
completed.

## Audit and recovery

Approval, revocation, invalidation and commit events are recorded transactionally with their
state changes. An event-storage failure rolls back the mutation. `events` exports metadata
in bounded sequence order without baseline or changed values. Forward pages to a protected
audit/SIEM destination and save the checkpoint only after delivery. PostgreSQL sequences
may have gaps after rollback. The database administrator can modify local audit data;
this is not a tamper-proof external ledger. Gateway access logs should omit credentials
and request bodies; correlate identity through the organisation's protected identity logs.

Back up business data and control tables together. Restore into isolation, then withdraw
all unused authority before reopening the service:

```sh
aivact-control --database /data/restored.db invalidate
```

Establish a new audit-export epoch and policy, reconcile business state, prepare fresh
verification and approve new work. Restoring an old snapshot can resurrect approvals until
this procedure is applied. The command does not undo committed changes. Revocation and
execution are serialised: whichever commits first determines the result.

After a timeout or interrupted response, inspect `status` and independently verify the
source. Never issue a replacement approval merely because a client did not receive a
receipt. Reusing a consumed ID is rejected. Multi-database transactions and automatic
failover remain outside this profile.

## Adoption and acceptance

Catalogue maintenance, administrative case routing and plan-code changes are suitable
bounded examples. Financial or clinical side effects require their own contracts and
assurance. See the [interoperability matrix](../design/interoperability.md) for other engines.

Local regression checks:

```sh
go test -race ./pkg/controlledwrite ./internal/remoteauth ./cmd/aivact-control
go run ./tools/test-postgres -race -count=1 ./...
```

The PostgreSQL runner creates and removes an isolated native cluster. Tests cover real
commits, stale state, competing executors, replay, denied database privileges, constraints,
schema changes, authentication failures, audit rollback and restoration invalidation.
A bounded repeated-execution test is not a production-capacity or multi-day soak result.
Managed-cloud deployment and provider-specific identity qualification are separate checks.

See the [validation record](../quality/controlled-execution.md) for local acceptance
coverage. Grant payloads carry an internal format version. Format 2 binds identity generations. Format 1, unknown versions and earlier
unversioned draft grants are rejected; invalidate unused authority and prepare reviewed
new approvals after an incompatible upgrade, before any new business action.
