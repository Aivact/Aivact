# Remote MCP configuration examples

These files are templates. Replace every `REPLACE_WITH` value, the example domains and the all-zero task ID before use. Do not import the example client secrets unchanged. Keep completed files with secrets outside version control.

1. Prepare a contract with `aivact --config /etc/aivact/config.json prepare YOUR_RECIPE` and save the returned task ID.
2. Give each client in the realm template a different randomly generated secret. Update the custom audience to the exact public MCP URL. Import the completed realm into your protected Keycloak installation.
3. In Keycloak, open the acting client's service account and obtain its subject identifier. Put that subject and the prepared task ID in the authorization template.
4. Set `AIVACT_IDP_SECRET` from your secret manager to the introspection client's secret. If the identity provider uses a private CA, add `ca_file` pointing to its trusted PEM certificate bundle.
5. Start `aivact-mcp --config /etc/aivact/config.json --listen 127.0.0.1:8081 --auth-config /etc/aivact/authorization.json` behind the TLS gateway in the [identity guide](../../docs/guides/remote-identity.md).
6. Configure the agent's MCP client with the public HTTPS URL and a token issued to the acting client. Test an approved task, an unapproved task, an expired token and an identity outage before using real data.

The acting client should not receive the introspection secret, operator configuration or contract write access. Token claims can help diagnose setup but never trust a decoded token without validation. The verifier uses authenticated introspection for the access decision.

For Kubernetes, use the [Helm instructions](../../deploy/helm/aivact/README.md). In that layout the optional CA path is `/run/oauth/ca.pem`, the environment variable is `AIVACT_IDP_SECRET`, and `resourceHost` matches the hostname and port in the policy's resource URL.

Download the [authorization template](authorization.example.json) and [Keycloak realm template](keycloak-realm.example.json), then complete private copies.

For an administrator already authenticated with Keycloak's `kcadm.sh`, the service-account subject can be retrieved without printing client secrets:

```sh
kcadm.sh get clients -r aivact -q clientId=acting-agent --fields id
kcadm.sh get clients/INTERNAL_CLIENT_UUID/service-account-user -r aivact --fields id,username
```

Use the returned user `id` as the policy subject. `INTERNAL_CLIENT_UUID` is the internal ID from the first command, not the client name.
