# Understand what changed

Aivact checks both the requested result and preservation of the other fields in scope.
Its transition summary compares the baseline, approved expectation and fresh observation.
A passing result can therefore distinguish an observed change from a state that was
already correct before the agent started.

For example, approve record R1 whose status is pending. Keep its other fields unchanged.

```text
Operator prepares expected state
          |
          v
Baseline: pending -> Agent acts -> Independent read: approved
          |                              |
          +---------- Compare -----------+
                         |
              passed, completed_fields: 1
              attribution: not_established
```

Use the normal interface; no additional configuration is needed:

```sh
aivact --config config.json prepare approve
# Run the actor, then use the task_id returned above.
aivact --config config.json verify TASK_ID
```

The same report is returned through Go, HTTP and MCP. See [use cases](use-cases.md)
for complete source configurations and [integrations](integrations.md) for clients.

| Scenario | Verdict | Transition evidence |
| --- | --- | --- |
| Pending becomes approved | passed | One completed field |
| Still pending | failed | One pending field |
| Already approved when prepared | passed | Zero completed fields; already satisfied |
| Becomes rejected | failed | One unexpected field |
| Approved, but another field changes | failed | Completed field plus unexpected field |
| Record disappears | failed | One missing record |
| Read fails or contains ambiguous identities | unknown | No transition summary |

The report adds this object for a valid observation:

```json
{
  "transition": {
    "completed_fields": 1,
    "pending_fields": 0,
    "already_satisfied_fields": 1,
    "unexpected_fields": 0,
    "missing_records": 0,
    "extra_records": 0,
    "attribution": "not_established"
  }
}
```

This example has two fields: id and status. Already-satisfied fields include unchanged
keys and preserved fields, not just explicit updates. A missing record is counted once,
not once per missing field. Added or removed fields on existing records count as unexpected.
Counts contain no record identifiers, field names or values. They still disclose aggregate
activity and should be treated as operational metadata. Full evidence remains opt-in.

This is a comparison between observations, not an event log. Another actor could have
caused the change, or values could have changed and reverted between reads. A passed
verdict does not promise continued correctness. Counts cover only the configured scope.
The summary is an additive optional field in report schema 1; strict consumers should
update their schema before accepting reports from this version.
