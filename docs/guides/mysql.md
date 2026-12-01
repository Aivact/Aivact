# MySQL and MariaDB

Aivact observes an explicitly configured InnoDB table using a read-only,
repeatable-read transaction. The acting application uses its own write connection.
Preparation stores the baseline; verification observes the table again and checks
it against the approved expected state.

Source builds require MySQL 8.0 or later, or MariaDB 10.11 or later.
The connector keeps numeric `TINYINT` handling and rejects unsupported binary types.

## Local demonstration

Prerequisites: Docker, a built `bin/aivact`, and a POSIX shell. This example creates
an isolated synthetic MySQL 8.4 database. Port 53306 must be free. The example
passwords are public fixture values, never use them for a real database.

```sh
docker run -d --name aivact-mysql-demo -p 127.0.0.1:53306:3306 \
  -e MYSQL_ROOT_PASSWORD=fixture-root-only -e MYSQL_DATABASE=aivact_fixture mysql:8.4
```

Wait until this succeeds before continuing:

```sh
docker exec -e MYSQL_PWD=fixture-root-only aivact-mysql-demo mysqladmin -uroot ping
```

Create the table and separate identities:

```sh
docker exec -i -e MYSQL_PWD=fixture-root-only aivact-mysql-demo mysql -uroot aivact_fixture <<'SQL'
CREATE TABLE products (id VARCHAR(40) PRIMARY KEY, price DECIMAL(10,2) NOT NULL, name VARCHAR(100) NOT NULL) ENGINE=InnoDB;
INSERT INTO products VALUES ('P001',10.00,'Desk'),('P002',20.00,'Chair');
CREATE USER 'aivact_reader'@'%' IDENTIFIED BY 'fixture-reader-only';
CREATE USER 'aivact_actor'@'%' IDENTIFIED BY 'fixture-actor-only';
GRANT SELECT ON aivact_fixture.products TO 'aivact_reader'@'%';
GRANT SELECT, UPDATE(price) ON aivact_fixture.products TO 'aivact_actor'@'%';
SQL
export AIVACT_MYSQL_DSN='aivact_reader:fixture-reader-only@tcp(127.0.0.1:53306)/aivact_fixture'
export AIVACT_MYSQL_DEMO=$(mktemp -d /tmp/aivact-mysql.XXXXXX)
cat > "$AIVACT_MYSQL_DEMO/config.json" <<'JSON'
{
  "root": ".",
  "state": "state",
  "sources": {
    "products": {
      "kind": "mysql",
      "dsn_env": "AIVACT_MYSQL_DSN",
      "table": "products",
      "columns": ["id", "price", "name"],
      "allow_loopback_plaintext": true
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
JSON
./bin/aivact --config "$AIVACT_MYSQL_DEMO/config.json" prepare price-update
```

Copy the returned `task_id` into `AIVACT_TASK_ID`:

```sh
AIVACT_TASK_ID='paste-returned-task-id'
./bin/aivact --config "$AIVACT_MYSQL_DEMO/config.json" verify "$AIVACT_TASK_ID"
```

Expected: `failed`, exit 1, because the actor has not updated the price. Perform the
approved action using the actor identity:

```sh
docker exec -e MYSQL_PWD=fixture-actor-only aivact-mysql-demo mysql -uaivact_actor aivact_fixture \
  -e "UPDATE products SET price=49.90 WHERE id='P001'"
./bin/aivact --config "$AIVACT_MYSQL_DEMO/config.json" verify "$AIVACT_TASK_ID"
```

Expected: `passed`, exit 0. Setting `price=49.99` produces `failed`. Stopping the
container produces `unknown`, exit 2. A verifier read credential attempting UPDATE
must be rejected by MySQL; verify this permission boundary before production use.
Clean up with `docker rm -f -v aivact-mysql-demo`, then remove the private temporary
fixture directory after reviewing its path. For MariaDB, use a reviewed MariaDB
image, its `MARIADB_ROOT_PASSWORD`/`MARIADB_DATABASE` startup variables, the `mariadb`
client command, and source kind `mariadb`; the table and role SQL are equivalent.

## Production configuration

Use an environment variable supplied by your secret manager:

```text
reader:YOUR_SECRET@tcp(db.internal.example:3306)/business?tls=true
```

