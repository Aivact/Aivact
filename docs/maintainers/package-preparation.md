# Preparing installation packages

This guide describes package preparation and local validation. See the
[installation guide](../guides/installation.md) for published channels. Packages provide the four Go commands through
npm, Homebrew and Scoop, plus a versioned Helm chart. They do not create databases,
services or approvals during installation. Configure Aivact separately using the
[installation guide](../guides/installation.md) and [integration guide](../guides/application-integration.md).

## Build candidates

Use the supported Go toolchain from `go.mod`, Node.js 20 or newer for the npm launcher,
and Helm 3 for the chart. Start from the intended release revision.

```sh
go test ./tools/package-managers
go run ./tools/release -targets darwin/amd64,darwin/arm64,linux/amd64,linux/arm64,windows/amd64,windows/arm64 -out dist/package-release
go run ./tools/package-managers -archives dist/package-release -out dist/packages
mkdir -p dist/packages/helm
helm package deploy/helm/aivact -d dist/packages/helm
```

The package output directory must be new. Windows ZIP checksums are also written to `windows/SHA256SUMS`. Merge those entries
into the release checksum manifest when preparing approved release assets.

The builder checks all six archive hashes
and archive publication rules before producing candidates. It retains dependency
licences and notices. Regenerate all candidates after changing the release version
or binaries. Keep generated binaries and package output out of source control.

| Output | Supported targets | Installation mechanism |
| --- | --- | --- |
| `npm/cli` and six native packages | macOS, Linux and Windows; x64 and ARM64 | npm selects the matching optional native dependency; the launcher checks version and executable checksum before starting it |
| `homebrew/aivact.rb` | macOS and Linux; Intel and ARM64 | Formula selects a checksum-pinned native archive and installs four commands |
| `scoop/aivact.json` and Windows ZIPs | Windows x64 and ARM64 | Scoop selects a checksum-pinned ZIP and creates command shims |
| `helm/aivact-*.tgz` | Kubernetes deployments within the documented chart scope | Helm installs the verification service using existing credentials, source and protected-state volumes |

The npm scope is `@aivact`. Every candidate npm manifest has `private: true`;
organization setup does not publish a package. Publication requires a deliberate
release change and verified publisher access.
Homebrew and Scoop URLs refer to planned GitHub release assets. They are not live
installation instructions. Checksums detect changed content; they do not replace
publisher authentication or release provenance.

## npm rehearsal

The npm wrapper has no installation scripts or runtime downloads. Keep optional
dependencies enabled for registry installation. An offline native rehearsal can
install the wrapper and the matching native tarball directly:

```sh
mkdir -p dist/npm-tarballs
npm pack ./dist/packages/npm/cli --ignore-scripts --pack-destination ./dist/npm-tarballs
# macOS ARM64 example; choose the native directory matching the test machine.
npm pack ./dist/packages/npm/cli-darwin-arm64 --ignore-scripts --pack-destination ./dist/npm-tarballs
npm install --prefix ./dist/npm-rehearsal --offline --ignore-scripts --no-audit --no-fund ./dist/npm-tarballs/aivact-cli-0.1.0-alpha.2.tgz ./dist/npm-tarballs/aivact-cli-darwin-arm64-0.1.0-alpha.2.tgz
./dist/npm-rehearsal/node_modules/.bin/aivact --version
./dist/npm-rehearsal/node_modules/.bin/aivact --help
npm uninstall --prefix ./dist/npm-rehearsal --offline --ignore-scripts --no-audit --no-fund @aivact/cli @aivact/cli-darwin-arm64
```

Run a complete prepare/verify example through the installed command. Confirm `passed`
returns 0, `failed` returns 1 and `unknown` returns 2. Check rejection of missing native
packages, mismatched versions and modified executables. Keep application data outside
the package installation directory and verify it survives uninstall. Node.js is
required only for the npm launcher, not for direct native executables.

## Homebrew rehearsal

