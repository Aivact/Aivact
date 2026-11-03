# Remote MCP identity and task authorization

This opt-in machine-client mode uses Streamable HTTP and OAuth 2.0 token introspection. It is single-tenant and tested with local Keycloak and Caddy, including an in-cluster deployment. Other identity providers and independent security review remain separate qualification work. The REST API's existing service-token model is unchanged.

## Trust and setup

Prepare contracts through the trusted operator CLI. Configure an authorization server that issues access tokens for the exact HTTPS MCP resource, exposes an HTTPS introspection endpoint, and returns `active`, `sub`, `iss`, `aud`, `exp` and `scope`. Tokens require scope `aivact:verify`; future `nbf` values are rejected. This mode is for pre-provisioned machine clients. Browser login, dynamic client registration and token issuance are not implemented by Aivact.

Example operator policy, with synthetic identifiers:

```json
{
  "resource": "https://verify.example.internal/mcp",
  "issuer": "https://identity.example.internal",
  "introspection_url": "https://identity.example.internal/oauth/introspect",
  "client_id": "aivact-resource-server",
  "client_secret_env": "AIVACT_INTROSPECTION_SECRET",
  "ca_file": "/run/secrets/identity-ca.pem",
  "tasks": {
    "approved-service-subject": ["0123456789abcdef0123456789abcdef"]
  }
}
```

Replace the task ID with one returned by preparation and the subject with the issuer's exact subject. Every tool call checks that subject's explicit task list; no wildcard permission exists. Protect the policy file and secret environment. Policy and introspection credentials are loaded at startup; restart after changing them. Tokens are introspected per request with no acceptance cache, so authorization-server outages block access.

```sh
aivact-mcp --config /etc/aivact/config.json \
  --listen 127.0.0.1:8081 \
  --auth-config /etc/aivact/authorization.json
```

A trusted gateway must terminate TLS and proxy to this loopback listener, preserving the configured resource Host. The listener rejects non-loopback bind addresses; a Kubernetes gateway must share the pod network namespace or use another deliberately reviewed deployment arrangement. Network-reachable plaintext operation is not provided.

The gateway should restrict incoming traffic, rate-limit requests, disable token/body logging and strip untrusted forwarding headers. Aivact rejects browser Origin headers in this machine-client profile. Do not expose the ordinary REST service token as a substitute for per-task authorization.

## Client interaction

The remote MCP endpoint is `/mcp`. Protected-resource metadata is available at `/.well-known/oauth-protected-resource/mcp`; the configured issuer remains responsible for authorization-server metadata and client provisioning. Configure an MCP Streamable HTTP client with this URL and an access token issued for that resource. The familiar `verify_task` tool accepts the prepared `task_id`.

- Missing, invalid, expired or untrusted token: HTTP 401.
- Missing required scope: HTTP 403.
- Valid identity without task permission: MCP tool error; no source observation.
- Authorized task: summary-only verification report with passed, failed or unknown.
- Capacity exhausted: HTTP 503. No business verdict is implied.

Introspection validates TLS, issuer and audience, refuses redirects, and bounds time and response size. At most eight requests enter the protected handler concurrently. This is not a general rate limiter or a multitenant authorization service.

## Reproduce local checks

```sh
go test -race -count=1 ./internal/remoteauth ./cmd/aivact-mcp ./tests/integration
```

Tests cover wrong issuer/audience, inactive/expired/future tokens, absent expiration, missing scope, unknown subjects, unapproved tasks, malformed/oversized introspection responses, redirects, untrusted CA, duplicate authorization, Host/Origin rejection and suppression of source values. Run a separate acceptance pilot for the intended authorization server, gateway and token lifecycle before external deployment.

Protocol reference: [OAuth token introspection](https://www.rfc-editor.org/rfc/rfc7662.html).

## Keycloak service-account example

The local acceptance run used Keycloak 26.8.0, Caddy 2.11.7 and the real MCP executable. It covered initialization, approved and denied tasks, token expiry, signing-key rotation, disabled clients, introspection-secret rotation and identity-service outage/recovery.

```text
Agent service account -> Keycloak token endpoint -> access token
Agent -> Caddy TLS gateway -> Aivact MCP on loopback
                            -> Keycloak token introspection
                            -> subject/task policy -> source observation
```

Create two confidential OpenID Connect clients: an acting client with service accounts enabled, and an introspection client. Disable interactive flows when they are unnecessary. Create the `aivact:verify` client scope and assign it to the acting client. Configure two audience mappers: one custom audience equal to the exact Aivact HTTPS `/mcp` resource URL, and one client audience naming the introspection client. In the tested Keycloak configuration, omitting the introspection-client audience made introspection return inactive. Putting both audiences into a single mapper did not emit both values; use separate mappers. Include claims in the access token and token introspection.

Use the acting service account's subject identifier in the authorization policy. Do not use its display name or assume the OAuth client ID equals the subject. Keep client secrets in a secret manager or protected environment configuration. Obtain tokens with the provider's client-credentials flow and configure the MCP client to send `Authorization: Bearer TOKEN`.

For a host deployment, this Caddy example terminates TLS and forwards only the two required paths. Replace the hostname and certificate paths with your own. The resource URL and incoming Host must match the configured policy.

```caddyfile
{
    admin off
    auto_https off
    persist_config off
}
verify.example:8443 {
    tls /run/tls/tls.crt /run/tls/tls.key
    @mcp path /mcp /.well-known/oauth-protected-resource/mcp
    handle @mcp {
        reverse_proxy 127.0.0.1:8081
    }
    handle {
        respond 404
    }
}
```

Start the verifier with:

```sh
aivact-mcp --config /etc/aivact/config.json \
  --listen 127.0.0.1:8081 --auth-config /etc/aivact/authorization.json
```

The example resource is `https://verify.example:8443/mcp`. Clients must trust the TLS issuer; do not disable certificate verification. Provider introspection also requires a trusted certificate. A configured private CA augments system trust only for that process.

A signing-key rotation can retain existing valid tokens. Revocation is a different operation: disable/revoke the client or token according to the provider's semantics and verify that the next request is denied. Aivact performs introspection for every request. Rotating the introspection secret requires a controlled verifier restart with the new secret; the stale secret fails closed. Changes to the task policy also require restart. Test both removal and restoration of access.

Keycloak development mode is appropriate only for a temporary local fixture. Production identity storage, administration, TLS, backup and availability need their own deployment review. See the official [container guide](https://www.keycloak.org/server/containers) and [OpenID Connect endpoints](https://www.keycloak.org/securing-apps/oidc-layers).

Copyable [realm and authorization templates](../../examples/remote-mcp/README.md) are included. They deliberately contain unusable placeholders; complete them privately before importing or starting the service.
