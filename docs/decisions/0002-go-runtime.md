# ADR 0002: Go runtime and contract format

Status: accepted for 0.1.0-alpha.2. Complements the trust boundaries in ADR 0001.

## Decision

Implement Aivact in Go. Maintain
one module with a public engine, internal connectors/adapters and three command binaries.
Use the official MCP Go SDK, pgx for PostgreSQL, modernc SQLite for CGO-free builds and
embedded JSON Schema 2020-12 validation. Use standard-library HTTP, cancellation contexts,
concurrency controls and Go race/fuzz/vulnerability tooling. Dependencies are pinned in
`go.mod`/`go.sum`; no runtime plugin download or arbitrary SQL/URL interface is introduced.

Go provides standalone distribution and efficient concurrency. Language choice alone does not establish security or faster network/database
operations. Performance claims require matched workload measurements.

## Compatibility

- Keep command/environment names, configuration schema 1, report schema 1, rule
  `exact-update/1`, recipe semantics, `verify_task`, HTTP paths and CLI verdict exit codes.
- Expose a Go API and language-independent CLI/MCP/HTTP integrations.
- Contract schema **2** requires `canonicalization: "aivact-json/2"`. Version 1 returns
  unknown with an unsupported-version message; no silent rehashing.
- The record-operation extension uses contract schema **3**, `exact-records/1` and the same canonicalization. Update-only recipes retain schema 2. Older readers reject schema 3; rollback must preserve a compatible executable for those tasks.
- Prepare a new contract before new actor work. Preserve existing evidence separately.
- Verification-only CLI/MCP/HTTP instances require an existing state directory; only
  operator preparation creates it. ConfigMap and token-file symlinks resolve to regular files.

`aivact-json/2` sorts object keys by Go's UTF-8 string order, uses deterministic JSON string
escaping with HTML escaping disabled, preserves integers of arbitrary precision within the 4,096-character token bound and distinguishes
decimal/exponent binary64 numbers from integer tokens. Binary64 numbers use shortest Go
formatting with `.0` appended when integral and written without an exponent. Arrays retain
order; object order is irrelevant. This is a versioned internal format, **not RFC 8785**.
Numeric rounding
within binary64 follows that representation; decimal precision requirements should use
strings, as PostgreSQL NUMERIC already does. Invalid UTF-8, unpaired surrogate escapes,
duplicate keys, nonfinite/overflow floats and nesting beyond the documented bound are rejected.

HTTP observations explicitly reject content encoding. SQLite uses a context deadline plus
length limits. PostgreSQL JSON/JSONB uses strict decoding, retaining integer precision; native arrays
retain dimensions. Unsupported binary/custom/composite values return unknown. Report/preparation timestamps use Go's RFC3339 formatting; consumers must parse those
timestamps rather than comparing their string layouts. PostgreSQL date/timestamp values
retain ISO strings with explicit UTC offsets and six fractional digits when nonzero.
SQLite reads retain the stored text and scalar types, avoiding driver date coercion.
CSV preserves CRLF bytes inside quoted fields so normalization cannot hide a field change.

## Publication

The module path `aivact` is local during unpublished development. Replace it and imports
with the actual owned repository path before a public Go module release. Ship standalone
archives with source/dependency licenses and checksums. Docker uses the same commands;
Kubernetes retains one replica and protected filesystem state. Do not claim native platform,
container or cloud validation based only on cross-compilation or written CI configuration.
