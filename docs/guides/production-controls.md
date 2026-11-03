# Permissions, transactions and recovery

Aivact verifies the observed result of an approved record update. The database and your application retain responsibility for authorizing and committing writes. This guide connects those responsibilities in the single-tenant deployment profile.

## Who controls what

| Control | Responsible component | Aivact integration |
| --- | --- | --- |
| Approve the expected result | Trusted operator | Prepare before execution; protect the contract from the acting application |
| Restrict business writes | Database roles and application authorization | Give the actor only required privileges; give the verifier read-only access |
| Commit or roll back a change | Acting application and database | Verify after commit; uncommitted or rolled-back work cannot satisfy the prepared update |
| Accept the task | Trusted consuming workflow | Require a fresh passed verdict; failed, unknown, timeout and access denial block acceptance |
| Backup and restore | Operator and backup system | Preserve original contracts, configuration and task inventory; reverify after restoration |
| Prevent later concurrent changes | Application locking/versioning policy | A passed observation alone does not prevent another writer changing the data |

```text
Trusted operator -> Aivact -> baseline read -> protected original contract
Acting application -> database transaction -> COMMIT or ROLLBACK
Trusted consumer -> verify original task -> fresh committed observation
                                       -> passed: acceptance policy
                                       -> failed/unknown/error: stop
Recovery operator -> restore database + original contracts -> verify again
```

The consumer must control acceptance independently of the actor. Merely asking an agent to check itself is insufficient if it can bypass the consumer or rewrite contracts.

## PostgreSQL example

Use a temporary database and synthetic records for these commands. An administrator creates the table and roles. Supply login credentials through your normal secret provisioning, not pasted SQL or committed files.

```sql
CREATE ROLE aivact_reader NOLOGIN;
CREATE ROLE task_writer NOLOGIN;
CREATE TABLE products (id text PRIMARY KEY, price text, name text);
INSERT INTO products VALUES
  ('P001', '10.00', 'First'), ('P002', '20.00', 'Second');
GRANT USAGE ON SCHEMA public TO aivact_reader, task_writer;
GRANT SELECT ON products TO aivact_reader, task_writer;
GRANT UPDATE(price) ON products TO task_writer;
```

Assign these group roles to separate login identities. Neither should own the table or inherit broader roles. Review existing PUBLIC grants and schema permissions. The actor can update price, while the verifier cannot update any field. Column permissions do not restrict the actor to particular row IDs; add application authorization or appropriate row policies when that is required.

Configure the source with the reader's verified-TLS DSN in `AIVACT_SOURCE_DSN`. The root directory must exist and remain the same for preparation and verification:

```json
{
  "root": "/srv/aivact",
  "state": "state",
  "sources": {
    "products": {
      "kind": "postgres",
      "dsn_env": "AIVACT_SOURCE_DSN",
      "table": "products",
      "columns": ["id", "price", "name"]
    }
  },
  "recipes": {
    "update": {
      "source": "products",
      "key": "id",
      "updates": {
        "P001": {"price": "49.90"},
        "P002": {"price": "29.90"}
      }
    }
  }
}
```

Prepare using the trusted operator and save the returned task identifier:

```sh
aivact --config /srv/aivact/config.json prepare update
```

The actor uses its own database connection:

```sql
BEGIN;
UPDATE products SET price = '49.90' WHERE id = 'P001';
UPDATE products SET price = '29.90' WHERE id = 'P002';
COMMIT;
```

On an application error, roll back that transaction. The verifier does not execute COMMIT, ROLLBACK or compensating business writes. Run verification after the transaction completes, using the original task identifier:

```sh
umask 077
if aivact --config /srv/aivact/config.json verify "$TASK_ID" > verification.json; then
  printf '%s\n' 'Observed approved state; continue through the application acceptance policy.'
else
  printf '%s\n' 'Acceptance blocked; inspect the verification result.' >&2
  exit 1
fi
```

The CLI returns zero for a passed verification; failed and unknown are nonzero. HTTP and MCP consumers must inspect the returned verdict explicitly rather than relying on transport success. Store reports privately. Add your own durable task inventory and application acceptance record; the snippet is not an exactly-once workflow engine.

## Backup and restore procedure

1. Stop new preparation and coordinate a backup boundary for the business application. Record outstanding task IDs and which business operations have committed.
2. Back up the original contract files and matching configuration, preserving ownership and permissions. Retain a separately protected inventory and hashes. A hash alongside a file does not authenticate it against an attacker who can replace both.
3. Back up the database with its supported consistent backup mechanism. For PostgreSQL, a logical dump can capture a database snapshot; separately manage required roles and deployment secrets. Keep backups encrypted and access controlled using your backup system.
4. Restore in an isolated environment first. Recreate the intended source identity, permissions and root path. Do not allow the acting application to rewrite contracts or change configured scope.
5. Verify the original tasks. Restoring approved records can pass; restoring a pre-action backup leaves required changes absent and fails. Missing/corrupt contract data or unavailable reads block acceptance.
6. Reopen processing only after the inventory, source freshness and required tasks are reconciled. Do not silently prepare a new baseline to make lost work appear successful.

Aivact does not provide backup encryption, retention, scheduling or point-in-time database recovery. Integrate with the organization's existing facilities and test their restore procedures. Logical restore evidence does not qualify every physical backup or storage product.

## Executed local acceptance

Fifteen checks passed against a temporary PostgreSQL cluster: reader write denial, actor column restriction, initial failure, uncommitted update visibility, rollback, partial commit rejection, complete commit acceptance, SELECT revocation/recovery, later collateral drift, approved logical restore, interrupted contract restore, restored original contract, stale database restore and preservation of the original expectation.

The fixture uses loopback-only trust authentication for synthetic local roles. It tests database privileges, not password or TLS authentication; verified-TLS connector checks are recorded separately. The cluster and fixture are removed afterward. No existing database is modified.

## Scope of protection

The verifier supplies post-action detection within its configured scope. It does not stop an unauthorized write before it happens, lock the business state after verification, prove writer identity, or automatically undo damage. Database transactions cover the actor's transaction, not the entire prepare-act-verify sequence. For irreversible downstream effects, design and qualify a separate application transaction/versioning or outbox protocol; this guide does not claim that protocol has been implemented.

See [enterprise profile](enterprise-profile.md), [remote identity](remote-identity.md), [connector quickstarts](connector-quickstarts.md) and [validation](../quality/enterprise-validation.md).

For a separate experimental execution boundary, see [controlled writes](controlled-writes.md).
It performs exact approved updates, insertions, deletions and identity changes in the
documented SQLite/PostgreSQL text-record profile, with transactional revision and identity-generation
checks, expiry/revocation checks and approval consumption. The execution service enforces explicit caller/approval policy. Deployments must prevent direct database
access; the standard verifier interfaces remain read-only.
