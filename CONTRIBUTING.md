# Contributing

Use the recommended Go version in the installation guide and synthetic fixtures. Start with [architecture](docs/design/architecture.md),
[operations](docs/guides/operations.md) and the [test matrix](docs/quality/test-matrix.md). Keep changes
within the accepted rule and connector scope; discuss schema/compatibility changes first.

Follow the [repository layout and placement rules](docs/README.md#where-to-put-new-work).
Keep application code inside packages and package tests beside the code. Store generated
reports under `reports/`, build output under `bin/` or `dist/`, and scratch work under `tmp/`.
These are ignored local directories; do not add loose scripts or generated files to the root.

```sh
go mod download
go test -race ./...
go run ./tools/test-postgres
go vet ./...
go mod verify
go run ./tools/check-publication
```

Format changed Go files with `gofmt`. Test correctness and failure paths, not just successful
responses. All public errors must avoid driver messages, source rows, DSNs and credentials.
Keep limits/cancellation, deterministic comparisons, privacy defaults and read-only source
access intact. Changes to canonicalization or stored contract interpretation require an
explicit version decision and migration instructions.

Public tests must be reproducible from the repository and documented prerequisites. Keep observations, local
config, state, generated output and private references ignored and outside publication
allowlists. Never add real credentials, customer data or proprietary brand assets as fixtures.

Review dependency necessity, license texts and known vulnerabilities when changing modules.
Run `go mod tidy`, commit both module files, and reproduce release archives. Open a focused
change explaining the behavior, risks and actual checks run. Contributions are under the
project's Apache-2.0 license; contributor ownership and third-party rights must be preserved.

See [maintenance and licensing](docs/maintainers/governance.md) for ownership, bug reporting and the current sole-maintainer model.

## Branch names and cleanup

Use a short lowercase description with words separated by underscores:

| Change | Branch pattern | Example |
| --- | --- | --- |
| New feature | `feat/description` | `feat/add_record_connector` |
| Bug fix | `bug/description` | `bug/fix_package_installation` |
| Enhancement, documentation or maintenance | `enh/description` | `enh/improve_installation_guidance` |

Keep each branch focused on one change. Open a pull request, review the diff and
check the relevant tests before merging. After merge, delete its remote and local
branches when they are no longer used by a worktree. For closed, unmerged pull
requests, check for work that still needs preserving before deleting the branch.
Keep `main` and branches with active work. Prune stale remote-tracking references.
