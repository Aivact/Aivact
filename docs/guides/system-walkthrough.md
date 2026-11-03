# System walkthrough and integration examples

Aivact separates authority, execution and evidence. An operator specifies the intended
change before an actor acts. A separate verifier checks the observed result against that
contract. For the supported SQLite/PostgreSQL text-record profile, `aivact-control` can
also constrain execution to an approved operation.

![Approval, controlled execution and independent verification](../walkthrough/architecture.svg)

## Explore the running flow

Open the [interactive walkthrough](../walkthrough/index.html) from a local checkout or the
documentation preview. GitHub displays HTML source rather than running the animation;
download the checkout and open `docs/walkthrough/index.html` in a browser. The page works
offline with its adjacent CSS and JavaScript files. No installation or credentials are needed.

Use Play, Pause or Next step. Repeat runs successive synthetic cycles. The animation is
an explanation, not a connection to a database or evidence of a passing deployment test.
Reduced-motion preferences disable moving path effects. Each verification is explicitly
requested; Aivact does not continuously monitor every database change.

| Scenario | What happens | Integration response |
| --- | --- | --- |
| Approved update | P001 changes from 10.00 to 49.90; selected P002 is unchanged | Independent verification returns passed / 0; workflow may accept |
| Replay | The same execution approval is used after consumption | Gateway rejects execution; no second mutation |
| Stale approval | Another writer changes P001 before execution | Gateway rejects the stale operation; investigate before fresh approval |
| External collateral change | An external writer changes P002 as well as the approved P001 | Verifier returns failed / 1; block acceptance and investigate; no automatic rollback |
| Source outage | Execution commits but the verifier cannot read the source | Verifier returns unknown / 2; block acceptance and retry observation after recovery |

Verification task IDs and execution approval IDs serve different purposes. Prepare both
through trusted operator paths when using both controls. Keep the baseline, configuration
and approval policy outside actor write access. Enforce source permissions independently.

## Choose an interface

| Interface | Concrete use case | Start here | Acceptance rule |
| --- | --- | --- | --- |
| `aivact` | A release job verifies a prepared catalogue price update | [Complete CSV recipe](use-cases.md) | CLI exit 0 with passed permits acceptance; 1 or 2 stops the job |
| `aivact-mcp` | A service agent asks whether its invoice update matches the operator's contract | [MCP setup](integrations.md), [remote task authorization](remote-identity.md) | Inspect the structured result of verify_task(task_id); an authenticated caller still needs task access |
| `aivact-api` | An internal order service requests verification before advancing its workflow | [HTTP clients and setup](language-clients.md) | HTTP 200 alone is insufficient; inspect report.status and status_code |
| `aivact-control` | An agent executes one approved insert, update, delete or identity change in a text-record table | [Approval lifecycle and runnable example](controlled-writes.md) | Require committed execution, then independent passed verification; replay and stale authority must be rejected |

Run the self-contained controlled-write example from the repository root:

```sh
go run ./examples/controlled-write
```

It exercises update, insert, identity change and delete with independent verification and
replay checks. Follow the linked guide for PostgreSQL, separate identities, expiry and
revocation. This example is a workflow demonstration; a production actor must not share
the operator's unrestricted filesystem or database permissions.

## Choose a source

These are integration examples, not sector certifications. Use synthetic records during setup.
Verification reads only the configured observation; omitted tables, fields or identities are
outside its result. An external writer is required except for the controlled SQLite/PostgreSQL
profile.

| Source | Example application | Setup and observable result | Qualification boundary |
| --- | --- | --- | --- |
| CSV | A supplier catalogue assistant changes one approved price | [CSV walkthrough](use-cases.md): prepare, change P001, verify; collateral edits fail | Strict UTF-8 and approved filesystem root; protect against actor modification of the contract |
| SQLite | An embedded workflow maintains a local approved equipment register | [Database quickstart](connector-quickstarts.md), [controlled writes](controlled-writes.md) | Read-only verification; optional constrained writes require the documented text-record schema |
| PostgreSQL | An internal service updates an approved reference-data record | [Database quickstart](connector-quickstarts.md), [execution validation](../quality/controlled-execution.md) | Read-only repeatable-read observation; optional controlled profile has explicit schema and locking limits |
| MySQL / MariaDB | An order application adjusts an approved fulfilment field | [Engine setup](mysql.md): application writes; independent reader verifies | Tested InnoDB fixtures; no Aivact write gateway for these engines |
| MongoDB | A case-management service updates an approved document field | [Replica-set setup](mongodb.md): complete snapshot observation | Replica set required; supported types and observation bounds apply; no write gateway |
| SQL Server | A business application verifies approved reference-record changes | [Experimental setup](sqlserver.md) | Native x86-64 Linux snapshot-reader checks passed; SQL authentication and documented type limits apply. Windows hosting remains separate |
| HTTP JSON | An application exposes a bounded verification view over its business API | [Runnable source bridge](http-source-bridge.md) | Fixed HTTPS endpoint returning the complete selected JSON array; source correctness and freshness remain responsibilities of the bridge |

## Deployment evidence and adoption

The [database validation](../quality/database-validation.md),
[controlled execution validation](../quality/controlled-execution.md) and
[environment matrix](../quality/test-matrix.md) describe executed checks and remaining work.
Local Docker, Kubernetes, identity and recovery checks cover their stated configurations.
Cross-built binaries do not establish native runtime coverage. Cloud qualification must
exercise the selected provider's storage, identity, network policies and database configuration.
The table above is a capability map, not an all-platform green status.

For deployment, follow the [single-tenant enterprise profile](enterprise-profile.md),
[production controls](production-controls.md), [observability](observability.md) and
[Helm guide](../../deploy/helm/aivact/README.md). Reproduce passed, failed and unknown outcomes,
unauthorized-call rejection and restart behavior before allowing automated acceptance.

See [the application architecture in action](application-integration.md) for animated read, create, update, delete and existing-API flows, with integration steps and storage responsibilities.
