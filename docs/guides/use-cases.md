# Use cases and integration recipes

Aivact checks an approved record update against an independently observed source.
Use the same sequence everywhere: an operator prepares a baseline, a separate actor
makes the change, a verifier observes the result, and the calling application accepts
only `passed`. This guide describes the current single-tenant alpha.

## Choose an interface

| Your application | Interface | Trust boundary |
| --- | --- | --- |
| Local AI coding assistant | Stdio MCP | Assistant receives verification tool; operator owns configuration/state |
| Python/JavaScript agent workflow | MCP or HTTP client | Actor write tool is separate from verifier; model cannot approve itself |
| CI validation step | CLI | Job checks exit status; private baseline prepared before the action |
| Internal service | Authenticated HTTP | One service token per verifier trust domain; TLS at deployment boundary |
| Go application | `pkg/aivact` | Trusted code prepares; restricted verification path observes |
| Container / Kubernetes worker | CLI, MCP or HTTP | Read-only source/state mounts for verifier; controlled writable preparation job |

Cloud provider, agent framework and model choice do not change the verification rule.
A generic HTTP integration is not proof that a particular managed platform has been tested.
See [enterprise limits](../design/enterprise-design.md) before a shared-service rollout.

## Before you begin

Start with the local example below. It needs a checkout of Aivact, Go 1.27.3 and a
macOS/Linux terminal running bash or zsh. No AI account, API key, database or Docker is
needed. Run all commands in the same terminal from the repository root. Windows binaries
are supported build targets; these shell recipes require adaptation for PowerShell.

| What you want to try next | Setup and runnable example | What success looks like |
| --- | --- | --- |
| Verify a file update | Section 1 below | Absent change fails; approved change passes; missing source is unknown |
| Verify database writes | [Database quickstarts](connector-quickstarts.md) | Actor writes; separate verifier reads; unrelated changes fail |
| Call from an application | [Python/JavaScript clients](language-clients.md) | Client accepts only a passed report, including when HTTP returns 200 |
| Connect an AI assistant | Section 4 and [MCP configuration](integrations.md) | Assistant sees verify_task and can verify an operator-prepared task |
| Add a CI gate | Section 6 | Failed or unknown verdict stops the job |
| Run a container or cluster service | [Deployment guide](deployment.md) | Prepared state survives restart; unauthorized verification is rejected |

## How the pieces fit together

![Approval, controlled execution and independent verification](../walkthrough/architecture.svg)

Explore the [animated system walkthrough and connector examples](system-walkthrough.md).
The verifier observes the source independently. The optional `aivact-control` gateway
executes approved SQLite/PostgreSQL text-record operations; other business writes use
an external application. The verification contract and execution approval are separate.
Keep both, and their configuration, outside actor write permissions. This local same-user
exercise demonstrates behavior, not isolation from another process running as your user.

## 1. Local record update: a complete example

### Build and create a fresh sandbox

```sh
go build -trimpath -o bin/aivact ./cmd/aivact
export AIVACT_DEMO=$(mktemp -d /tmp/aivact-quickstart.XXXXXX)
mkdir "$AIVACT_DEMO/source"
cp examples/config.json examples/products.csv "$AIVACT_DEMO/source/"
./bin/aivact --config "$AIVACT_DEMO/source/config.json" validate-config
./bin/aivact --config "$AIVACT_DEMO/source/config.json" prepare price-update
```

Expected: configuration validation succeeds and preparation prints a JSON object with a
`task_id`. Only the CSV recipe is used here; the other sample sources need no setup.
The config resolves its source root relative to itself and stores state in the sandbox's
`.aivact` directory. Copy the returned 32-character task ID into this assignment:

```sh
export TASK_ID=PASTE_YOUR_TASK_ID_HERE
```

### Observe a failed update, then make the approved change

```sh
./bin/aivact --config "$AIVACT_DEMO/source/config.json" verify "$TASK_ID"
echo "Exit code: $?"
```

Expected: `status` is `failed`, exit code 1. The price is still `10.00`.
Now simulate the actor with this exact synthetic file update:

