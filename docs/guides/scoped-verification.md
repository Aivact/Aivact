# Verify selected records in a shared source

An operator can freeze an explicit list of record IDs in the source configuration before
preparation. This lets unrelated records change without failing a task. It does not grant
an agent permission to choose its own verification scope.

Add selection to a source, for example:

```json
{
  "kind": "csv",
  "path": "products.csv",
  "selection": {"key": "id", "values": ["P001"]}
}
```

Use this as `sources.products` in the [local quickstart](use-cases.md). Keep its recipe
key `id` and approved update `P001.price = "49.90"`. Prepare normally, then perform the
update. An unrelated change to P002 now lies outside the contract and does not fail it.
Changing P001's unapproved name still fails. Removing P001 from an otherwise readable
source fails. Duplicate/invalid identities return unknown. Source outage remains unknown.

The selection key must equal every referencing recipe's identity key. Updates outside
the selected IDs are rejected during config validation. The selection is stored in the
contract and compared with current configuration; changing it after preparation returns
unknown. Prepare a new task only before its new authorized action.

## Bounds and completeness

By default, selection applies after a complete bounded connector observation, not inside an SQL
WHERE clause. The whole source must fit the current 10,000-record/5 MB bounds and have
unambiguous identities. An oversized source is unknown even if the selected IDs would
fit. Selection is not a way to inspect million-row tables, implement row authorization,
or conceal an incomplete read. A dedicated approved table/view/API projection must meet
the connector's supported source requirements; MySQL currently rejects views.

Update-only tasks retain exact-update/1. Explicit record operations use exact-records/1; every affected old and new identity must be inside the configured selection.

## Industry examples and boundaries

| Workflow | Candidate approved contract | Additional controls outside this verifier |
| --- | --- | --- |
| Banking operations | Selected account status/limit update, exact decimal string values | Transaction authorization, ledger invariants, reconciliation, regulatory controls |
| Retail | Product price change with name and stock preserved | Payment and inventory system consistency |
| Insurance | Selected claim status change with amount preserved | Approval authority and document authenticity |
| Healthcare administration | Synthetic appointment status update | Patient-data governance, access controls and clinical review |
| SaaS provisioning | Customer plan update with selected fields preserved | Identity, tenant isolation and billing side effects |

These are design examples, not industry certifications. A passed record check does not
prove money moved correctly, an email was delivered, permissions were authorized or a
multi-system transaction was atomic. Establish those requirements separately before deployment.

Approved inserts, deletes and identity changes are described in [record operations](record-operations.md). They use a separate versioned contract; existing update contracts retain their semantics.

## Targeted SQLite and PostgreSQL reads

SQLite and PostgreSQL sources can opt into `"selection_read": "query"` alongside `selection`:

```json
{
  "kind": "sqlite",
  "path": "products.db",
  "table": "products",
  "columns": ["id", "price", "name"],
  "selection_read": "query",
  "selection": {"key": "id", "values": ["P001", "P002"]}
}
```

This mode uses a single parameterised SQL query to read the selected identities before
and after execution. Create an appropriate index on the identity column; a small result
does not guarantee a fast query. SQLite matching uses binary collation; PostgreSQL uses `COLLATE "C"`. An index with a different
collation might not support the lookup efficiently. The selected key must be an observed
column and records must still have unique, nonempty string identities.

The 10,000-record and 5 MB limits apply to the matching observation. Oversized or ambiguous
matching results are rejected, never silently truncated. Records outside the selected IDs
are neither validated nor verified. This is an observation boundary, not a database access
permission. Use database permissions to constrain writes and reads.

For inserts and identity changes, include destination IDs before preparation so their
initial absence and later presence can be checked. Explicit record-operation contracts
allow a valid empty matching set. Update-only contracts return unknown when the query
returns no records. The source descriptor, including this mode and the identity list, is
bound into the prepared contract; changing it prevents an old contract from passing.

The field is supported by SQLite and PostgreSQL. Existing sources without it retain
complete-read-then-select behaviour. Older binaries reject contracts containing this
new source field; upgrade verifiers before preparing such contracts. This mode does not
provide continuous monitoring, write enforcement, actor attribution or a transaction
spanning preparation, execution and verification.

For applications that also need an execution boundary, see the separate experimental
[controlled SQLite write integration](controlled-writes.md). Its supported write profile
is narrower than the verifier’s record-operation coverage.

For PostgreSQL, use `kind: postgres` and `dsn_env` instead of the SQLite path. Create an
identity index with `COLLATE "C"` for efficient bytewise lookup, for example
`CREATE INDEX products_identity ON products (id COLLATE "C")`. The connector keeps its
read-only repeatable-read transaction. The execution example also supports this targeted
observation mode; write scope and verification scope must be approved consistently.
