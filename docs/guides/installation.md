# Installation

Aivact provides four standalone executables: `aivact`, `aivact-mcp`, `aivact-api` and
`aivact-control`. Every executable embeds the configuration, contract and report schemas.
The executables are self-contained and require no runtime module downloads.

The signed [0.1.0-alpha.2 release](https://github.com/Aivact/Aivact/releases/tag/v0.1.0-alpha.2)
provides binaries for macOS, Linux and Windows on AMD64 and ARM64. This is an alpha
for evaluation; review the [release scope](../quality/release-acceptance.md) before deployment.

## Homebrew

```sh
brew tap aivact/aivact https://github.com/Aivact/Aivact.git
brew install aivact/aivact/aivact
aivact --version
```

Remove the commands with `brew uninstall aivact`. Configuration and business data
remain in their own directories.

## Windows with Scoop

With Scoop installed, add the package catalogue from the same source repository:

```powershell
scoop bucket add aivact https://github.com/Aivact/Aivact.git
scoop install aivact/aivact
aivact --version
```

Use `scoop uninstall aivact` to remove the commands.

## Container and Helm

The published container is Linux ARM64. Pin the image digest for deployment:

```sh
docker pull ghcr.io/aivact/aivact:0.1.0-alpha.2-arm64
docker run --rm --network none ghcr.io/aivact/aivact:0.1.0-alpha.2-arm64 aivact --help
helm pull oci://ghcr.io/aivact/charts/aivact --version 0.1.0-alpha.2
```

Image digest: `sha256:e9661819dd854595e802f06c2f2a093d592e72297bfff7abbe5da9148b2097d5`.
The chart requires operator-supplied configuration, storage and credentials; follow
[container deployment](deployment.md) and
[Helm deployment](../../deploy/helm/aivact/README.md). Pulling a chart does not deploy it.

## npm

Install the versioned alpha with Node.js 20 or newer:

```sh
npm install --global @aivact/cli@0.1.0-alpha.2
aivact --version
aivact --help
```

The launcher installs the matching native package for macOS, Linux or Windows
(x64 or ARM64). Keep optional dependencies enabled. It provides `aivact`,
`aivact-api`, `aivact-control` and `aivact-mcp`, without installation scripts or
runtime binary downloads. Direct native downloads do not require Node.js.

To remove the npm installation:

```sh
npm uninstall --global @aivact/cli
```

## Run aivact directly from your terminal

To build locally, run from the source checkout with Go 1.27.4
(minimum Go 1.26) installed. On macOS or Linux, install the four commands into
your own user directory:

```sh
make install
export PATH="$HOME/.local/bin:$PATH"
aivact --version
aivact --help
aivact help prepare
aivact-mcp --help
aivact-api --help
aivact-control --help
```

Add the PATH line once to your shell startup file if that directory is not already on
PATH. No administrator privileges are needed. The install builds this checkout and replaces
same-named commands in the chosen directory; inspect existing installations first.
Use `make install BINDIR=/absolute/custom/bin` for another directory. If needed, prefix
make with `GOTOOLCHAIN=go1.27.4`. Re-run installation after updating the checkout.

On Windows PowerShell, use Go's native installation:

```powershell
$env:GOBIN = Join-Path $env:LOCALAPPDATA 'Aivact\bin'
go install -trimpath ./cmd/...
$env:Path = "$env:GOBIN;$env:Path"
aivact --help
```

The PowerShell PATH change lasts for the current session. Add the directory to your user
PATH through Windows settings for future terminals. Windows instructions remain subject
to native Windows validation. No public registry or remote install URL is required.

To remove a local installation, remove only `aivact`, `aivact-mcp`, `aivact-api` and `aivact-control` from
the installation directory (with `.exe` on Windows). This leaves source data, contracts
and configuration untouched. Confirm paths with `command -v aivact` or `Get-Command aivact`.

## From source

Use Go 1.27.4, or Go 1.26.11 on the lower supported line. `go.mod` records the minimum
language/toolchain level and recommends 1.27.4. An older installation with automatic
toolchain selection can use `GOTOOLCHAIN=go1.27.4 go version`; an environment configured
with `GOTOOLCHAIN=local` must install or explicitly select a sufficiently recent Go.
Do not change a machine-wide Go setting just to build this project.

```sh
go mod download
go mod verify
go build -trimpath -o bin/aivact ./cmd/aivact
go build -trimpath -o bin/aivact-mcp ./cmd/aivact-mcp
go build -trimpath -o bin/aivact-api ./cmd/aivact-api
go build -trimpath -o bin/aivact-control ./cmd/aivact-control
./bin/aivact --version
```

On Windows, use `.exe` in output paths. `go install ./cmd/...` installs these local
commands into `GOBIN` or the Go binary directory. The SQLite driver is pure Go;
`CGO_ENABLED=0` builds are supported. The race detector used in development tests
has its own platform/C-toolchain requirements; it is not an installed-runtime dependency.

## Binary archives

Generate a native release with `go run ./tools/release`. For all planned targets:

```sh
go run ./tools/release -targets linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64,windows/arm64
```

For a native archive smoke test, extract it and run the process integration tests with
`AIVACT_TEST_BIN_DIR=/absolute/extracted/directory go test -count=1 ./tests/integration`. This reuses
the installed executables instead of rebuilding them.

Review `dist/SHA256SUMS` and verify checksums before extracting a downloaded archive.
Archives contain the four executables, README, source license/notice, third-party
license texts and `dependencies.json`. Install the commands into an operator-owned
PATH directory; keep license material with your redistribution. A checksum detects
corruption but does not establish the publisher's identity.

Download archives from the signed release linked above. Verify `RELEASE-SHA256SUMS`
and its signature using the [release signing guide](../maintainers/release-publication.md)
before installing. Source builds from `main` can contain changes newer than the signed release.

## Contract compatibility

Update-only contracts use schema 2; explicit insert/delete/rename contracts use schema 3. Both use `aivact-json/2`. Older schema-2-only readers cannot verify schema-3 tasks. Unsupported versions return unknown.
Do not edit or rehash an incompatible contract. Prepare a supported contract before the
actor runs; preparation after an action cannot reconstruct its original approved baseline.
See [ADR 0002](../decisions/0002-go-runtime.md) for format and type semantics.