```sh
cat > "$AIVACT_DEMO/source/products.csv" <<'CSV'
id,price,name
P001,49.90,Desk
P002,20.00,Chair
CSV
./bin/aivact --config "$AIVACT_DEMO/source/config.json" verify "$TASK_ID"
echo "Exit code: $?"
```

Expected: `status` is `passed`, exit code 0. P001 now has the approved price, and the
other selected values are unchanged. This acceptance decision comes from observed data.

### Check an unrelated edit and an unavailable source

```sh
cat > "$AIVACT_DEMO/source/products.csv" <<'CSV'
id,price,name
P001,49.90,Desk
P002,20.00,Changed without approval
CSV
./bin/aivact --config "$AIVACT_DEMO/source/config.json" verify "$TASK_ID"
echo "Exit code: $?"
mv "$AIVACT_DEMO/source/products.csv" "$AIVACT_DEMO/source/products.csv.saved"
./bin/aivact --config "$AIVACT_DEMO/source/config.json" verify "$TASK_ID"
echo "Exit code: $?"
mv "$AIVACT_DEMO/source/products.csv.saved" "$AIVACT_DEMO/source/products.csv"
```

Expected: the unrelated edit yields `failed` / 1; the missing file yields `unknown` / 2.
Restore the approved file contents from the previous step to get a passed verdict again.
Do not prepare a new baseline to excuse an incorrect action.

### Finish or troubleshoot

The sandbox contains only synthetic fixtures and private local state. When finished,
inspect the path printed by `printf '%s\n' "$AIVACT_DEMO"` and remove that specific
sandbox using your file manager. Each run creates a new sandbox.

| Symptom | What to check |
| --- | --- |
| Go version error | Follow [installation](installation.md) to select Go 1.27.3 |
| No such file or directory for bin/aivact | Build from the repository root and use ./bin/aivact |
| Invalid task ID | Paste only the task_id string, without JSON keys or angle brackets |
| Unknown verdict | Read the summary; restore the source and confirm the same config and state paths |
| Failed after an update | Compare every selected value; CSV prices are strings and must match exactly |
| Shell stops on the expected failure | Run interactively without set -e; failed/unknown intentionally use nonzero exits |

## 2. Database agent: SQLite or PostgreSQL

Follow the [runnable database quickstarts](connector-quickstarts.md) for complete SQLite
fixture creation and an isolated PostgreSQL cluster with separate reader/actor roles.

The application that writes records owns its write credentials. The verifier should
receive separate read-only access. Configure only the table and columns whose integrity
you intend to check. Unselected columns and other tables are outside the contract.

A minimal SQLite configuration for an existing synthetic `products` table:

```json
{
  "root": "/absolute/synthetic-data",
  "state": "/absolute/operator-state",
  "sources": {
    "products": {"kind": "sqlite", "path": "products.db", "table": "products", "columns": ["id", "price", "name"]}
  },
  "recipes": {
    "price-update": {"source": "products", "key": "id", "updates": {"P001": {"price": "49.90"}}}
  }
}
```

Use a TEXT price column for this string-valued example. The selected identity must be a
unique nonempty string. Create the fixture with your database tooling, validate the
configuration, prepare `price-update`, run your actor, then verify the returned task ID.
A requested value of string `"49.90"` is different from a numeric JSON value.

For PostgreSQL, replace the source object with:

```json
{"kind":"postgres","dsn_env":"AIVACT_POSTGRES_DSN","table":"products","columns":["id","price","name"]}
```

Set `AIVACT_POSTGRES_DSN` using your secret manager or protected local environment. Do not
put it in JSON, Git, screenshots or model prompts. Use a SELECT-only role with access to
only the required table. Aivact adds a read-only repeatable-read transaction. PostgreSQL
NUMERIC is represented as a decimal string with scale preserved. Source unavailable or
credentials revoked should return unknown, never passed. For a temporary engine-level
check, run `go run ./tools/test-postgres`; it creates and removes its own local cluster.

## 3. API-based business workflow

Start with the [runnable HTTP source bridge](http-source-bridge.md) for a complete local
setup, request/response examples, HTTPS deployment guidance and mappings for other databases.

