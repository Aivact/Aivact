# Generated values and related records

Aivact compares an approved record state with a fresh observation. For related records, the observation must contain every parent and child row that matters. The actor performs the write with separate credentials.

## New order with a server-generated identity

A trusted preparation service can reserve an ID from a database sequence and obtain a timestamp before preparing the task. It places those exact values in the insertion recipe. The actor then inserts the approved row using those values.

```sql
SELECT nextval('order_ids');
SELECT clock_timestamp();
```

An example approval after reserving the values is:

```json
{
  "source": "orders",
  "key": "id",
  "inserts": [{"id": "1042", "tenant": "A", "created": "2026-10-09T04:00:00.000000"}]
}
```

Configure the observation to return IDs and timestamps in the same canonical text format. Prepare before handing the approved values to the actor. A missing insertion returns `failed` (1). An exact insertion returns `passed` (0). A different ID, timestamp or tenant fails. An unavailable source returns `unknown` (2).

Sequence reservations can leave gaps when work is cancelled. Do not use this pattern when consecutive numbers are a business requirement. This example uses a reserved timestamp, not proof of the actual commit time. Values produced only at commit, unpredictable trigger outputs and arbitrary defaults are not covered by this pattern. They require a separately defined rule; do not learn the expected value from the actor's completed write.

## Delete an order and its lines

Expose a read-only database view containing both tables. Give each record a type-prefixed identity so parent and child keys cannot collide.

```sql
CREATE VIEW order_observation AS
SELECT 'order:' || id AS id, 'order'::text AS kind,
       tenant AS value, created AS detail FROM orders
UNION ALL
SELECT 'line:' || id, 'line', order_id, amount FROM lines;
```

Configure a PostgreSQL source with `table: "order_observation"` and columns `id`, `kind`, `value`, `detail`. Observe the entire protected set, including records that must remain unchanged.

```json
{
  "source": "order_observation",
  "key": "id",
  "deletes": ["order:1042", "line:L1", "line:L2"]
}
```

The actor deletes order 1042. PostgreSQL may remove its lines through `ON DELETE CASCADE`. Aivact accepts the result only when all approved deletions are present and every other observed record still matches. A rollback leaves the task incomplete. Deleting a second order fails verification.

The view is read by one database statement, giving a consistent statement snapshot across its tables. Separate sources do not provide an atomic cross-database snapshot. Include trigger-maintained and audit tables when their contents are part of the approval; unobserved tables are outside the claim.

## Change a parent key

For an `ON UPDATE CASCADE` relationship, approve both the parent's identity change and the child's foreign-key change:

```json
{
  "source": "order_observation",
  "key": "id",
  "renames": {"order:old": "order:new"},
  "updates": {"line:L1": {"value": "new"}}
}
```

The parent row retains its other fields. The child retains its identity. Every affected child must be represented in the approval.

## Restrict what an actor can read

Use a database role that cannot bypass row-level security. An operator owns the tables and policies. The actor must not own them or hold superuser privileges.

```sql
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE orders FORCE ROW LEVEL SECURITY;
CREATE POLICY actor_tenant ON orders TO boundary_actor
USING (tenant = 'A') WITH CHECK (tenant = 'A');
```

Grant only the required operations. Do not grant the actor access to the verifier's broader observation view. Use a separate read-only verifier role. In the tested example, another tenant's rows are hidden, updates leave them unchanged, and inserts for another tenant are rejected.

A denied or filtered read does not change records. Record read attempts through the database's audit facilities and export them to protected storage. The local reproduction uses statement logging with synthetic data to demonstrate this separate evidence path. Statement logs can contain sensitive query text; production retention, access and redaction must be configured deliberately. Aivact's record verdict does not establish that no unauthorized read occurred.

## Acceptance checks

Before deployment, test a missing action, an exact action, a rollback, an extra deletion, a changed generated value and loss of observation permission. Test actor access separately with allowed and forbidden rows. Expected verification codes are 1 for a mismatch, 0 for a match and 2 when verification cannot be completed. Preserve the source permissions and binary version alongside the results.
