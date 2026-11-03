# Approved record operations

Aivact independently verifies approved inserts, deletes and identity changes as well as existing-field updates. The verifier reads business data; your application or the separately configured [controlled execution service](controlled-writes.md) performs the writes. A matching final state does not establish who made a change or whether unauthorized reads occurred.

## Define the expected result

A recipe may contain `updates`, `inserts`, `deletes` and `renames`. At least one nonempty operation is required. Each identity can participate in only one operation. Rename destinations and inserted identities must be absent from the baseline. Swaps, chained renames and delete-and-reinsert combinations are rejected. A rename preserves every non-key field; perform a separately approved task if those fields also need to change.

```json
{
  "root": ".",
  "state": ".aivact",
  "sources": {"products": {"kind": "csv", "path": "products.csv"}},
  "recipes": {
    "catalog-change": {
      "source": "products",
      "key": "id",
      "updates": {"P001": {"price": "49.90"}},
      "inserts": [{"id": "P003", "price": "15.00", "name": "Lamp"}],
      "deletes": ["P002"],
      "renames": {"P004": "P005"}
    }
  }
}
```

Preparation requires P001, P002 and P004 to exist, and P003 and P005 to be absent. Exact inserted records include every field exposed by the source. Preallocate IDs and supply known expected values; wildcard timestamps, unknown generated IDs and automatic acceptance of defaults are not implemented. No column should be hidden merely to conceal an unexpected change.

## Run the example

Save the JSON above as `config.json` in a temporary directory and create `products.csv`:

```csv
id,price,name
P001,10.00,Desk
P002,20.00,Chair
P004,30.00,Shelf
```

With the installed CLI:

```sh
aivact --config config.json validate-config
aivact --config config.json prepare catalog-change
```

Copy the returned `task_id`. Have the acting application apply the approved change. For this synthetic file example, replace the file contents with:

```csv
id,price,name
P001,49.90,Desk
P003,15.00,Lamp
P005,30.00,Shelf
```

Then run:

```sh
aivact --config config.json verify TASK_ID
```

The report should contain `"status":"passed"` and `"status_code":0`. Change Desk to another name and verify the same task: the result must be failed/1. Remove or corrupt the source: unknown/2. Do not prepare again to disguise a failed original task.

## Stable numeric verdicts

| Status | status_code | Consumer behavior |
| --- | --- | --- |
| passed | 0 | May accept the observed result within the configured scope |
| failed | 1 | Block acceptance and inspect mismatches |
| unknown | 2 | Block acceptance until valid evidence is available |

The shared verifier returns numeric codes through CLI, Go, REST and MCP. The report schema permits older reports without `status_code`; new reports always provide it. The schema rejects contradictory text/numeric pairs. Unknown status strings map to code 2 in the Go helper. HTTP status is separate: HTTP 200 means a report was returned. Authentication or invalid requests can be rejected before a report exists. CLI errors also exit 2 and are not necessarily verification reports.

## Empty sources and compatibility

Update-only recipes retain schema 2 and `exact-update/1`, including rejection of a completely empty source observation. Recipes using inserts, deletes or renames use schema 3 and `exact-records/1`. They accept a structurally valid, successfully read empty source so an empty-table insert or delete-all can be checked. An empty CSV still needs a valid header; an empty HTTP body is not a valid empty array. Missing sources, invalid data and failed reads remain unknown.

New readers support both contract versions. Old readers must reject version 3. Upgrade consumers and schema validators before preparing version 3 tasks. Existing prepared contracts are never silently rewritten. Keep compatible binaries and protected state backups for rollback.

Record operation counters describe completed and incomplete insert/delete/rename expectations. Field counters describe records retaining the same identity. Missing/extra counters describe divergence from the expected final set. Counts do not establish causation or operation history.

## Scope and permissions

If selection is configured, it must contain all old and new identities affected by the recipe. Selection is applied after source reading and is not a read-access restriction. Use a restricted database view, row-level security or a controlled endpoint when records must never be accessible to an identity. The verifier's read credentials and actor's write credentials need separate policies.

Changes outside observed columns or selected records are not verified. Cascades can be verified when all affected tables are represented in one consistent observation view. Cross-source transactions, database freshness and unauthorized read detection need their own controls. See [production controls](production-controls.md) and [agent access boundaries](agent-access-boundaries.md).

See [generated values and related records](related-records.md) for reserved values, parent/child cascades and access-control examples.
