# Windows deployment checks

The reviewed Windows deployment run (evidence retained by the maintainer) passed all checks below. The Windows deployment qualification workflow runs on GitHub Actions `windows-latest`. It complements the portable Windows test matrix with explicit deployment checks.

| Check | Expected result |
| --- | --- |
| Separate local identity | The probe runs as a temporary, non-administrator actor |
| Protected directory | The actor cannot read or overwrite the protected synthetic baseline |
| Baseline integrity | The operator still reads the original baseline after the denied attempts |
| Command installation | All four commands build into a temporary installation directory and start successfully |
| Approval persistence | An approval created in one process executes in a second process |
| Replay after process exit | A third process rejects the consumed approval; the record changes exactly once |
| Cleanup | The temporary actor, fixture directory and command installation are removed |

Inspect the workflow conclusion and its `windows-isolation-results` artifact. A passing portable suite alone does not establish these deployment checks. The ACL fixture demonstrates Windows directory isolation; deployments must apply equivalent permissions to actual contracts, configurations, databases and their journal files.

The process-recovery test can also run locally:

```sh
go test -race -count=1 -v -run '^TestApprovalProcessRecovery$' ./pkg/controlledwrite
```

The linked Windows run covers clean process exits and persisted transaction state, exits without deferred cleanup after approval and execution, and exit with an uncommitted SQLite write. The extended recovery test passed on the native hosted Windows runner at revision `710399d`. These checks do not simulate a full operating-system reboot, power loss, domain policy, endpoint protection or native SQL Server deployment. Qualify those separately against the intended deployment configuration. The workflow creates a temporary local account and must run only on a dedicated test runner.