Expose a complete JSON array with stable string IDs from a reviewed fixed HTTPS endpoint.
The endpoint must represent the whole selected record set, without pagination. Configure
a bearer-token environment-variable name if authentication is required:

```json
{"kind":"http","url":"https://your-owned-service.example/verification/products","token_env":"PRODUCTS_READ_TOKEN"}
```

The example hostname is a placeholder; replace it with your reviewed service. The source
must return `application/json` and a complete array such as
`[{"id":"P001","price":"49.90","name":"Synthetic product"}]`. Prepare against the
real baseline before the business action. Missing records or unrequested changes fail;
redirects, malformed payloads, timeouts or advertised pagination return unknown.
For development only, explicit `allow_loopback_http: true` permits local HTTP.
TLS certificate validation stays enabled for remote sources.

## 4. AI assistant with MCP

Prepare the approved task using the operator CLI. Configure the assistant to launch the
absolute `aivact-mcp` binary with the operator's config path; see the complete
[MCP client configuration](integrations.md). Give the actor only its bounded write tools.
After it acts, request `verify_task` with `{"task_id":"<prepared 32-character hex ID>"}`.

For the sandbox from section 1, build the MCP command and print the two paths to copy
into your client's MCP settings:

```sh
go build -trimpath -o bin/aivact-mcp ./cmd/aivact-mcp
printf 'Command: %s/bin/aivact-mcp\nConfig: %s/source/config.json\n' "$PWD" "$AIVACT_DEMO"
```

Use the JSON settings in [Integrations](integrations.md), replacing both absolute paths
with these values. Restart or reconnect the client and confirm that `verify_task` appears.
Ask it to verify the task ID saved in `TASK_ID`; preparation stays in the operator terminal.
Restore the approved CSV contents first if you want to demonstrate a passed report.
If the tool is missing, check the client's server logs, executable permissions and absolute
paths. Starting the server alone in a terminal waits for MCP messages; it is not a chat UI.

```text
AI application / MCP host
        |
        | starts local process; calls verify_task(task_id)
        v
    aivact-mcp ------ reads ------> prepared contract
        |
        +----------- reads ------> configured source
        |
        +--- structured report --> application's acceptance gate
```

Use the returned structured report to decide acceptance. An assistant's explanation,
confidence or claim of completion cannot substitute for that report. Text inside observed
records is untrusted data, including instructions asking the assistant to ignore failures.
This server does not offer arbitrary SQL, URL fetching, preparation or write tools.

## 5. Internal HTTP verification service

The [Python and JavaScript clients](language-clients.md) include service setup, private
token-file creation and runnable clients that accept only a passed report.

Create a strong service token through your secret-management tooling, store it in a
protected file and set `AIVACT_API_TOKEN_FILE` to that file's absolute path. Mount the
prepared state read-only. Start the service on loopback for local use:

```sh
aivact-api --config /absolute/config.json --host 127.0.0.1 --port 8080 --max-concurrent 2
```

Your client sends `POST /v1/tasks/TASK_ID/verify` with `Authorization: Bearer <token>`
and no body. Fetch the authenticated `/v1/openapi.json` route for the exact contract.
HTTP 200 can contain `failed` or `unknown`; always inspect `status`. Authentication
failure returns 401, invalid task ID 422 and capacity exhaustion 503. Do not forward
this single instance's token to every end user: it authorizes all tasks in that instance.
See [deployment](deployment.md) for TLS, secret mounts and Kubernetes templates.

## 6. CI acceptance gate

An operator-controlled step prepares the contract before the acting job. Save the task ID
as private job state and keep configuration/baselines inaccessible to actor write tools.
After the action, a verification step can gate the pipeline:

```sh
if aivact --config /absolute/private/config.json verify "$TASK_ID"; then
  echo "Approved record update verified"
else
  result=$?
  echo "Verification did not pass (exit $result)" >&2
  exit "$result"
fi
```

Do not upload baselines or full evidence to public job artifacts. If the acting job has
unrestricted access to the same user, workspace and state, this is a workflow demonstration,
not isolation. Separate service identities, protected mounts or jobs are required.

## Deployment mapping

