# Python and JavaScript verification clients

These clients call the Go verifier after an independently approved synthetic CSV update.
They use no model SDK and work with any framework that can call a normal function.
The application owns the acceptance decision: only a successful HTTP response with
`status == "passed"` is accepted. A model's explanation cannot override that decision.

## Prepare a local service

Run `make build` from the main checkout. This example uses `aivact` and
`aivact-api`. You need Python 3 and,
for the JavaScript example, a Node.js runtime with built-in `fetch` and
`AbortSignal.timeout` (Node 20 or newer). No package installation is required.
Use one shell to retain the environment variables below. All data is synthetic.

```sh
unset AIVACT_API_TOKEN
export AIVACT_HTTP_DEMO=$(mktemp -d /tmp/aivact-http-client.XXXXXX)
export AIVACT_API_TOKEN_FILE="$AIVACT_HTTP_DEMO/service-token"
python3 - <<'PY'
import json, os, pathlib, secrets
root = pathlib.Path(os.environ['AIVACT_HTTP_DEMO'])
(root / 'products.csv').write_text('id,price,name\nP001,10.00,Desk\nP002,20.00,Chair\n')
config = {'root': '.', 'state': 'state', 'sources': {'products': {'kind': 'csv', 'path': 'products.csv'}}, 'recipes': {'price-update': {'source': 'products', 'key': 'id', 'updates': {'P001': {'price': '49.90'}}}}}
(root / 'config.json').write_text(json.dumps(config))
fd = os.open(root / 'service-token', os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
with os.fdopen(fd, 'w') as token: token.write(secrets.token_hex(32))
PY
./bin/aivact --config "$AIVACT_HTTP_DEMO/config.json" prepare price-update > "$AIVACT_HTTP_DEMO/prepared.json"
export AIVACT_TASK_ID=$(python3 -c 'import json,os; print(json.load(open(os.environ["AIVACT_HTTP_DEMO"]+"/prepared.json"))["task_id"])')
export AIVACT_BASE_URL=http://127.0.0.1:18080
./bin/aivact-api --config "$AIVACT_HTTP_DEMO/config.json" --host 127.0.0.1 --port 18080 > "$AIVACT_HTTP_DEMO/server.log" 2>&1 &
AIVACT_API_PID=$!
```

Use a free port; if 18080 is already in use, choose another and change both the URL and
server flag. Check the server log and `GET /health/ready` before continuing. Do not send
a real token to another process accidentally occupying that port. Token contents never
appear in command-line arguments, source code or console output. This local example
uses loopback HTTP; a remote verifier must use authenticated TLS infrastructure.

## Python client

Save as `$AIVACT_HTTP_DEMO/verify.py`. The token is read at runtime from its protected
file. Redirects are disabled, and the example permits only this fixed loopback origin.
For a remote deployment, replace the fixed origin through reviewed application
configuration and require HTTPS; do not accept URLs from model/tool arguments.

```python
import json
import os
import pathlib
import re
import sys
import urllib.error
import urllib.request

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, request, fp, code, msg, headers, newurl):
        return None

def verify(task_id):
    if not re.fullmatch(r"[0-9a-f]{32}", task_id):
        raise ValueError("Invalid task ID")
    base = os.environ["AIVACT_BASE_URL"]
    if base != "http://127.0.0.1:18080":
        raise ValueError("Unexpected verifier origin")
    token = pathlib.Path(os.environ["AIVACT_API_TOKEN_FILE"]).read_text().strip()
    request = urllib.request.Request(base + "/v1/tasks/" + task_id + "/verify", method="POST",
                                     headers={"Authorization": "Bearer " + token})
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    with opener.open(request, timeout=10) as response:
        data = response.read(1_000_001)
        if len(data) > 1_000_000:
            raise ValueError("Oversized verification response")
        report = json.loads(data)
        return response.status == 200 and isinstance(report, dict) and report.get("status") == "passed"

if __name__ == "__main__":
    try:
        accepted = verify(os.environ["AIVACT_TASK_ID"])
    except (OSError, ValueError, KeyError, urllib.error.URLError):
        accepted = False
    print("accepted" if accepted else "not accepted")
    sys.exit(0 if accepted else 1)
```

