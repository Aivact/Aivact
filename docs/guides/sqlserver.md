# SQL Server connector

Aivact observes an operator-selected SQL Server table through a fixed SELECT in a snapshot transaction. Your application writes the business data with separate credentials. Aivact compares fresh observations with the prepared contract.

This connector requires SQL authentication, certificate-verified TLS, and database snapshot isolation. Unit tests exercise configuration, query construction, exact values and private failures. SQL Server Developer passed twelve fixture checks on a native x86-64 Azure Linux host, including certificate-verified TLS, restricted-reader write denial, exact decimal updates, collateral-change rejection, insertion, deletion, identity change, hostname-mismatch rejection and source outage. The live Go connector test also passed. This supersedes the earlier ARM-emulation-only runtime evidence. The connector remains experimental with the authentication, type and observation limits below; it does not provide controlled SQL Server writes or qualify Windows-hosted SQL Server.

## 1. Prepare the database

A database administrator enables snapshot isolation once in a test database:

```sql
ALTER DATABASE AivactDemo SET ALLOW_SNAPSHOT_ISOLATION ON;
```

In that database, create synthetic data:

```sql
CREATE TABLE dbo.products (
    id nvarchar(32) NOT NULL PRIMARY KEY,
    price decimal(18,2) NOT NULL,
    name nvarchar(100) NOT NULL
);
INSERT INTO dbo.products VALUES ('P001', 10.00, 'Desk'), ('P002', 20.00, 'Chair');
```

Provision a dedicated login through your secret-management process, map it to a database user called `aivact_reader`, then grant only the selected object:

```sql
GRANT SELECT ON OBJECT::dbo.products TO aivact_reader;
DENY INSERT, UPDATE, DELETE ON OBJECT::dbo.products TO aivact_reader;
```

Do not assign this user `db_owner`, server administration, impersonation or schema-altering permissions. SQL Server does not support the driver's read-only transaction flag; permissions enforce the write boundary. ApplicationIntent=ReadOnly alone is not a permission boundary.

## 2. Supply the connection secret

Set `AIVACT_SQLSERVER_DSN` through your secret manager or a non-echoing local prompt. Its shape is:

```text
sqlserver://aivact_reader:URL_ENCODED_PASSWORD@sql.example.internal:1433?database=AivactDemo&encrypt=true&TrustServerCertificate=false
```

The server certificate must chain to a trusted CA and match the host. An operator may supply `certificate=/absolute/path/ca.pem` and `hostNameInCertificate=expected.name` in the secret URL when needed. Certificate paths are trusted operator inputs. Never place credentials in the JSON config, command history, screenshots, bug reports or source control.

Only `database`, `encrypt`, `TrustServerCertificate`, `certificate` and `hostNameInCertificate` URL parameters are accepted. Named instances, driver logging, password-changing parameters, plaintext TLS modes and skipped certificate validation are rejected. Managed identity/Entra authentication is not implemented.

## 3. Configure the approved change

Save `config.json` with absolute paths appropriate to your machine:

```json
{
  "root": "/workspace/data",
  "state": "/workspace/private-state",
  "sources": {
    "products": {
      "kind": "sqlserver",
      "dsn_env": "AIVACT_SQLSERVER_DSN",
      "schema": "dbo",
      "table": "products",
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

Ensure the root and protected state directories exist. Identifiers accept letters, digits and underscores, beginning with a letter or underscore, with a maximum of 63 characters. Schema defaults to `dbo`. Arbitrary SQL is not accepted. The selected table and columns define the observation boundary; concurrent changes elsewhere in that boundary can fail verification.

## 4. Prepare, act, verify

```sh
aivact --config config.json prepare price-update
# Save the returned task ID. Verify before editing: expected failed.
aivact --config config.json verify TASK_ID
```

Using the application's write credential, perform:

```sql
UPDATE dbo.products SET price = 49.90 WHERE id = 'P001';
```

Then run the same verify command. Expected: `passed`, CLI exit 0. Change P002's name with the writer and verify again: expected `failed`, exit 1. Stop access to SQL Server or disable snapshot isolation: expected `unknown`, exit 2. Do not accept a task when observation is unknown.

Repeat the acceptance flow using the real deployment's TLS, permissions and network policy before production use. Confirm an UPDATE attempted with the reader credential is denied. Use temporary synthetic data for these checks.

## Representation and operational limits

- Decimal, numeric and money values are exact strings, including stored scale. Use `"49.90"` for decimal(18,2), not a floating-point JSON value.
- Integers retain exact JSON integer values; bit is boolean; finite float/real values use JSON numbers.
- Character data remains text, including whitespace; supported SQL NULL values become JSON null.
- Dates use `YYYY-MM-DD`; times and timestamps preserve fractional precision. Only datetimeoffset includes a timezone offset.
- Binary, UUID/uniqueidentifier, XML, spatial and variant types are rejected. Exclude unsupported columns or expose a deliberately defined HTTP bridge representation.
- Each observation has a five-second context, a 10,000-row limit and a 5 MB canonical-output limit. The SELECT requests one additional row so excess data is rejected instead of silently truncated. The driver may allocate a single large field before Aivact can reject it; output limits are not a process-memory ceiling.
- Snapshot isolation provides one consistent observation. It does not make the separate preparation and later verification a single transaction, freeze writers or roll back an incorrect action.
- Connection and server errors are returned as generic observation failures without connection secrets or SQL error text.

## Deployment

For containers, inject the DSN at runtime and mount the CA through controlled configuration. For Kubernetes, project secrets only into the verifier and operator workloads; keep contract storage read-only in the verifier. Run the application actor with different credentials and no contract access. SQL Server container architecture and supported host requirements must be checked for the selected release; the ARM laptop lab does not establish x86 SQL Server runtime compatibility.

Official references: [Microsoft Go driver](https://github.com/microsoft/go-mssqldb), [TLS configuration](https://learn.microsoft.com/en-us/sql/connect/golang/encryption-certificates?view=sql-server-ver17), [snapshot transactions](https://learn.microsoft.com/en-us/sql/connect/golang/transactions?view=sql-server-ver17).

## Native runtime evidence

The native fixture used product revision `710399d` and the SQL Server 2022 container image
`sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718`.
The fixture reported `x86_64`, used a verified private test CA, and removed its SQL Server
container after the checks. Microsoft documents Linux Intel/AMD x86-64 as the supported
container architecture; [emulation is not a supported substitute](https://learn.microsoft.com/en-us/sql/linux/containers/deploy?view=sql-server-ver16).
These bounded checks do not establish production capacity, availability or every SQL data type.
