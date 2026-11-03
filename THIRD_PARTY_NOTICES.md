# Third-party notices

Aivact source is Apache-2.0. Third-party code and the Go runtime retain their own licenses.
`go.mod`/`go.sum` record exact direct and transitive dependency versions and checksums.

The direct runtime dependencies are the official Model Context Protocol Go SDK, pgx/v5,
santhosh-tekuri/jsonschema/v6, modernc.org/sqlite, golang.org/x/sys, go-sql-driver/mysql,
microsoft/go-mssqldb and the official MongoDB Go driver v2. The Go standard
library supplies HTTP, cryptography, JSON, filesystem and command handling. Transitive
modules include PostgreSQL authentication/string handling and the pure-Go SQLite runtime.
`golang.org/x/text` is explicitly upgraded to the security-fixed version in go.mod.

`go run ./tools/licenses OUTPUT_DIRECTORY` collects module-root LICENSE/COPYING/NOTICE
files, the Go runtime license and a version/checksum inventory. Release archives and the
container carry those collected texts. The inventory includes the selected module graph,
which may include development/test dependencies as well as code linked into a given binary;
it is not an assertion that every listed module is linked, nor a signed SBOM/provenance record.
Review upstream nested-file attribution requirements when upgrading dependencies. The
collector fails if a selected external module has no recognizable license file.

Go vulnerability scanning uses the separately pinned `golang.org/x/vuln/cmd/govulncheck`
tool recorded in CI. It is not bundled as an installed Aivact command. No third-party logos
or proprietary Aivact artwork are included in the open-source distribution.
