# Distribution and website plan

Aivact is a Go application. Native executables, container images and a Helm chart
are the first distribution targets. npm, Homebrew and a Windows package manager
are also committed release work. Node.js and npm are not required by the Go binaries.
This is a release plan; it does not announce published packages or reserve names.

## Delivery order

1. Complete repository presentation and select the supported release scope.
2. Prepare versioned installation packages and their integrity evidence.
3. Build the website around installation, examples and integration guidance.
4. Establish publishing identities and repository protections; publish an explicitly
   labelled prerelease and test its actual download and installation paths.
5. Complete operational acceptance for the advertised deployments and release candidate.
6. Complete independent security review, resolve significant findings and repeat
   affected checks before approving production use.

Reviewer selection can proceed alongside the earlier steps. Review is the final
production gate, not a substitute for secure implementation throughout development.
See the [release checklist](release-checklist.md) for all acceptance gates.

## Installation channels and accounts

| Channel | Intended installation | Current position | Publishing identity needed |
| --- | --- | --- | --- |
| GitHub Releases | Download a versioned native archive for the supported OS and architecture | Archive build and local installation rehearsals exist; final release assets and live download tests remain | Repository maintainer and restricted release workflow |
| GitHub Container Registry | Pull a versioned OCI image, preferably pinned by digest | Container build and smoke checks exist; published image verification remains | GitHub account or organisation with package publishing permissions |
| Helm through an OCI registry | Install the versioned chart with operator-supplied configuration and credentials | Prerelease chart packaging and rendering prepared; registry publication and release-image installation remain | Registry namespace and publisher permissions; GHCR can share the GitHub identity |
| Homebrew | Install native commands through a maintained tap | Checksum-pinned formula; prior macOS ARM64/Intel and Linux x64 lifecycle checks passed; refresh final artifacts and verify the live tap before release | The product repository’s `Formula/` directory; no separate Homebrew account |
| Windows package manager | Install native commands through a selected manifest channel | Scoop x64/ARM64 native lifecycle has prior passing evidence; refresh final artifacts and verify the live bucket before release | The product repository’s `bucket/` directory; no separate Scoop account |
| npm | Native-command launcher for JavaScript-oriented workflows | Private launcher and six native packages prepared; local offline rehearsal and platform qualification described in package guidance | npm account and package scope/name, with publisher authentication configured before release |

Do not create every registry account at once. Start with GitHub Releases and GHCR;
complete npm, Homebrew and the selected Windows channel as subsequent release work.
Each channel needs installation, integrity, upgrade and removal evidence before being
listed as available. These channels are planned commitments, not optional backlog.
An npm launcher must select the correct platform artifact, verify its integrity and
report unsupported platforms clearly. It must not imply that verification runs in
JavaScript or silently install an unrelated service.

The [GitHub Container Registry documentation](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry),
[Helm registry guide](https://helm.sh/docs/topics/registries/) and
[Homebrew tap guide](https://docs.brew.sh/Taps) describe these distribution mechanisms.

See [package preparation](package-preparation.md) for builds and rehearsals, and the
[current package report](../quality/package-validation.md) for qualification status.

## Package acceptance

- Build all selected artifacts from one immutable source revision with consistent versions.
- Include licences, dependency notices, checksums and the chosen signature or attestation.
- Publish through restricted credentials and document how adopters verify the publisher.
- Test a clean installation from the real release or registry URL on each advertised target.
- Verify configuration, permissions, startup, readiness, a successful operation and a
  rejected unauthorised operation. Verify uninstall preserves operator-owned data.
- For Helm, test values validation, secrets, persistent state, probes, upgrade and removal.
  Keep credentials and private fixtures out of chart packages and image layers.
- Record supported upgrade and rollback pairs once actual versions exist. Do not claim
  compatibility from an archive build alone.

## Website and links

The standalone website is maintained separately from the product repository. It
includes the system simulation, installation and integration examples. Hosting and
package publication remain separate release steps.

The website should provide a direct path from understanding Aivact to a verified
installation and a small working example:

| Page | Required content |
| --- | --- |
| Overview | Approved logo, purpose, system animation and the difference between controlled execution and independent verification |
| Get started | Supported installation options, a complete price-change example and expected passed, failed and unknown results |
| Integrations | CLI, HTTP, MCP and Go paths; database configuration and access boundaries |
| Deployment | Supported topologies, operational acceptance, recovery scope and configuration examples |
| Downloads | Actual release assets, image and chart locations, version selection and integrity instructions |
| Security and support | Security reporting, supported scope, limitations, issue reporting and contribution links |

Use repository documentation links until a website is published. Add the website
to GitHub About only after HTTPS, navigation, mobile layout, accessibility and links
have been checked. Do not present placeholder package commands as working installs.
Keep alpha or prerelease labels visible until the production gates are satisfied.

The maintainer must select the website domain and hosting destination, control the
publishing identities, verify security-mail delivery and arrange the external reviewer.
Website and package preparation can proceed locally before those steps are complete.

## Sponsorship after adoption

Prepare **Sponsor this project** as deferred adoption work. Activate GitHub Sponsors,
funding links and clearly labelled sponsorship tiers only after maintainer approval.
Sponsorship is separate from product qualification and does not imply endorsement.

Sponsorship setup includes organization eligibility, payout and tax details, a public
profile and clearly described tiers. Once approved and active, add the verified
organization funding link to `.github/FUNDING.yml` and the website. Do not display
sponsor identities or logos without their permission. Sponsorship is not a launch
requirement and the funding button remains disabled until activation is approved.
