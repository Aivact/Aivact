# Installation

Aivact provides four standalone executables: `aivact`, `aivact-mcp`, `aivact-api` and
`aivact-control`. Every executable embeds the configuration, contract and report schemas.
The executables are self-contained and require no runtime module downloads.

Package-manager candidates for npm, Homebrew and Scoop are prepared but unpublished.
See [package preparation](../maintainers/package-preparation.md) for local rehearsals
and the remaining release checks.

## Run aivact directly from your terminal

For this unpublished alpha, run from the source checkout with Go 1.27.3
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
make with `GOTOOLCHAIN=go1.27.3`. Re-run installation after updating the checkout.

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

Use Go 1.27.3, or Go 1.26.10 on the lower supported line. `go.mod` records the minimum
language/toolchain level and recommends 1.27.3. An older installation with automatic
toolchain selection can use `GOTOOLCHAIN=go1.27.3 go version`; an environment configured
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

No public package has been published. The module path is
`github.com/Aivact/Aivact`. Versioned download and package-manager commands will be
added after the corresponding artifacts are published and their installation paths
verified. npm, Homebrew and a Windows package manager are planned release channels;
see the [distribution plan](../maintainers/distribution-plan.md).

## Contract compatibility

Update-only contracts use schema 2; explicit insert/delete/rename contracts use schema 3. Both use `aivact-json/2`. Older schema-2-only readers cannot verify schema-3 tasks. Unsupported versions return unknown.
Do not edit or rehash an incompatible contract. Prepare a supported contract before the
actor runs; preparation after an action cannot reconstruct its original approved baseline.
See [ADR 0002](../decisions/0002-go-runtime.md) for format and type semantics.
