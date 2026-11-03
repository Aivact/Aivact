# Runnable database quickstarts

Run these POSIX-shell examples from the main Aivact checkout after building `bin/aivact`.
They use synthetic data, Python 3's standard library and temporary local state. They do
not connect to an existing database. Windows users can run these shell examples in a
separately reviewed WSL development environment; native Windows behavior needs its own tests.

## SQLite: create, prepare, act, verify

The fixture uses TEXT values deliberately: CSV/string `"49.90"` and numeric `49.90`
have different meanings. The actor writes through Python SQLite; Aivact only reads.

```sh
export AIVACT_SQLITE_DEMO=$(mktemp -d /tmp/aivact-sqlite.XXXXXX)
python3 - <<'PY'
import json, os, pathlib, sqlite3
root = pathlib.Path(os.environ['AIVACT_SQLITE_DEMO'])
with sqlite3.connect(root / 'products.db') as db:
    db.execute('CREATE TABLE products (id TEXT PRIMARY KEY, price TEXT NOT NULL, name TEXT NOT NULL)')
    db.executemany('INSERT INTO products VALUES (?, ?, ?)', [('P001', '10.00', 'Desk'), ('P002', '20.00', 'Chair')])
config = {'root': '.', 'state': 'state', 'sources': {'products': {'kind': 'sqlite', 'path': 'products.db', 'table': 'products', 'columns': ['id', 'price', 'name']}}, 'recipes': {'price-update': {'source': 'products', 'key': 'id', 'updates': {'P001': {'price': '49.90'}}}}}
(root / 'config.json').write_text(json.dumps(config))
PY
./bin/aivact --config "$AIVACT_SQLITE_DEMO/config.json" validate-config
./bin/aivact --config "$AIVACT_SQLITE_DEMO/config.json" prepare price-update > "$AIVACT_SQLITE_DEMO/prepared.json"
AIVACT_TASK_ID=$(python3 -c 'import json,os; print(json.load(open(os.environ["AIVACT_SQLITE_DEMO"]+"/prepared.json"))["task_id"])')
./bin/aivact --config "$AIVACT_SQLITE_DEMO/config.json" verify "$AIVACT_TASK_ID"
```

The last command intentionally exits 1 with `failed`: no update has occurred. Continue
in the same shell (do not enable `set -e` around an expected failing demonstration):

```sh
python3 - <<'PY'
import os, sqlite3
with sqlite3.connect(os.environ['AIVACT_SQLITE_DEMO'] + '/products.db') as db:
    db.execute('UPDATE products SET price=? WHERE id=?', ('49.90', 'P001'))
PY
./bin/aivact --config "$AIVACT_SQLITE_DEMO/config.json" verify "$AIVACT_TASK_ID"
```

Expected: `passed`, exit 0. Now seed a collateral change, then an unavailable source:

```sh
python3 - <<'PY'
import os, sqlite3
with sqlite3.connect(os.environ['AIVACT_SQLITE_DEMO'] + '/products.db') as db:
    db.execute('UPDATE products SET name=? WHERE id=?', ('Unexpected rename', 'P002'))
PY
./bin/aivact --config "$AIVACT_SQLITE_DEMO/config.json" verify "$AIVACT_TASK_ID"
mv "$AIVACT_SQLITE_DEMO/products.db" "$AIVACT_SQLITE_DEMO/products.unavailable"
./bin/aivact --config "$AIVACT_SQLITE_DEMO/config.json" verify "$AIVACT_TASK_ID"
```

Expected outcomes are `failed`/1 and then `unknown`/2. Remove only the temporary
`AIVACT_SQLITE_DEMO` directory when finished. Prepared state contains record values;
do not publish it. The shell and actor share an OS identity here: this demonstrates
behavior, not a hardened actor sandbox.

## PostgreSQL: a temporary cluster with separate roles

Prerequisites: native `initdb`, `pg_ctl`, `createdb` and `psql` on PATH. Run as an ordinary
user, not root. This creates a new private directory, disables TCP listeners, rejects
host authentication and permits local socket connections only within that mode-0700
directory. It never uses your default PostgreSQL service. Trust authentication below
is only for this temporary, same-user synthetic fixture; real deployments need their
own authenticated identities and protected network boundary.