Remove `allow_loopback_plaintext`. Verified TLS 1.2 or newer is required for TCP;
`tls=skip-verify` and `tls=preferred` are rejected. With a private CA, configure
`"ca_file": "certificates/mysql-ca.pem"` relative to the configured root. The
certificate must match the DSN hostname. Unix sockets with absolute paths are
also supported and depend on filesystem permissions. Plaintext TCP is available
only for an explicitly opted-in numeric loopback address, never a hostname.

DSNs accept only connection credentials, address, database and optional
`tls=true` or `tls=false`. Arbitrary driver options/session variables are rejected.
Aivact fixes the session time zone to UTC and uses five-second observation bounds.
Table/column names are validated identifiers, never arbitrary SQL. Use a
SELECT-only database role; keep credentials and contracts out of the actor's reach.

## Value and consistency rules

| MySQL/MariaDB value | Observation representation |
| --- | --- |
| Integer, including unsigned BIGINT | Exact JSON number |
| DECIMAL | String preserving scale, e.g. `"49.90"` |
| Date/time | Database text; TIMESTAMP observed with UTC session |
| Character data | UTF-8 JSON string |
| SQL NULL | JSON null |
| MySQL native JSON | Strictly decoded JSON with exact numbers |
| MariaDB JSON alias | Text, because the server exposes LONGTEXT metadata |
| Binary, BIT, geometry, vector | Unsupported: observation cannot establish a result |

Booleans stored as TINYINT are numbers, not JSON booleans. Unsupported values are
not silently converted. Only InnoDB base tables are accepted; views and
nontransactional engines are rejected. The connector reads at most 10,001 rows to
detect a 10,000-row limit and enforces the common 5 MB observation limit. These
output bounds do not constitute a hard process-memory limit against a malicious
server sending an oversized individual protocol packet.

A snapshot is consistent within each observation, not across the whole actor
workflow. Concurrent changes in the observed record set are detectable changes;
they are not automatically attributed to the actor. A successful result says
nothing about unselected columns, other tables, replication lag or later writes.
Route observations to an authoritative writer endpoint when read replicas lag.

## Tests

The unit suite exercises connection policy, identifier safety, decimal/integer/JSON
fidelity, unsupported types and sanitized failures. An opt-in integration test
`TestMySQLLiveObservation` uses `AIVACT_MYSQL_TEST_DSN` and a temporary fixture,
never a production database. See the [database validation record](../quality/database-validation.md) for tested
versions and remaining managed-service qualification.

Driver: [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql), pinned by
`go.mod`. TLS downgrade behavior is documented in its official README.

### Reproduce the connector integration suite

Use a fresh temporary database for this suite (the tutorial above has two rows;
this suite expects one). As its fixture administrator, execute:

```sql
CREATE TABLE products(id VARCHAR(40) PRIMARY KEY,price DECIMAL(10,2),name VARCHAR(100)) ENGINE=InnoDB;
INSERT INTO products VALUES('P001',49.90,'Desk');
CREATE TABLE nontransactional LIKE products;
ALTER TABLE nontransactional ENGINE=MyISAM;
CREATE VIEW product_view AS SELECT * FROM products;
CREATE TABLE typed_values(id VARCHAR(40),large_n BIGINT UNSIGNED,moment DATETIME(6),doc JSON,optional_value VARCHAR(10)) ENGINE=InnoDB;
INSERT INTO typed_values VALUES('P001',18446744073709551615,'2026-01-02 03:04:05.123456','{"n":9007199254740993}',NULL);
CREATE TABLE binary_values(id VARCHAR(40),payload BLOB) ENGINE=InnoDB;
INSERT INTO binary_values VALUES('P001',X'FF00');
CREATE TABLE too_many(id INT PRIMARY KEY) ENGINE=InnoDB;
CREATE TABLE digits(n INT) ENGINE=InnoDB;
INSERT INTO digits VALUES(0),(1),(2),(3),(4),(5),(6),(7),(8),(9);
INSERT INTO too_many
  SELECT a.n+10*b.n+100*c.n+1000*d.n
  FROM digits a CROSS JOIN digits b CROSS JOIN digits c CROSS JOIN digits d;
INSERT INTO too_many VALUES(10000);
DROP TABLE digits;
```

Grant a dedicated reader SELECT access to these fixture tables and export its
connection as `AIVACT_MYSQL_TEST_DSN`. Then run:

```sh
go test -race ./internal/connectors -run MySQL -count=1 -v
```

This includes real engine/view rejection, unsigned BIGINT and JSON precision,
DATETIME microseconds, NULL fidelity, row-limit enforcement and binary rejection.
Without the explicit environment variable, live tests are reported as skipped.
