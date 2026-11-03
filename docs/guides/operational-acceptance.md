# Operational acceptance

Define acceptance for the application that will use Aivact. A synthetic workload
can expose failures and establish measured behavior; it cannot supply another
application's capacity or availability requirements.

## Agree on the operating target

| Decision | Record before testing |
| --- | --- |
| Deployment | Source revision, artifact digest, OS/architecture, database version and topology |
| Workload | Record count/size, verification rate, write rate, concurrency and expected bursts |
| Latency and overload | Accepted-request latency target, permitted rejection rate, queue/retry policy |
| Resources | CPU, memory, disk and connection limits; expected growth and retention |
| Recovery | Maximum tolerated downtime and data loss, backup schedule and restore procedure |
| Operations | Alert recipient, incident owner, maintenance window and credential-rotation procedure |

Use synthetic data with representative shapes. Keep a fixed approved expectation
and test correct changes, collateral changes, unavailable evidence and denied
access. Numeric status codes must agree with their textual verdicts. An
`unknown` response must never be counted as successful acceptance.

## Run a bounded workload

Start with a short correctness run, then extend duration and concurrency to the
chosen operating target. Measure accepted requests separately from documented
busy rejections. Include failed and unknown verdicts intentionally; a correctly
rejected business change is not an API malfunction. Count unexpected HTTP errors,
malformed responses, timeouts, missing retry instructions and incorrect verdicts
as failures.

Record accepted-request latency distributions, rejection counts, process memory,
container limits, restarts and cleanup. Check that restarts preserve original
contracts and approvals. Compare memory across stable workload windows; a single
peak or an enforced limit is not proof of leak freedom.

For SQLite on Linux, make the fixture changes on the Linux filesystem. A host bind
mount through a desktop virtual machine introduces another filesystem boundary;
qualify its propagation and locking behavior separately before relying on it.
Never infer a database outage merely from a change to a host-side pathname.

## Exercise recovery and notification

Follow the [recovery rehearsal](recovery-rehearsal.md) using original tasks and synthetic data.
Test planned service restart, unavailable sources, credential denial/rotation,
backup restore and restored-authority reconciliation. An uncertain write outcome
requires reconciliation before retry. Test DNS and connection-pool recovery in the
actual application if automatic recovery is promised. Provider-forced failover
with a fresh client connection is narrower evidence.

Send a harmless alert through the real configured notification path and confirm
receipt by the operator. A synthetic internal webhook test does not prove email,
paging or on-call delivery. Record the response procedure and test its essential
steps without using customer data.

Keep workload and acceptance results with their exact configuration. Exclude
untested multi-tenant operation, regional loss, power failure or regulated-use
claims from the supported profile. See [managed recovery](managed-database-recovery.md),
[the Linux profile](linux-production-profile.md) and [observability](observability.md).
