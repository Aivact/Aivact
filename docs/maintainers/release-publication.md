# Release publication and verification

Publication binds reviewed source to the bytes users install. A passing test suite,
a checksum and an authenticated release are separate pieces of evidence.

## Prepare the candidate

1. Select an immutable source revision and the supported deployment scope. Record
   the Go toolchain, module inventory, build platform and target architectures.
2. Require the candidate's operating-system, live PostgreSQL, security, container,
   distribution and documentation checks to pass. Preserve the run links.
3. Build archives with `go run ./tools/release`. Use a clean checkout and inspect
   the archives with `go run ./tools/check-publication -dist dist`.
4. Rebuild into a second empty directory with the same source and toolchain. Compare
   archive hashes. Matching builds demonstrate repeatability under those inputs;
   they do not establish an independent audit or trusted build environment.
5. Exercise the packaged commands on each advertised native runtime. Include
   installation, original-contract preservation during reinstall, correct
   `passed`, `failed` and `unknown` outcomes, and tampered-download rejection.
6. Prepare a release record containing the source revision, archive hashes,
   toolchain, dependency inventory, tested environments, check results and known
   limitations. Bind that record and the checksum manifest to the publisher's
   chosen signing or attestation mechanism.

Do not relabel cross-built archives as natively executed. Do not use a temporary
rehearsal key as a publisher identity. Keep signing secrets outside source,
archives, logs and test reports.

## Choose and establish trust

The maintainer must choose the release destination and publisher identity before
publishing. Restrict publishing credentials to the intended repository or registry.
Protect release changes and tags, and define how signing credentials are rotated
or revoked. A CI attestation must identify the expected repository, workflow and
source revision; verify that identity rather than accepting any valid signature.

For an SSH-signed checksum manifest, a consumer can verify with an independently
trusted `allowed_signers` file:

```sh
ssh-keygen -Y verify -f allowed_signers -I publisher \
  -n aivact-release -s SHA256SUMS.sig < SHA256SUMS
sha256sum -c SHA256SUMS
```

The `publisher` identity and namespace must match the published policy. Obtain the
trusted public key through an authenticated channel; downloading a new key beside
an untrusted archive does not establish trust. Signature verification must succeed
before checksum verification and extraction. On macOS, use `shasum -a 256 -c
SHA256SUMS` for the checksum step.

Signing the manifest authenticates its bytes to a trusted key. It does not by
itself prove that the binaries were built from the claimed source. Preserve the
release record and build evidence, or use a verified source-bound attestation.

## Publication acceptance

After explicit publication approval, download the release from its real public or
private installation URL using a clean client. Verify publisher identity,
checksums, archive contents, command startup and the synthetic verification
workflow. Confirm that unauthorized private downloads are denied. Test a damaged
archive and an untrusted signature; both must block installation.

Test the actual vulnerability-reporting channel with a harmless report and confirm
that the maintainer receives and can triage it. Do not publish a placeholder
reporting link. Record support boundaries and response expectations accurately.

Keep the previous immutable release and compatible configuration available for
rollback. Real released-version upgrade and rollback pairs need qualification as
those releases become available. A same-version reinstall is narrower evidence.

## Required CI gate

Use the `release-readiness` job as the stable required status check after its workflow
is qualified. It runs for every push to main and every pull request. Changes limited
to Markdown and LICENSE run scope selection and publication validation; other
changes run the full matrix, database, security, archive and container checks.
The gate rejects missing, failed, cancelled or unexpected skipped results. Configure
branch protection to require this check only after verifying it on the intended
repository. A workflow check alone does not prevent an administrator from merging
while repository protection is disabled.

## Unpublished package review

Keep candidate npm packages marked `private: true` during rehearsal. Their install
tests can run locally without a registry upload. Do not remove that guard until
the version, publisher and publication step are approved. GitHub Release assets,
Homebrew and Scoop URLs, and image/chart registry references must be verified
after publication before being advertised as working installation paths.
