# Security

## Report a vulnerability

Email [parukiza@aivact.com](mailto:parukiza@aivact.com) to report a suspected security
issue privately. Include the affected version or commit, impact and minimal
reproduction steps using synthetic data. Do not post exploit details in public
issues or send passwords, tokens or customer records.

Aivact is currently an alpha. Response times and security-support SLAs are not guaranteed.

## Deploy securely

- Protect configuration, stored contracts and approval records from the acting agent.
  Use least-privilege source credentials and separate operator and agent permissions.
- Restrict network access and use a trusted TLS gateway. The single-tenant HTTP API's
  bearer token grants access to all prepared tasks in that instance. Remote MCP uses
  token introspection and per-task authorization; local MCP uses standard input/output.
- Controlled SQLite/PostgreSQL writes require separate execution permissions. Prevent
  direct agent access to the database if this controller is your execution boundary.
  Keep approval, revocation and recovery operations under operator control.
- Accept only `passed` results. Treat `failed`, `unknown` and unavailable evidence as
  blocked acceptance. A result covers the configured records and rules at observation
  time; it does not prove who caused a change or prevent later changes. Verification
  alone does not undo an external write or prevent unauthorized reads.

Aivact relies on trusted infrastructure, source permissions and application controls.
Do not use it as the sole approval control for regulated, financial or destructive operations.

## Protect data

Aivact sends no telemetry. Contracts and detailed evidence may contain sensitive data.
Restrict access and retention, protect backups and review reports before sharing them.
Hashing does not anonymize source data.

See [deployment](docs/guides/deployment.md), [remote identity](docs/guides/remote-identity.md)
and [controlled writes](docs/guides/controlled-writes.md) for configuration and limits.
