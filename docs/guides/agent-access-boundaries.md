# Agent access boundaries

Aivact verifies resulting records. A read leaves no record change, so a matching result cannot prove that an agent avoided reading unauthorized data. Restrict access before execution and retain access audit evidence separately.

| Requirement | Enforcing control | Aivact's role |
| --- | --- | --- |
| Agent may read only approved records | Database views or row-level security, API authorization, separate credentials | Verify approved outcomes; selection does not prevent reads |
| Agent may update only approved columns | Column grants or a narrowly scoped write API | Detect other changes in the observed projection |
| Agent may insert or delete only approved records | Transactional business service with operation-specific authorization | Compare the approved final record set |
| Agent cannot rewrite expectations | Separate preparation identity and protected contract storage | Reject invalid contracts; unkeyed hashes alone do not authenticate them |
| Client may verify only its tasks | Remote MCP subject/task policy | Reject unlisted task IDs before source observation |
| Detect unauthorized reads | Database/API access logs and monitoring | No read-audit or attribution claim |

## Setup sequence

1. Define authoritative data, stable record IDs, approved operations and observation scope.
2. Provision a read-only verifier identity and a distinct actor identity. Limit each at the source. Avoid sharing administrator credentials.
3. Place preparation and state storage outside the actor's write permissions.
4. Configure and validate the source and recipe, then prepare before execution.
5. Execute the business operation through the restricted actor identity.
6. Accept only passed/0. Treat failed/1 and unknown/2 as blocking outcomes. An HTTP 200 alone is insufficient.
7. Correlate the task with independently retained application and access logs. An Aivact task identifier is not proof of who performed a write.

For PostgreSQL, use the role/transaction examples in [production controls](production-controls.md). For a remote machine client, follow the authenticated MCP deployment guide and exact task allowlist. The bearer REST service remains instance-wide authorization, so use separate instances when callers must not share access to all prepared tasks.

Before deployment, prove that the actor cannot read an out-of-scope record or write a forbidden column, and that it cannot modify prepared state. A denied source permission should prevent access regardless of what the model requests. Test permitted operations as well as denials. Container or Kubernetes placement alone does not establish these permissions.

These controls can be combined with an agent framework's tool policy. This release does not provide a universal business-write gateway, model intent analysis, multitenant isolation or automatic policy generation for every industry.
