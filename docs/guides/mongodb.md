# Verify updates in MongoDB

Aivact observes an operator-selected collection through a snapshot session. MongoDB 5.0 or newer with a replica set or supported sharded cluster is required. Standalone servers that cannot provide snapshot reads fail closed. A failed observation produces `unknown`; Aivact does not weaken consistency and retry a normal read.

## Connection configuration

Supply the URI through your secret manager or shell environment. Do not commit credentials. Production connections require verified TLS 1.2 or later using the system trust store. The URI admits only `authSource`, `replicaSet`, and `directConnection` options. Insecure TLS options, certificate file paths, and alternate authentication mechanisms in URI options are rejected. SRV addresses are accepted with TLS.

```json
{
  "root": "/workspace/data",
  "state": "/workspace/private-state",
  "sources": {
    "products": {
      "kind": "mongodb",
      "uri_env": "AIVACT_MONGODB_URI",
      "database": "catalog",
      "collection": "products",
      "columns": ["id", "price", "name"]
    }
  },
  "recipes": {
    "price-update": {
      "source": "products",
      "key": "id",
      "updates": {"P001": {"price": "49.90"}}
    }
  }
}
```

Use a separate string application identifier such as `id`. The default MongoDB `_id` is excluded unless selected; ObjectID is not silently converted to a string. Selected fields may contain JSON-compatible strings, booleans, nulls, finite numbers, nested documents and arrays. Array order matters. Duplicate BSON document keys, BSON dates, ObjectIDs, binary values, Decimal128 and other special BSON types are rejected. Select a JSON-compatible view or use the HTTP source bridge if these types are necessary. Monetary values in the example are explicit decimal strings.

Reads cover the entire projected collection, bounded to 10,000 records and 5 MB of canonical JSON. Selected top-level column names cannot contain `.` or `$`; a selected embedded document is compared in full. Unselected fields are outside the contract. Concurrent unrelated changes in the observed collection may cause failure. No writes, arbitrary queries, JavaScript, aggregation pipelines or repair operations are issued by the connector.

## Limit verification to approved IDs

The source may optionally include `"selection": {"key": "id", "values": ["P001"]}`. The operator freezes this selection into the prepared contract. Aivact still reads and validates the complete bounded collection, then compares only those selected records. This is not query pushdown: it does not make an oversized collection acceptable. Changes to P002 are outside the contract when only P001 is selected; omit selection when those changes must be detected. Include the selected identity field in `columns` and use the same identity key in the recipe.

## Local replica-set example

This isolated local example binds only loopback. It intentionally has no authentication and must never be exposed on another interface or reused as production configuration.

```sh
docker run -d --name aivact-mongo-demo \
  -p 127.0.0.1:27028:27017 mongo:8.0 \
  --replSet rs0 --bind_ip_all
docker exec aivact-mongo-demo mongosh --quiet --eval \
  'rs.initiate({_id:"rs0",members:[{_id:0,host:"localhost:27017"}]})'
# Wait until this reports true before inserting or preparing.
docker exec aivact-mongo-demo mongosh --quiet --eval 'db.hello().isWritablePrimary'
docker exec aivact-mongo-demo mongosh --quiet --eval \
  'db.getSiblingDB("catalog").products.insertMany([{id:"P001",price:"10.00",name:"Desk"},{id:"P002",price:"20.00",name:"Chair"}])'
export AIVACT_MONGODB_URI='mongodb://127.0.0.1:27028/?replicaSet=rs0'
```

For this local fixture only, add `"allow_loopback_insecure": true` to the source configuration. This requires a numeric loopback address and forces a direct connection. Production does not use this flag.

```sh
aivact --config config.json prepare price-update
# Copy task_id from the returned JSON.
aivact --config config.json verify TASK_ID
# Expected: failed, because no update has occurred.
docker exec aivact-mongo-demo mongosh --quiet --eval \
  'db.getSiblingDB("catalog").products.updateOne({id:"P001"},{$set:{price:"49.90"}})'
aivact --config config.json verify TASK_ID
# Expected: passed.
docker exec aivact-mongo-demo mongosh --quiet --eval \
  'db.getSiblingDB("catalog").products.updateOne({id:"P002"},{$set:{name:"Unexpected"}})'
aivact --config config.json verify TASK_ID
# Expected: failed, collateral change.
docker stop aivact-mongo-demo
aivact --config config.json verify TASK_ID
# Expected: unknown, unavailable source.
docker rm aivact-mongo-demo
```

## Production permissions

Enforce read-only access in MongoDB, not just in Aivact. Provision the verifier with a collection-specific role granting only `find` on the approved collection (or a reviewed database `read` role when broader visibility is intended). Provision the acting application with separate write credentials. The agent must not control the URI, source configuration or protected contracts. An administrator can create a least-privilege role with:

```javascript
use catalog
db.createRole({role:"aivactProductsReader", privileges:[
  {resource:{db:"catalog",collection:"products"},actions:["find"]}
], roles:[]})
// Create the service identity using your normal secret provisioning process.
```

Granting write access does not make verification more capable. The connector cannot guarantee that credentials supplied by an operator are read-only; database authorization must enforce that boundary.

## Validation and limitations

The unit suite checks unsafe URI rejection, TLS defaults, loopback restrictions, numeric precision, BSON special-type rejection and duplicate keys. The opt-in integration test uses `AIVACT_TEST_MONGO_URI` against a temporary replica set with database `aivact_lab`, collection `products`, and two JSON-compatible fixture records. It checks snapshot reads, unsupported selected ObjectID rejection and cancelled reads. Adding `AIVACT_TEST_MONGO_WRITES=1` enables a separate temporary-collection test for multi-batch completeness, exact 64-bit integer preservation and rejection of 10,001 records. Both integration tests passed against the local MongoDB 8.0 replica set with the Go race detector; the temporary bounds collection is removed afterward. The CLI prepare → unchanged failure → approved update pass → collateral failure → repair pass → unavailable unknown workflow was also executed. A separate authenticated replica set verified successful observation with a collection-specific `find` role and server rejection of writes with that identity. Managed Atlas, sharded deployments, TLS certificate rotation and replica failover require separate environment validation before claiming support for a specific deployment.

See [MongoDB snapshot read concern](https://www.mongodb.com/docs/manual/reference/read-concern-snapshot/) and [Go driver connection options](https://www.mongodb.com/docs/drivers/go/current/connect/connection-options/).
