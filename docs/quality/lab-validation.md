# Deployment and agent pilot

This records synthetic local testing of **0.1.0-alpha.2** on an Apple Silicon host.
It supplements the [validation record](validation.md); it is not enterprise certification,
universal environment coverage or evidence of a hosted production deployment.

## Executed checks

| Scope | Observed result |
| --- | --- |
| Public product suite | Go race-enabled tests with a temporary native PostgreSQL cluster passed |
| Native integration scenarios | 50 passed, zero failed or skipped; real Go CLI, SQLite, HTTP/TLS, state, privacy, API and MCP checks |
| Docker | 21 runtime assertions passed on Docker 24.0.6 / Linux arm64, using the production Dockerfile and isolated Linux volumes |
| Kubernetes current target | 19 checks passed, zero failed or skipped, on Minikube Kubernetes v1.37.1 / containerd 2.3.4 / arm64 with Calico |
| Kubernetes older compatibility pilot | 16 checks passed on v1.27.4; retained as historical evidence, not a recommended deployment version |
| Real model workflow | Two DeepSeek function-calling requests exercised separate actor/reviewer roles; independent Go MCP verification passed |
| Offline agent boundaries | Incomplete work failed, malicious path arguments were rejected, bounded repair passed; no model called |
| Documentation examples | SQLite and PostgreSQL examples exercised; reader SQL writes denied; ten Python/Node client cases covered success, failure, unknown, bad credentials and stopped service |
| Documentation site | Seven rendering/security tests passed; desktop and 390px mobile layout, search and link behavior checked |
| Configuration and publication | Compose renders for named-volume and explicit bind state passed; Kustomize, static/module and publication checks passed |

Kubernetes tests use the public Kustomize base in an isolated local profile. Separate
actor, operator and client pods have distinct mounts and service accounts. Actor pods do
not receive prepared state, service secrets or Kubernetes API tokens. The test checks
actual write rejection, preserved contracts after pod replacement, and allowed/denied
network traffic. For egress, a fresh TCP connection succeeds before the public policy is
applied and times out afterward. Namespaces and generated secrets are removed afterward.
These checks do not establish resistance to a compromised node or cluster administrator.

The Docker run checks actual cross-UID contract access refusal on a Linux volume,
read-only state write rejection, token rotation after restart and verification with
networking disabled. A disconnected runtime check is not an air-gapped installation,
reproducible offline build or supply-chain audit.

The OpenAI adapter has offline boundary tests but was not live-tested in this run.
Only synthetic records and tool definitions were sent to the selected model provider.
Model output never determines the verification verdict. Same-user native actor/reviewer
roles provide logical capability separation, not an operating-system sandbox.

## Defects and deployment findings

The first cluster run exposed a real startup defect: an existing Service named `aivact`
caused Kubernetes to inject `AIVACT_PORT=tcp://…`. The API requires a numeric port.
The public deployment now disables service links and explicitly sets port 8080. The
successful current suite creates the Service before the Deployment to reproduce that
trigger and verify the fix.

Docker Desktop host-shared bind mounts did not enforce the same UID permissions as a
Linux filesystem and produced intermittent unreadable observations after host updates.
Those ambiguous observations returned unknown. The final runtime suite uses Linux
volumes for source, state and token storage. The production image now seeds an empty
`/state/tasks` directory owned by UID/GID 10001 with mode 0700, and Compose defaults to
a named state volume. Existing volumes and bind mounts still require operator review;
image defaults cannot repair their permissions. See [deployment](../guides/deployment.md).

## Bounded load observations

Both local probes used 10,000 synthetic CSV records and API concurrency limited to two:

- With two client workers, 100 requests returned verified success, with no unexpected
  responses, in approximately 6.99 seconds.
- With eight workers, a 120-request burst produced two verified successes and 118
  documented `verifier_busy` responses with `Retry-After: 1`; no unexpected response occurred.

No automatic retry hid overload. Rejected requests are excluded from accepted-request
latency statistics. These bounded single-host samples do not establish a production
percentile, sustained throughput, memory ceiling, soak reliability or an SLO.

## Reproduce and remaining gates

Run the repository checks with:

```sh
go run ./tools/test-postgres -race -count=1 -timeout=3m ./...
go vet ./...
go mod verify
go run ./tools/check-publication
docker build -f deploy/docker/Dockerfile -t aivact:local .
kubectl kustomize deploy/k8s/base
```

Setup examples are in [connector quickstarts](../guides/connector-quickstarts.md)
and [language clients](../guides/language-clients.md).

Still required before broader support claims: native Windows and additional Linux runtime
coverage, real managed-cloud and identity integrations, database TLS/failover drills,
representative sustained workloads, backup/restore, independent security/license review,
and signed registry installation/upgrade tests. Multi-tenancy and durable authenticated audit remain design work. Optional remote MCP authorization now has local protocol tests; see the [enterprise profile](../guides/enterprise-profile.md) for the updated scope.

Version support changes over time; select supported releases using the official
[Kubernetes release policy](https://kubernetes.io/releases/) and
[Minikube release information](https://minikube.sigs.k8s.io/docs/).
