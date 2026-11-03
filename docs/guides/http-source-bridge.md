# Connect another system through an HTTPS observation endpoint

An application can expose a fixed read-only endpoint that returns the complete records
Aivact should verify. This gives MySQL, MongoDB or another system an integration path
before a native connector exists. It is an application-managed bridge: the database
adapter, consistency guarantees and access controls remain your responsibility.

Aivact does not discover databases or accept an agent-selected query. The operator
configures the endpoint and approves the expected change before the actor starts.

```text
OPERATOR                         AIVACT                     BUSINESS SYSTEM
Approve recipe --> Prepare --> Read-only HTTPS endpoint --> Complete baseline
                                  |
                                  v
                            Protected contract

ACTOR ---------------------------------------------------> Approved write

OPERATOR                         AIVACT
Verify task ID ----------------> Fresh HTTPS observation --> Current records
                                  |
                            Compare with contract
                                  |
                           passed / failed / unknown
```


## Run a complete local example

Prerequisites: a Go toolchain matching `go.mod`, Python 3 for the small fixture commands,
and two terminals. Run from the Aivact checkout. No database, model account or real data
is required. The Go bridge uses only the standard library and has no write routes.
This is a same-user functional demo, not an actor sandbox.

In terminal 1:

```sh
go build -o bin/aivact ./cmd/aivact
go build -o bin/http-source-bridge ./tools/http-source-bridge
export AIVACT_BRIDGE_DEMO=$(mktemp -d /tmp/aivact-bridge.XXXXXX)
cp examples/http-source-bridge/config.json examples/http-source-bridge/products.json "$AIVACT_BRIDGE_DEMO/"
python3 - <<'PY'
import os, pathlib, secrets
p = pathlib.Path(os.environ['AIVACT_BRIDGE_DEMO']) / 'token'
p.write_text(secrets.token_urlsafe(32))
p.chmod(0o600)
print('Demo directory:', p.parent)
PY
./bin/http-source-bridge --data "$AIVACT_BRIDGE_DEMO/products.json" --token-file "$AIVACT_BRIDGE_DEMO/token"
```

The helper binds to `127.0.0.1:8875`. It prints no token or record values. Keep it running.
In terminal 2, set the directory to the path printed above, then prepare:

```sh
export AIVACT_BRIDGE_DEMO=/tmp/aivact-bridge.REPLACE_WITH_PRINTED_SUFFIX
export AIVACT_BRIDGE_TOKEN=$(cat "$AIVACT_BRIDGE_DEMO/token")
./bin/aivact --config "$AIVACT_BRIDGE_DEMO/config.json" validate-config
./bin/aivact --config "$AIVACT_BRIDGE_DEMO/config.json" prepare price-update > "$AIVACT_BRIDGE_DEMO/prepared.json"
AIVACT_TASK_ID=$(python3 -c 'import json,os; print(json.load(open(os.environ["AIVACT_BRIDGE_DEMO"]+"/prepared.json"))["task_id"])')
./bin/aivact --config "$AIVACT_BRIDGE_DEMO/config.json" verify "$AIVACT_TASK_ID"
```

Expected: `failed`, exit 1, because the price is still 10.00. Continue after this expected
failure; do not enable shell `set -e` around intentional failure examples.

Simulate the application's write by atomically replacing the synthetic snapshot:

```sh
python3 - <<'PY'
import json, os, pathlib
p = pathlib.Path(os.environ['AIVACT_BRIDGE_DEMO']) / 'products.json'
rows = json.loads(p.read_text())
rows[0]['price'] = '49.90'
temporary = p.with_suffix('.next')
temporary.write_text(json.dumps(rows))
temporary.replace(p)
PY
./bin/aivact --config "$AIVACT_BRIDGE_DEMO/config.json" verify "$AIVACT_TASK_ID"
```

Expected: `passed`, exit 0. The bridge reads the new complete file on each request;
Aivact compares it with the existing prepared contract, rather than preparing again.

Now change an unapproved field:

```sh
python3 - <<'PY'
import json, os, pathlib
p = pathlib.Path(os.environ['AIVACT_BRIDGE_DEMO']) / 'products.json'
rows = json.loads(p.read_text())
rows[1]['name'] = 'Unexpected rename'
temporary = p.with_suffix('.next')
temporary.write_text(json.dumps(rows))
temporary.replace(p)
PY
./bin/aivact --config "$AIVACT_BRIDGE_DEMO/config.json" verify "$AIVACT_TASK_ID"
```

Expected: `failed`, exit 1. Stop the bridge with Ctrl-C in terminal 1 and verify again:
expected `unknown`, exit 2. No observation means no acceptance. Unset
`AIVACT_BRIDGE_TOKEN` and remove only this temporary demo directory when finished.
The contracts contain baseline record values; keep them private.

## The wire contract

Request (the placeholder token below is illustrative, never embed a real token):

```http
GET /verification/products HTTP/1.1
Host: verification.example.com
Authorization: Bearer <read-token>
Accept: application/json
```

Complete successful response:

```http
HTTP/1.1 200 OK
Content-Type: application/json
Cache-Control: no-store

[
  {"id":"P001","price":"49.90","name":"Desk"},
  {"id":"P002","price":"20.00","name":"Chair"}
]
```

