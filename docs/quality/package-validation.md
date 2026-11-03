# Package validation report

This report records the current installation-package acceptance status for
`0.1.0-alpha.2`. Package candidates are unpublished. A prepared archive is not evidence
of a working registry channel, and package tests do not establish production readiness.

## Qualification matrix

| Channel | Completed evidence | Remaining acceptance |
| --- | --- | --- |
| Native archives | Six targets built; publication inspection, dependency notices and checksums checked | Final revision and authenticated release assets |
| Native Intel macOS | Hosted archive, npm and Homebrew lifecycle passed on `8324973`; verdicts, four commands, same-version reinstall, original contracts and cleanup checked | Live registry/tap downloads and final candidate identity |
| Native Windows x64 | Hosted ZIP, npm and Scoop lifecycle passed with harness `ba8160f` against candidate archives from `8324973`; four commands, all verdicts, npm reinstall and external-data preservation checked; fixtures removed | Live registry/bucket downloads and final candidate identity |
| Native Windows ARM64 | Hosted ZIP, npm and Scoop lifecycle passed with harness `ba8160f` against candidate archives from `8324973`; native Go/Node architecture asserted; verdicts, four commands, npm reinstall, external-data preservation and cleanup checked | Live registry/bucket downloads and final candidate identity |
| npm on macOS ARM64 | Node 20.19.6 and 22.22.3: offline install; four commands; prepare; passed/0, failed/1, unknown/2; corrupt, missing and mismatched native-package rejection; uninstall preserves external records and contracts | Actual registry installation; other Node/platform combinations |
| Native Linux x64 | Hosted archive, npm and Homebrew lifecycle passed on `8324973`: four commands, failed/1, passed/0, unknown/2, npm/Homebrew reinstall preserves contracts, removal preserves external data; fixtures removed | Live registry/tap downloads and final candidate identity |
| Native Linux ARM64 | Hosted archive and npm lifecycle passed on `8324973`, including all verdicts, original-contract preservation across reinstall and cleanup | Live registry downloads and final candidate identity |
| npm on Linux ARM64 | Node 20.20.2 and 22.23.4: offline container install, all four commands, prepare and status/exit-code scenarios, uninstall preserves external data | Actual registry installation; hosted native qualification is recorded separately |
| Homebrew on Linux ARM64 | Homebrew 4.6.20 container: install, failed/1, passed/0 and unknown/2 formula tests, four commands, uninstall and external-data preservation | This Homebrew version classifies ARM64 as Tier 2; hosted x64 qualification is recorded separately; live tap checks remain |
| Homebrew on macOS ARM64 | Homebrew 7.0.8 with CLT 26.6: local archive install, four commands, failed/1, passed/0 and unknown/2 formula tests, uninstall and external-data preservation passed | Homebrew classifies this environment as Tier 2; hosted Intel evidence is recorded separately; live tap/download checks remain |
| ZIP and npm on emulated Windows x64 | Non-elevated desktop session: offline candidate install; four commands; prepare; failed/1, passed/0 and unknown/2; removal preserves external data; temporary fixtures removed | Hosted native evidence is recorded separately; live registry checks remain; separate-user isolation is a distinct test |
| Scoop on emulated Windows x64 | Official Scoop installation; candidate installation; four shims; failed/1, passed/0 and unknown/2; uninstall removes shims and preserves external records; owned fixtures and user settings restored | Hosted native evidence is recorded separately; live bucket/download qualification remains |
| Helm | Packaged prerelease chart with the `db3b7ad` image on local Linux ARM64 Kubernetes: lint, install, upgrade, rollback, rejected-secret automatic rollback, TLS identity checks, network partition/recovery, uninstall and operator storage/secret preservation passed | OCI publication/pull, final authenticated release image and distinct released-version compatibility remain |

Native Windows package-manager execution is not established by PE inspection or
cross-compilation. In the normal emulated Windows desktop session, all nine compiled runtime suites
have passing evidence. Authorization concurrency passed on an uncontended retry,
and command/service integration passed from the guest local disk with unchanged
binaries and deadlines. The earlier virtual-CD startup failures remain recorded
in the private evidence. Database checks without
configured fixtures were skipped. These results do not establish native x64 hardware
qualification. Linux container checks retain their stated scope.

SQLite approval persistence also passed across a confirmed Windows OS restart in
the emulated guest: consumed and revoked approvals stayed blocked, a pending
approval executed once, replay was rejected and exact record values were checked.

Windows identity isolation has separate evidence: the hosted Windows workflow for
`db3b7ad` passed seven separate-user protected-state and command-startup checks,
including cleanup. The emulated desktop also passed a Local Service principal probe:
protected reads and writes were denied, the baseline was unchanged, and its temporary
task and files were removed. Script policy was restored. These are file-permission
boundaries, not evidence of every Windows authentication or service configuration.

The packaged Helm run passed 12 lifecycle and identity checks using a local image
digest and chart checksum recorded with the evidence. The temporary namespace was
removed. Upgrade and rollback changed configuration within one candidate; they do
not establish compatibility between distinct product releases or managed storage drivers.

Native macOS ARM64 npm and Homebrew lifecycle checks were repeated on candidates
built from `bc74dbb`. Both passed and removed their owned fixtures. A same-version npm reinstall also
preserved original contract hashes and successfully verified the original task.
The Node 20.19.6 native rehearsal also passed installation, all verdicts, reinstall
with contract-hash preservation and uninstall. This does not establish cross-version
migration compatibility. Six archives
were rebuilt and inspected, but cross-building does not add native platform coverage.

## Release actions

- Repeat affected checks for the selected final revision; keep supported platforms within the matrix scope.
- Confirm npm scope ownership, Homebrew tap, Scoop bucket and OCI publishing identity.
- Select the final revision and package versions, authenticate artifacts and approve publication.
- Test real registry/download paths before adding live installation commands to the website.
- Test upgrade and rollback pairs once distinct released versions exist.

Use [package preparation](../maintainers/package-preparation.md) for the commands and
[release checklist](../maintainers/release-checklist.md) for broader production gates.
This report presents current outcomes and exclusions. Detailed execution logs and
superseded evidence are maintained separately from adopter documentation.

The Scoop manifest was validated against the [official Scoop schema](https://github.com/ScoopInstaller/Scoop/blob/master/schema.json). Schema validation does not execute an installer.

The hosted Scoop harness uses PowerShell 7 consistently. Mixing Windows PowerShell
with an inherited PowerShell 7 module path prevented checksum tooling from loading;
the corrected harness passed on both Windows architectures without changing the
product archives. Scoop reinstall and cross-version migration were not exercised.
