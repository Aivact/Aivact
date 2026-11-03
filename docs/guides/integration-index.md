# Integration guide

Aivact observes configured sources independently of the acting application. An integration must preserve the prepared task, source identity and report status.

## Start here

1. [Understand the application flow](application-integration.md): animated read, create, update and delete examples, component responsibilities and stored state.
2. [Connect a data source](connector-quickstarts.md): select the records and fields to verify, then prepare an approved outcome.
3. [Call verification](language-clients.md) from Python or JavaScript, or use [MCP](integrations.md). Inspect the verdict; accept only `passed` and handle `failed` and `unknown` explicitly.
4. For supported SQLite/PostgreSQL writes, follow [controlled execution](controlled-writes.md). Approval is checked before the write; verification checks the result afterward.
5. Choose a deployment below and repeat its acceptance examples with synthetic records before connecting business data.

For AWS, the [deployment guide](aws-deployment.md) brings together the architecture,
installation sequence, identity and TLS controls, practical acceptance examples,
completed tests, cleanup and remaining limits. The [qualification record](../quality/enterprise-validation.md)
distinguishes tested configurations from unqualified ones.

## Tools and deployment environments

| Tool or environment | Setup and example | Evidence boundary |
| --- | --- | --- |
| Prometheus | [Metrics, authentication and query examples](observability.md) | Local, GKE and EKS authenticated collection tested; external collection gateways require deployment acceptance |
| Grafana / log backends | [Dashboard queries and JSON log mapping](observability.md) | Configuration guidance; no backend qualification yet |
| Docker / Compose | [Build, prepare, serve and configure permissions](deployment.md) | Local volume-backed Docker tests |
| Kubernetes | [Deployment](deployment.md), [managed-cluster prerequisites](managed-kubernetes.md) | Local Kubernetes, [GKE](google-cloud-pilot.md) and [EKS](aws-deployment.md) tested within their recorded scopes; AKS remains unqualified |
| Remote MCP / Keycloak | [Client credentials, task permissions and TLS](remote-identity.md) | Identity lifecycle and trusted-TLS verification tested locally and in the recorded GKE/EKS fixtures; qualify the production identity provider separately |
| Helm | [Installation, existing secrets and remote endpoint](../../deploy/helm/aivact/README.md) | Local install, upgrade, rollback and uninstall tested |
| New data connectors | [Acceptance contract and shared test command](connector-conformance.md) | CSV, SQLite, PostgreSQL and HTTPS shared transition suite; other engines have separate fixtures |

For any new tool guide, include prerequisites, supported version/configuration, a synthetic example, secret handling, expected outcomes, failure troubleshooting, cleanup and an explicit tested/planned status. Do not label an integration supported solely because a configuration example exists.

For the complete pilot sequence and support boundaries, see [single-tenant deployment profile](enterprise-profile.md) and [remote identity](remote-identity.md).
