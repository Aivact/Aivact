# Aivact identity

Pronounced **EYE-vakt**.

**Verify what AI actually does.**

> Aivact guards critical data by constraining autonomous agents to authorised actions and independently checking the results.

This mission describes the product direction. Current controlled execution supports
approved SQLite/PostgreSQL text-record operations. Verification is bounded by the configured
sources, records and rules; source permissions govern other access.

Aivact independently checks approved actions against observed evidence. Use `Aivact`
in prose and `aivact` for the module, binaries, container names and CLI.
The tool names are `aivact`, `aivact-mcp`, `aivact-api` and `aivact-control`. Environment settings use
the `AIVACT_` prefix; schema IDs use `urn:aivact:` and service metrics use `aivact_`.
The MCP verification tool remains `verify_task` because that is the operation's name.

## Visual identity

The brand retains deep navy and teal. The primary symbol combines a navy eye with a teal verification tick forming its lower
contour. The eye connects EYE-vakt to independent observation; the tick represents checking
the result. The earlier geometric A artwork is a legacy identity. The wordmark is always `Aivact`;
capitalize only the initial A and keep the name as one word. Use the tagline exactly as written above.

A reviewed [documentation logo](../brand/README.md) is included in the repository; other brand artwork is maintained separately. The Apache-2.0 license covers the source code; it does
not grant rights to proprietary artwork. Binary packages and container contexts exclude artwork. Repository source archives include only the reviewed documentation copy and its separate notice. See NOTICE for the distribution boundary. Adoption of this name
does not establish trademark clearance or ownership of a public registry namespace.

## Configuration changes

Build the current Go executables and update MCP client executable paths and environment
settings. Update protected configuration paths, secret mounts and deployment resource names
before restarting. See [installation](../guides/installation.md) for the runtime setup.

Do not edit stored contracts to substitute a new root: contracts bind the approved source
definition. Prepare a new baseline before executing a new task in the renamed environment.

The tagline describes the product purpose, not continuous surveillance or universal
prevention. Controlled execution is limited to the documented experimental profile;
independent verification remains scoped to configured records and rules.

## Vector and single-colour use

The approved eye, verification tick and capitalised wordmark are available as outlined
SVG artwork. Use the colour lockup on light backgrounds. Use the navy or black version
for single-colour reproduction and the white version on dark backgrounds. The SVGs use
paths rather than external fonts or embedded images. Retained PNG masters remain valid
for applications that require raster assets.

Keep proportions and the exact tagline. At small sizes use the eye/tick icon without
the wordmark or tagline. Preserve clear space around the symbol and do not combine it
with the legacy geometric A artwork. Documentation headers and favicons use the current
vector assets when available. Brand assets remain separately licensed. Only the reviewed documentation copy is included in repository source; binary distributions exclude it.