The array must contain the whole operator-approved observation scope. Stable, unique,
nonempty string identities are required. Preserve types: `"49.90"` and `49.90` are not
interchangeable. Avoid floats for monetary values. Include selected fields consistently;
a missing property and explicit `null` carry different meanings.

The current connector accepts at most 10,000 records and 5,000,000 response bytes. It
rejects redirects, non-200 responses, non-JSON content types, compression, and responses
with `Link` or `Content-Range` headers. A response like `{"items": [...], "next": ...}`
is not supported. Configure a bounded complete scope rather than silently truncating.
Buffer and validate the complete result before sending HTTP 200. On partial reads,
cursor errors or exceeded limits, return an error such as 503; never substitute `[]`.

The example exposes only GET at a fixed route. It rejects query strings and bodies,
requires a bearer token, bounds data and request handling, and returns generic errors.
It does not implement production rate limiting, identity federation, database reads,
or multi-tenant isolation.

## Put HTTPS in front for remote access

Use your organization's ingress or reverse proxy on the same host/network boundary.
Terminate TLS with a valid certificate, restrict who can reach the ingress, preserve the
Authorization header, disable caching and compression for this route, and proxy only
the fixed endpoint to the loopback listener. Keep the backend unreachable externally.
For a Kubernetes sidecar, containers in the same pod can share the loopback listener;
an ingress in a different pod cannot reach this loopback-only example directly. That
requires a separately secured adapter deployment, not changing the listener to public
HTTP without an access boundary. This guide does not claim a tested managed-cloud setup.

Replace the source configuration with:

```json
{
  "kind": "http",
  "url": "https://verification.example.com/verification/products",
  "token_env": "AIVACT_BRIDGE_TOKEN",
  "timeout_seconds": 5
}
```

Supply the real read token through the verifier's protected environment. For an internal
CA, add `"ca_file": "certificates/organization-ca.pem"`, relative to configured `root`.
There is no TLS-verification bypass. The HTTP connector does not follow redirects or
use environment HTTP proxies; allow direct network access to the approved host.

The bearer token authenticates Aivact to your observation endpoint. If you also run
Aivact's HTTP verification service, its client-authentication token is a separate secret
with a separate purpose. An actor must not be able to rewrite the endpoint, its data
selection, the recipe, or contract storage.

## Map MySQL or MongoDB into this endpoint

The following are adapter design examples, not implemented native connectors or tested
database drivers in this example. Replace `readProducts` in a separate application with
a reviewed database-specific adapter, using a read-only database identity.

| Source | Fixed observation mapping | Requirements before acceptance |
| --- | --- | --- |
| MySQL InnoDB | Select `id`, decimal `price`, and `name` from an operator-owned table/view. Serialize IDs and decimal amounts as strings. | One complete consistent read; SELECT-only permissions; exact decimal conversion; deadline; reject more than the configured bound. |
| MongoDB | Fixed collection/filter/projection; map `_id` to stable string `id`, Decimal128 `price` to an exact string, and selected `name`. | Snapshot strategy suitable for the actual topology; exhaust the cursor; reject cursor errors; define nested document/array handling. |
| Another service | Fixed read endpoint for a tenant or business batch selected by the operator. | Prove completeness and freshness; no agent-supplied URL, filter, SQL or tenant identity. |

For example, a MySQL adapter could use a fixed projection such as
`SELECT id, price, name FROM verification_products`. Use the driver's exact decimal
representation, not a floating-point conversion. Fetch at most the record limit plus
one, and return an error if the extra record exists. The MySQL documentation explains
[consistent reads under InnoDB isolation levels](https://dev.mysql.com/doc/refman/26.7/en/innodb-consistent-read.html).

A MongoDB adapter could project `_id`, `price` and `name`, then map them to the same
JSON shape. Do not assume an ordinary paged scan is a point-in-time snapshot. MongoDB's
[snapshot read-concern documentation](https://www.mongodb.com/docs/manual/reference/read-concern-snapshot/)
describes operation/topology requirements and transaction commit guarantees. Validate
those guarantees on the deployment you intend to support before trusting the bridge.

Both adapters must open a fresh observation for each HTTP request; retaining the
preparation snapshot would hide the actor's later changes. “Fresh” also requires an
authoritative source: a stale replica/cache can invalidate the integration's meaning.
Aivact cannot prove an endpoint is truthful merely because the JSON is well formed.

## What is covered and what is outside the scope?

Aivact compares all returned records and fields against the prepared expected result.
If a bridge returns one tenant's products, changes outside that tenant are unobserved.
If it returns a busy shared table, concurrent legitimate changes may cause failure.
Document the scope and coordinate the operation; do not ignore mismatches to get a pass.

This example verifies an approved update to existing records. Explicit inserts,
deletes and identity changes use the record-operations contract. Arbitrary SQL
selection and provider-specific cloud identity qualification remain separate work.
The actor performs writes through its business API or database identity; the
observation bridge must never become that write channel.

Run the example's boundary and real-verifier integration tests with:

```sh
go test -race ./tools/http-source-bridge
```

The tests cover complete reads, authentication, blocked writes/queries/bodies, unavailable
or malformed snapshots, initial failure, approved update, collateral change, wrong read
token and stopped service. They prove the file-backed bridge behavior, not database
vendor support or a hardened production deployment.

Approved inserts, deletes and identity changes are described in [record operations](record-operations.md). They use a separate versioned contract; existing update contracts retain their semantics.