| Deployment | How to integrate | Current limitation |
| --- | --- | --- |
| Local utility | Native CLI with approved config and task ID | Same-user workflows require additional actor isolation |
| Desktop assistant | Absolute binary path and local stdio MCP client config | Local process isolation required; see [remote identity](remote-identity.md) for machine clients |
| CI worker | Operator prepares before actor job; CLI exit code gates acceptance | Protect state from actor and public artifacts |
| Internal service | Fixed authenticated HTTP endpoint; Python/Node/Go client | One token authorizes every task in that instance |
| Docker worker | Non-root image; read-only source/state and mounted token file | Validate actual volumes/permissions/runtime, not just image build |
| Kubernetes | Operator preparation job plus one verifier replica | Not horizontally scalable or multi-tenant; verify cluster policy |
| Serverless application | Function calls a separately hosted HTTPS verifier | External service owns durable state; provider/cold-start behavior untested |
| Air-gapped deployment | Prestage reviewed native binaries, config and licenses | Offline installation and operational drills still required |

See [deployment templates](deployment.md) for Docker/Kubernetes and the
[language clients](language-clients.md) for framework-neutral HTTP integration.

## Deployment-specific acceptance checklist

Before offering a deployment to others, reproduce passed/failed/unknown cases, rejection
of unauthorized callers, bounded source outages, restart behavior and privacy defaults.
Record native OS/runtime versions. Check filesystem permissions/ACLs, resource budgets,
network access and secret rotation. Follow the tested scope in the
[test matrix](../quality/test-matrix.md); no claim of multi-tenancy, high availability,
provider-specific certification is made today. Optional remote MCP has a separate [pilot scope](remote-identity.md).

## A service agent verifies an approved invoice update

Use this arrangement when a background agent writes through its own application credentials and a trusted workflow decides whether to accept the result.

1. An operator configures the invoice source, invoice key and approved field changes, then runs `aivact --config /etc/aivact/config.json prepare invoice-update`.
2. The operator adds the returned task ID to the acting service account's remote MCP policy. Keep this policy outside the agent's write access.
3. The agent makes the business update using its ordinary application API.
4. A trusted caller obtains a scoped token and calls `verify_task` through the HTTPS MCP endpoint.
5. The workflow accepts only a `passed` verdict. A `failed` verdict means the observed records do not match. An `unknown` verdict or interface error blocks acceptance and starts investigation or bounded retry after recovery.

```text
Operator -> prepare contract -> protected state
Agent -> application API -> invoice database
Trusted caller -> authenticated MCP -> read-only database observation
                                  -> compare with contract -> decision
```

Follow [remote identity](remote-identity.md) for Keycloak, TLS and task-policy setup and the [Helm guide](../../deploy/helm/aivact/README.md) for Kubernetes deployment. The MCP client performs initialization before calling tools; use its normal SDK rather than treating the endpoint as an ordinary REST route.

Example tool arguments:

```json
{"name":"verify_task","arguments":{"task_id":"RETURNED_TASK_ID"}}
```

The result contains a structured report with `status` equal to `passed`, `failed` or `unknown`. An authenticated subject without access to that task receives a tool error before source observation. Missing, expired or revoked credentials are rejected at the HTTP authentication boundary. A successful HTTP response alone is not a passed verification.

## Recover after a source outage

Keep the original task identifier. When the database becomes unavailable, stop acceptance. Recover the database or restore a compatible protected contract backup, then verify that original task again:

```sh
aivact --config /etc/aivact/config.json verify RETURNED_TASK_ID
```

A CLI exit code of 0 with a passed report permits the consuming workflow to proceed; 1 is failed and 2 is unknown or invalid invocation. Do not replace the contract with a newly prepared baseline merely to clear an incident. A stale replica can match an earlier expected state, so the database operator must establish freshness or use an authoritative endpoint. The [enterprise profile](enterprise-profile.md) defines the recovery and upgrade acceptance checks.

For a complete permissions, commit/rollback and paired restoration example, see [production controls](production-controls.md).

See [approved record operations](record-operations.md) for inserts, deletes, identity changes and numeric verdicts, and [agent access boundaries](agent-access-boundaries.md) for prevention controls.