Run `python3 "$AIVACT_HTTP_DEMO/verify.py"`. Before the update, expected output is
`not accepted`, exit 1, even though the service can return HTTP 200 with a failed verdict.
Failures, unknown verdicts, timeout, malformed response and authorization errors all block
acceptance. The example intentionally avoids logging error bodies, tokens or source rows.

## JavaScript client

Save as `$AIVACT_HTTP_DEMO/verify.mjs`. No npm dependency is required for this example.

```javascript
import { readFile } from 'node:fs/promises';

async function verify(taskId) {
  if (!/^[0-9a-f]{32}$/.test(taskId)) throw new Error('Invalid task ID');
  const base = process.env.AIVACT_BASE_URL;
  if (base !== 'http://127.0.0.1:18080') throw new Error('Unexpected verifier origin');
  const token = (await readFile(process.env.AIVACT_API_TOKEN_FILE, 'utf8')).trim();
  const response = await fetch(`${base}/v1/tasks/${taskId}/verify`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}` },
    redirect: 'error',
    signal: AbortSignal.timeout(10000),
  });
  if (response.status !== 200) { await response.body?.cancel(); return false; }
  const chunks = [];
  let bytes = 0;
  for await (const chunk of response.body) {
    bytes += chunk.byteLength;
    if (bytes > 1_000_000) throw new Error('Oversized verification response');
    chunks.push(chunk);
  }
  const report = JSON.parse(Buffer.concat(chunks).toString('utf8'));
  return report !== null && typeof report === 'object' && report.status === 'passed';
}

let accepted = false;
try { accepted = await verify(process.env.AIVACT_TASK_ID ?? ''); }
catch { accepted = false; }
console.log(accepted ? 'accepted' : 'not accepted');
process.exitCode = accepted ? 0 : 1;
```

Run `node "$AIVACT_HTTP_DEMO/verify.mjs"`. Expected before the update: `not accepted`/1.
The fixed-origin example must be adjusted alongside the service URL if you change the port.
Run in a controlled environment without a process-global proxy or custom HTTP dispatcher.

## Apply the action and test failure handling

In the same shell, change exactly the approved field:

```sh
python3 - <<'PY'
import os, pathlib
(pathlib.Path(os.environ['AIVACT_HTTP_DEMO']) / 'products.csv').write_text('id,price,name\nP001,49.90,Desk\nP002,20.00,Chair\n')
PY
python3 "$AIVACT_HTTP_DEMO/verify.py"
node "$AIVACT_HTTP_DEMO/verify.mjs"
```

Both should print `accepted` and exit 0. Rename `products.csv` temporarily and repeat:
both must print `not accepted`/1 for an unknown verdict. Restore the file. Stop only
your service with `kill "$AIVACT_API_PID"` and repeat: connection failure also blocks
acceptance. Use `wait "$AIVACT_API_PID"` to confirm termination, then remove only your
temporary `AIVACT_HTTP_DEMO` directory and unset the demonstration variables.

## Integrate with an agent framework

Wrap `verify(task_id)` as a regular function/tool, or use the [stdio MCP interface](integrations.md).
Pass only an operator-issued task ID. The actor's write tool and verifier client should
have distinct privileges; the actor must not access the token, configuration or baseline.
Invoke the verifier after the actor returns, then let trusted application code enforce
acceptance. Keep failed/unknown reports as private operational evidence and route them
to a human or bounded recovery workflow. Do not automatically re-prepare failed tasks.

The examples share an OS user to remain easy to reproduce. An actual deployment must
supply process/container/service-identity isolation. They do not establish tenant RBAC,
remote MCP support or certification for an agent framework or cloud provider.
