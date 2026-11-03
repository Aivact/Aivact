# Publication controls

Release packages contain the Aivact source and runtime assets required for distribution.
Credentials, local environments and generated reports are excluded.
No current command pushes to GitHub or publishes to a registry.

`.gitignore` is the first boundary, not a secrecy guarantee. It cannot remove an already
tracked file or old Git history. `go run ./tools/check-publication` enumerates tracked and
unignored candidate files, enforces an explicit allowlist, rejects nonregular/symlink
entries and scans likely credential patterns in both working files and staged bytes.
Tests cover forced tracked private files and a clean worktree hiding a staged secret.
The pattern scanner is a guard, not a complete data-loss prevention system; review content
and history before making a repository public. Rotate credentials if they ever enter Git.

```sh
go run ./tools/check-publication
go run ./tools/release
go run ./tools/check-publication -dist dist
```

Release generation fails on source-boundary problems, embeds reviewed licenses/dependency
versions and hashes, creates deterministic tar.gz member metadata, and scans the completed
archives. Archives allow only four binaries and their named documentation/license inventory.
They do not copy the checkout wholesale. `dist/`, `bin/`, `.tools/`, `tmp/`,
`reports/`, `.aivact/`, credentials and local configuration remain ignored. Proprietary
artwork is excluded except for the explicitly allowlisted, separately licensed
documentation logo in `docs/brand/aivact-logo.svg`. Binary archives exclude all artwork. Docker has its own explicit
source allowlist and a minimal non-root runtime with license notices.

## Before first public release

1. The module uses `github.com/Aivact/Aivact`. Verify tagged installation from the
   published repository and enable a private security-reporting channel before release.
2. Review source, staged changes, Git history, Apache-2.0 copyright and all dependency notices.
   The current name and logos do not establish trademark or package-namespace clearance.
3. Complete the [release checklist](release-checklist.md), including native platform and
   container execution. Cross-compilation alone does not validate runtime behavior.
4. Set the final release tag/version; rerun tests, vulnerability scanning and packaging from
   the reviewed source. Publish binary archives with checksums and an authenticated release
   provenance/signature workflow. Signing/registry publication is not implemented yet.
5. Publish precise installation commands for the real destination. Do not claim a public
   `go install` URL or package-manager tap before it exists and has been tested.

The GitHub workflow runs checks and creates short-lived CI artifacts only. It has read-only
repository permissions and no package publishing credentials. The pre-commit hook calls the
same Go scanner if you choose to install pre-commit; the Go project does not require it.

Source is organized according to the [repository layout](../README.md). The scanner
allows the public `pkg/` tree and `deploy/docker/Dockerfile`; unlisted root files,
including loose Go programs, are rejected. Keep the Docker context allowlist, build
COPY paths and CI commands synchronized when moving packages or deployment files.

## Distribution channel sequence

The first release should use an owned repository, versioned Go module and verified binary
archives. An OCI registry is a separate delivery channel for the same reviewed binaries.
After these paths are proven, an npm launcher may select and verify an appropriate Go
binary; it requires explicit download integrity, platform selection, proxy/offline behavior,
upgrade and uninstall tests. It is not implemented or published today. Homebrew and Scoop
are possible later channels after native installation and runtime tests. No package name
or registry namespace is reserved by this document.

Each channel needs a maintained release owner, least-privilege publishing credentials,
license inventory, provenance, version pinning, rollback instructions and tested upgrades.
Documentation must show the actual published version and owned URL. Donation links can be
added later after maintainership and user adoption are established.
