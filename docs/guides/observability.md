# Service observability

The HTTP service exposes authenticated Prometheus text metrics at `/metrics`. Verification events are written as JSON through the configured service logger. Neither output is a tamper-evident audit trail.

## Collect metrics

Use the same protected service token configured for the API. A collector can read it from a mounted file; do not commit the file or place the token directly in configuration:

```yaml
scrape_configs:
  - job_name: aivact
    scheme: https
    authorization:
      type: Bearer
      credentials_file: /run/secrets/aivact-token
    static_configs:
      - targets: ['verifier.example.internal:443']
```

Replace the example address with your trusted TLS gateway. Mount your organisation's CA into the collector and configure its TLS trust when required. Never disable certificate verification. The token grants verification access too; a dedicated metrics-only credential is not implemented. Restrict collector access accordingly.

## Interpret signals

| Metric | Meaning |
| --- | --- |
| `aivact_verifications_total{status="passed\|failed\|unknown"}` | Reports completed since this service process started |
| `aivact_verification_duration_seconds_sum` | Total duration of completed reports; not a latency percentile |
| `aivact_requests_rejected_total{reason="..."}` | Fixed reason codes for body, route, authentication, request, capacity or verifier errors |

Counters reset on process restart. Authentication failures, overload and unavailable verification are separate from failed comparisons. A failed comparison can be the correct outcome for an unintended change.

Useful initial alerts are sustained unknown results, service readiness failure and rejected requests with reason `verifier_busy` or `verification_unavailable`. Set thresholds from your own workload rather than treating every failed verdict as a service incident.

## Collect logs

Verification JSON events contain `event`, a generated `request_id`, `status` and `duration_seconds`. Forward the service output through your existing log collector. Do not enrich default logs with tokens, source URLs, task identifiers or record values. Restrict access and configure rotation and retention in the deployment's logging system.

This implementation does not yet export OpenTelemetry traces, log every rejected request, enforce log retention, or cryptographically sign events. Metrics use fixed label values; client-controlled paths and credentials are never metric labels.

## Validate

```sh
go test -race -count=1 ./internal/httpapi
go test -race -count=1 ./tests/integration
```

These tests exercise the HTTP implementation and executables. A local Docker acceptance run with Prometheus passed seven checks, including authenticated collection, invalid-credential rejection and recovery. It used synthetic data and plain HTTP on a dedicated local bridge. The HTTPS collector configuration above still requires gateway and target-deployment acceptance.

## Query examples

In the Prometheus expression browser, use:

```promql
sum by (status) (rate(aivact_verifications_total[5m]))
sum by (reason) (rate(aivact_requests_rejected_total[5m]))
up{job="aivact"}
```

A target value of `1` means the collector can scrape the service; it does not mean every verification passed. An empty result means no matching series exists, not a zero count. Wait for at least two scrapes before using `rate`.

For mean duration across completed reports:

```promql
sum(rate(aivact_verification_duration_seconds_sum[5m]))
/
sum(rate(aivact_verifications_total[5m]))
```

This ratio is undefined when no reports completed. It is not p95 or p99 latency.

## Grafana and log systems

Grafana can query the Prometheus HTTP API as a data source. Configure that connection using the collector's internal URL and its authentication, then create panels using the expressions above. The Aivact service token belongs in Prometheus's protected scrape configuration, not in dashboard JSON. A Grafana dashboard and alert-delivery integration have not yet been acceptance-tested.

For a JSON log collector, parse each service log line as JSON and index only `event`, `request_id`, `status` and `duration_seconds`. A representative event is:

```json
{"event":"verification","request_id":"synthetic-example","status":"unknown","duration_seconds":0.012}
```

Configure retention, access control and rotation in the collector or platform. Splunk, Elastic, Loki and other ingestion backends require their own acceptance runs; JSON compatibility alone is not a tested integration claim.

## Setup and troubleshooting sequence

1. Prepare synthetic contracts and start the API using the deployment guide.
2. Mount a protected token file into the collector and configure the scrape target above.
3. Validate the collector configuration with `promtool check config /path/to/prometheus.yml` before starting it.
4. Check the collector's Targets page. A 401 indicates a missing or incorrect token; certificate errors require correct CA and hostname configuration; connection failures require checking service routing and network policy.
5. Run unchanged, approved and collateral-change verification examples. Confirm each corresponding verdict counter increases.
6. Confirm dashboards and alerts use the expected labels without adding business values or task identifiers.
7. Stop the temporary deployment and remove only its synthetic resources. Keep production retention decisions separate from fixture cleanup.

A local restricted Kubernetes fixture also passed authenticated collection and delivery of both firing and resolved synthetic alerts through Alertmanager to a local webhook. This verifies the in-cluster pipeline, not email, Slack, paging services or a remote TLS gateway.

## Local alert acceptance

A local Docker drill connected the verifier to Prometheus, Alertmanager and a
synthetic webhook. Missing-source observations produced an unknown-result alert;
restoring evidence produced its resolved notification. Incorrect scrape credentials
and a stopped service each produced a target-down alert, followed by resolution
when credentials or service availability recovered. Three firing and three resolved
notifications arrived. Metric labels omitted credentials and task identity.

The drill used a short observation window and synthetic thresholds to exercise the
pipeline. Production thresholds must follow the application's operating target.
A collector outage is not necessarily an unavailable business source: `up` describes
scraping, while unknown verdicts describe unavailable verification evidence. A
recovered scrape does not itself mean a task passed. This local HTTP fixture does
not validate external email/paging delivery, notification-provider authentication
or production TLS. Run the real recipient test during operational acceptance.
