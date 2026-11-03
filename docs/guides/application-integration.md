# Integrate Aivact with a business application

The application coordinates the agent's task, calls the appropriate Aivact interface and
enforces the acceptance decision. Aivact runs in the trusted application environment,
with access to protected state and the configured source. The AI model may run elsewhere.
These animations use synthetic records and illustrate integration behavior, not live telemetry.

## Read a product price

![Agent read through the business application and its source permissions](../walkthrough/integration-read.gif)

The agent requests data through the business application. Its API and database permissions
restrict access. Aivact does not currently intercept or authorize every agent read.
A normal read produces no Aivact verdict. Source audit logs are needed to investigate
access attempts; unchanged records cannot reveal that someone read them.

## Execute and verify an approved update

![Application invokes controlled execution and independent verification](../walkthrough/integration-update.gif)

1. A trusted operator prepares the verification contract from the original selected records.
2. The operator separately approves an exact supported execution operation.
3. The application maps the agent's task to its execution approval and verification task IDs.
4. The application invokes the execution gateway. The gateway checks authority and current state before committing the change.
5. The application requests independent verification using the prepared verification task ID.
6. It accepts only passed / 0. Failed / 1, unknown / 2 and interface errors withhold acceptance.

The execution approval permits the write. The verification verdict describes the observed
result afterwards. The agent must not have direct write credentials that bypass the gateway,
or write access to approvals, verifier configuration or baselines. Failed verification does
not automatically undo a committed mutation. Recover evidence and retry observation after
an outage; authorize corrective writes separately.

## Create a record

![Create a product with explicitly approved values and independently check it](../walkthrough/integration-create.gif)

Use a reserved identity and explicit approved values. Verification checks that the created
record and the remaining selected records match the contract. The controlled profile rejects
unsupported schema features; arbitrary generated fields are not implied.

## Delete an approved draft record

![Remove an approved draft record and verify its absence](../walkthrough/integration-delete.gif)

Use an exact identity and approved starting state. The verifier checks absence and the
remaining selected records. The example is a draft duplicate; the organization determines
whether its retention policy permits deletion. Replay must not execute the approval again.

## Keep an existing business write API

![Existing application performs the write and calls Aivact for independent verification](../walkthrough/integration-external.gif)

Prepare the contract before the application acts. The existing API authorizes and performs
the mutation. The application then requests Aivact verification and enforces the verdict.
This supports integrations where Aivact has a reader but no controlled writer. Verification
cannot retroactively prevent an external write.

## Implementation sequence

| Integration work | Configuration or example |
| --- | --- |
| Configure the source, selected fields, stable identity and private state | [Database quickstarts](connector-quickstarts.md), [HTTP bridge](http-source-bridge.md) |
| Prepare the expected outcome before the actor runs | [Complete use cases](use-cases.md), [record operations](record-operations.md) |
| Add optional controlled execution for supported SQLite/PostgreSQL text records | [Approval lifecycle and commands](controlled-writes.md) |
| Call verification from the application | [Python and JavaScript clients](language-clients.md), [MCP integration](integrations.md) |
| Authenticate callers and bind permitted task IDs | [Remote identity](remote-identity.md) |
| Deploy with restricted identities, durable state and TLS | [Enterprise profile](enterprise-profile.md), [execution deployment](../../deploy/k8s/control/README.md) |
| Exercise acceptance, rejection, outages and recovery | [Controlled execution validation](../quality/controlled-execution.md), [production controls](production-controls.md) |

An application should keep its mapping between business task, execution approval ID and
verification task ID in trusted workflow state. Those IDs are different. An execution
receipt is not a passed verification. An HTTP 200 response alone is not proof of success;
inspect the structured verdict. The application's trusted code must enforce this decision,
rather than leaving it to an agent's interpretation.

## Stack and stored state

| Component | Technology and responsibility | Placement |
| --- | --- | --- |
| Business application | Existing application stack; orchestrates tasks and acceptance | Organization's service or worker |
| Agent | Existing model/framework; proposes or requests actions | Connected through restricted application tools |
| Aivact core | Go, structured JSON contracts, deterministic comparisons | Native process, container or Kubernetes service |
| Interfaces | CLI, Go package, MCP and HTTP verification; separate controlled execution interface | Trusted application infrastructure |
| Verification state | Protected contract and original selected record values | Configured private state location |
| Execution state | Approval lifecycle, audit and identity generations | Control tables in the execution database |
| Business source | Existing file, database or reviewed HTTP endpoint | Existing data infrastructure |

Verification supports the documented CSV, SQLite, PostgreSQL, MySQL/MariaDB, MongoDB and
HTTP JSON profiles. SQL Server remains experimental. Controlled execution currently covers
SQLite/PostgreSQL text-record operations only. Treat baselines and evidence as potentially
sensitive. Protect state, configure retention and follow the documented backup and recovery
procedure. Aivact does not maintain a continuously synchronized copy of the entire database.

See the [system walkthrough](system-walkthrough.md) for connector-specific use cases and
[validation scope](../quality/test-matrix.md) for the environments actually exercised.
