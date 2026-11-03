# Current release acceptance

Aivact `0.1.0-alpha.2` is a private, unpublished release candidate. Organization
ownership and module paths have been updated. No package, container, Helm chart or
website release is available from this repository yet.

## Qualification scope

| Area | Evidence and scope |
| --- | --- |
| Runtime and connectors | Prior scoped runtime, PostgreSQL and cloud qualification is retained by the maintainer and described in the validation guides |
| Native packages | Prior native archive/npm checks cover Linux, macOS and Windows on x64 and ARM64; Homebrew covers macOS ARM64/Intel and Linux x64, with separate Linux ARM64 container evidence; Scoop covers Windows x64/ARM64 |
| Windows isolation and restart | Hosted separate-user isolation and process recovery; emulated desktop OS restart and SQLite approval persistence have separate evidence |
| Helm | Local packaged-chart lifecycle, identity, rollback and preserved operator storage passed within the documented configuration |
| Organization candidate | Organization post-merge CI and Windows isolation passed; final artifact rebuild, authentication and affected package lifecycle checks remain bound to the selected release revision |

Previous qualification does not automatically qualify a changed package URL, module
identity, registry or published artifact. Historical evidence identifiers are retained
privately; detailed technical support boundaries remain in the
[package matrix](package-validation.md) and [evidence map](release-evidence-map.md).

## Before publication

1. Approve the version, immutable revision, supported targets and changelog.
2. Complete affected candidate checks and rebuild the final artifacts with checksums.
3. Configure publisher permissions and signing or attestation; verify repository
   protections and security-contact delivery.
4. After explicit release approval, publish and verify actual archive, npm, Homebrew,
   Scoop and OCI installation paths. Test distinct-version upgrades when pairs exist.
5. Deploy the website last, with verified installation and documentation links.
6. For production acceptance, agree workload, recovery and alert requirements and
   complete the final independent security review, resolving significant findings.

A labelled alpha publication is not production certification. Sponsorship is deferred
adoption work. Use the [release checklist](../maintainers/release-checklist.md) for
release controls; the private evidence record identifies the exact tests and artifacts.