```sh
export AIVACT_PG_DEMO=$(mktemp -d /tmp/aivact-pg.XXXXXX)
initdb -D "$AIVACT_PG_DEMO/data" --auth-local=trust --auth-host=reject --username=lab_admin --no-locale --encoding=UTF8 > "$AIVACT_PG_DEMO/init.log"
pg_ctl -D "$AIVACT_PG_DEMO/data" -l "$AIVACT_PG_DEMO/server.log" -o "-h '' -k $AIVACT_PG_DEMO -p 55439" -w start
createdb -h "$AIVACT_PG_DEMO" -p 55439 -U lab_admin aivact_fixture
psql -X -v ON_ERROR_STOP=1 -h "$AIVACT_PG_DEMO" -p 55439 -U lab_admin -d aivact_fixture <<'SQL'
REVOKE ALL ON DATABASE aivact_fixture FROM PUBLIC;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
CREATE ROLE aivact_reader LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION;
CREATE ROLE aivact_actor LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION;
GRANT CONNECT ON DATABASE aivact_fixture TO aivact_reader, aivact_actor;
GRANT USAGE ON SCHEMA public TO aivact_reader, aivact_actor;
CREATE TABLE products (id TEXT PRIMARY KEY, price NUMERIC(10,2) NOT NULL, name TEXT NOT NULL);
INSERT INTO products VALUES ('P001', 10.00, 'Desk'), ('P002', 20.00, 'Chair');
GRANT SELECT ON products TO aivact_reader, aivact_actor;
GRANT UPDATE (price) ON products TO aivact_actor;
ALTER ROLE aivact_reader SET default_transaction_read_only = on;
SQL
export AIVACT_POSTGRES_DSN="host=$AIVACT_PG_DEMO port=55439 user=aivact_reader dbname=aivact_fixture sslmode=disable"
python3 - <<'PY'
import json, os, pathlib
root = pathlib.Path(os.environ['AIVACT_PG_DEMO'])
config = {'root': '.', 'state': 'state', 'sources': {'products': {'kind': 'postgres', 'dsn_env': 'AIVACT_POSTGRES_DSN', 'table': 'products', 'columns': ['id', 'price', 'name']}}, 'recipes': {'price-update': {'source': 'products', 'key': 'id', 'updates': {'P001': {'price': '49.90'}}}}}
(root / 'config.json').write_text(json.dumps(config))
PY
./bin/aivact --config "$AIVACT_PG_DEMO/config.json" prepare price-update > "$AIVACT_PG_DEMO/prepared.json"
AIVACT_TASK_ID=$(python3 -c 'import json,os; print(json.load(open(os.environ["AIVACT_PG_DEMO"]+"/prepared.json"))["task_id"])')
psql -X -v ON_ERROR_STOP=1 -h "$AIVACT_PG_DEMO" -p 55439 -U aivact_actor -d aivact_fixture -c "UPDATE products SET price=49.90 WHERE id='P001'"
./bin/aivact --config "$AIVACT_PG_DEMO/config.json" verify "$AIVACT_TASK_ID"
```

Expected: `passed`, exit 0. PostgreSQL NUMERIC preserves scale as a JSON string, matching
`"49.90"` in the approved recipe. Independently confirm the reader cannot write:

```sh
psql -X -v ON_ERROR_STOP=1 -h "$AIVACT_PG_DEMO" -p 55439 -U aivact_reader -d aivact_fixture -c "UPDATE products SET price=1 WHERE id='P001'"
```

Expected: database error and nonzero exit. The reader has neither UPDATE permission nor
a writable default transaction. The actor has price-column UPDATE only, not schema or
role-management permission. It still could make a wrong price change; Aivact detects
that from the contract rather than trusting SQL privileges as proof of correctness.

Stop this exact cluster, verify that unavailable evidence is unknown, then clean up:

```sh
pg_ctl -D "$AIVACT_PG_DEMO/data" -m fast -w stop
./bin/aivact --config "$AIVACT_PG_DEMO/config.json" verify "$AIVACT_TASK_ID"
unset AIVACT_POSTGRES_DSN
```

Expected: `unknown`, exit 2 after the stop. Remove only the temporary `AIVACT_PG_DEMO`
directory after confirming the cluster stopped. If interrupted, use the same scoped
`pg_ctl -D ... stop` command; do not stop your machine's default PostgreSQL service.