The formula includes a test that prepares a price-change contract, observes a failed
verification before the change, then a passed verification after the approved change and an unknown result when
the source is unavailable.
For offline review, copy the formula into a temporary local tap, give the formula a
unique test name and replace its release URL prefix with the local archive directory's
`file://` URL. Keep the SHA-256 values unchanged. Install the formula, run `brew test`,
and remove only that test formula and tap. Set `HOMEBREW_NO_AUTOREMOVE=1` during removal
to preserve unrelated dependencies. Never overwrite an existing Aivact installation
for a packaging rehearsal.

Ruby syntax validation and archive checks are not substitutes for `brew install`
and `brew test`. Homebrew may require current system Command Line Tools even for a
binary formula. Complete installation on a supported host before advertising this channel.

## Windows rehearsal

Scoop is the prepared Windows channel. The manifest defines both architectures and
all four executable shims. It has no installation hooks, service registration or
persistent application-data directories. Winget and Chocolatey are not prepared.

On a native Windows test machine with Scoop, copy the manifest to a local test file,
replace the download URLs with locally served ZIP URLs, and keep the generated hashes.
Install that file using `scoop install <manifest-path>`. Exercise all four commands,
run a prepare/verify example and check status/exit-code handling. Use `scoop uninstall aivact` to remove the commands; confirm externally stored configuration, contracts
and source records remain. Do not disable checksum verification.

ZIP inspection and PE architecture checks establish packaging consistency only.
Native Windows installation, shims, execution and uninstall remain required.

## Helm rehearsal

See the [chart guide](../../deploy/helm/aivact/README.md) for operator-owned values.
Lint and render both source and packaged chart with the same reviewed values:

```sh
helm lint deploy/helm/aivact -f reviewed-values.yaml
helm template aivact deploy/helm/aivact -f reviewed-values.yaml > source.yaml
helm template aivact dist/packages/helm/aivact-0.1.0-alpha.2.tgz -f reviewed-values.yaml > packaged.yaml
diff -u source.yaml packaged.yaml
```

Empty defaults deliberately fail validation. A valid reviewed image digest, existing
claims and an existing token Secret are required. Template rendering creates no cluster
resources. Packaged-chart install, upgrade, rollback and uninstall must also be checked
against the release image on Kubernetes before registry publication is described as qualified.
The chart guide records existing source-chart lifecycle evidence separately.

## Before publication

1. Confirm npm scope ownership, Homebrew tap, Scoop bucket and OCI namespace.
2. Select an immutable release revision and matching prerelease versions.
3. Rebuild, inspect and sign or attest release artifacts; verify the provenance process.
4. Complete native package-manager installation and removal on the advertised targets.
5. Publish only with explicit release approval, then test real registry and download paths.
6. Add verified installation commands to the website. Retain prerelease labels and
   supported deployment boundaries.

A single candidate cannot establish compatibility across release versions. Test upgrade
and rollback pairs when distinct released versions are available.

## Current validation

See the [package validation report](../quality/package-validation.md) for the current
results, supported test scope and remaining actions. Keep release instructions here
and qualification outcomes in that report to avoid conflicting status tables.

## Repository catalogues

The product repository also serves as the Homebrew tap and Scoop bucket:

- `Formula/aivact.rb` selects the macOS or Linux archive.
- `bucket/aivact.json` selects the Windows ZIP and creates command shims.
- `deploy/helm/aivact/` contains the Helm chart.
- `tools/package-managers/` generates the npm packages and native installer manifests.

For each release, copy the reviewed generated formula and Scoop manifest into these
locations through a pull request. Preserve their artifact URLs and checksums. Do not
commit generated executables or npm tarballs. Publish the corresponding release assets
and verify downloads before advertising the installation commands.

Homebrew uses an explicit URL because the product repository is also the tap:

```sh
brew tap aivact/aivact https://github.com/Aivact/Aivact.git
brew install aivact/aivact/aivact
```

Scoop reads the repository's `bucket` directory:

```powershell
scoop bucket add aivact https://github.com/Aivact/Aivact.git
scoop install aivact/aivact
```

These commands require the matching release assets to be available. Both catalogues
follow the product repository's pull-request checks and branch protections.
