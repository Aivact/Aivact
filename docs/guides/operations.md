# Operations and trust boundaries

Use synthetic data for development. Put real configuration, credentials, observations,
baselines and reports outside the public source tree. A contract contains complete selected
baseline and expected values even when the returned report is a summary. Keep state on
protected/encrypted storage, define retention, and restrict backups and report access.
Aivact sends no telemetry. An MCP client may forward tool output to its model provider.

## Configuration

Configuration is strict JSON, validated against `schemas/config.schema.json` before state
creation. Paths `root` and `state` resolve relative to the configuration file. ConfigMap
symlinks are supported. Source files stay inside `root`; final source/state-file symlinks,
FIFOs and nonregular files are rejected. Use absolute source/state paths in deployments.
Every recipe selects a configured source and a string identity column. Updates target existing non-key fields. Explicit inserts, deletes and renames use the separate [record-operations contract](record-operations.md). At least one operation must be nonempty; conflicting identities are rejected.

The selected key must be a nonempty unique string on every row. Incomplete, duplicate or malformed observations cannot establish success. A valid empty observation is supported for record-operation contracts; update-only contracts reject it. Records may be reordered.
Every unrequested selected field and record must be preserved. CSV cells are strings;
SQLite integers/REAL values and HTTP numbers retain their JSON types. PostgreSQL NUMERIC
is a decimal string (including scale); dates/timestamps are ISO strings. Unsupported SQL
values such as binary blobs and unhandled PostgreSQL custom/composite types return unknown.
PostgreSQL JSON/JSONB preserves integer precision, and native arrays preserve dimensions.

## Bounds and credentials

| Boundary | Limit or rule |
| --- | --- |
| Configuration | 1,000,000 bytes, at most 100 sources and recipes |
| Observation | 5,000,000 serialized bytes and at most 10,000 records; empty only for record-operation contracts |
| Numeric token | At most 4,096 characters; arbitrary-precision integers within this bound |
| JSON nesting | At most 64 nested container levels |
| Stored envelope | 32,000,000 bytes |
| SQL columns | 1 to 100 unique safe identifiers; no configured SQL expressions |
| PostgreSQL/SQLite operation | 5-second context deadline; PostgreSQL statement timeout |
| HTTP source | 5-second default total deadline, configurable 0.05 to 30 seconds |
| HTTP service | 1 to 8 concurrent verifications, default 2; bounded headers/timeouts |

SQLite opens in `mode=ro`, enables query-only, and limits row/value length. Its driver
opens the validated path, so the operator must prevent concurrent directory/symlink
replacement by untrusted writers. PostgreSQL uses a read-only repeatable-read transaction;
provide a SELECT-only database role as a second independent control. Driver/network limits
bound accepted observations, not every allocation inside drivers; isolate the process and
apply OS/container memory/CPU limits when observing untrusted servers or complex views.

HTTP sources require HTTPS with certificate validation. For local synthetic tests only,
plain HTTP is allowed when explicitly enabled and the hostname is localhost/127.0.0.1/::1.
Configured URLs cannot contain credentials, query strings or fragments. Redirects, partial
responses, pagination headers, compressed responses and non-JSON media types are rejected.
Ambient proxy settings are ignored. Supply bearer credentials through the named environment
variable and, when needed, a configured CA file under the approved root. Source URLs/DSNs
are operator-approved; use network egress controls to restrict reachable hosts.

## State and consistency

Preparation writes mode-0600 files using an atomic no-overwrite hard link in a private
mode-0700 directory. Use a local filesystem supporting hard links. On Windows, operators
must configure equivalent ACLs; Go's POSIX permission bits do not establish Windows ACLs.
The source root and state must be outside the acting agent's writable trust domain. Runtime
MCP/HTTP processes should receive state read-only. A shared OS identity with unrestricted
write access to state defeats this boundary even if a tool says it is read-only.

File reads detect size/mtime changes while reading; this is not a filesystem snapshot.
Database transactions provide their own read consistency. HTTP completeness relies on the
endpoint's complete-array contract and rejection of advertised pagination. No current
connector proves that an external source is honest or that unselected data was unchanged.
Restart/recreate the verifier to load configuration updates. Old or incompatible stored
contracts return unknown, and no automatic migration edits their evidence.

Readiness checks directory availability/private state permissions, not connector health or
credential validity. Service shutdown allows in-flight requests a bounded grace period.
No automatic retries are performed; a caller retry makes a new observation. See
[deployment](deployment.md) for volumes, TLS and process isolation.

## Back up and recover prepared contracts

Stop preparation and verification before taking or restoring a state backup. Preserve the
matching configuration, original source paths, directory ownership and private file modes.
Keep backups outside the actor's writable domain and treat them as sensitive data. Record
expected task IDs and backup checksums in a separately controlled inventory. A checksum
confirms bytes only when the inventory is trusted; it does not establish origin or freshness.

Restore to the original configured paths and ownership. On POSIX systems, the state directory
must be mode 0700 and contract files mode 0600. Before reopening the service, confirm the
expected task inventory and verify a known synthetic task. Missing or damaged contracts
must block acceptance. Do not prepare a replacement contract after the actor's change to
conceal a missing baseline.

Restoring state does not restore business data. Verification rereads the current source;
collateral changes must still fail after a successful restore. An old backup may omit more
recent tasks, and the current format does not provide rollback detection, signed provenance
or a trusted timestamp. Apply retention and recovery controls appropriate to the deployment.
