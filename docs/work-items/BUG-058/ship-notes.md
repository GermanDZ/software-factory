## Summary

A joined replay's report said "no plan on its branch" of sessions whose plan was committed but not yet pushed. `hasPlan` (`tools/replay/run.go`) now reads the item's branch in the case's clone. What the held-out tests score (`prepared.reached`) is unchanged.

The tests judge passed the branch at 0c01c44 with no findings. No commit since changes anything outside `docs/work-items`, and `origin/main` was already in the branch, so no further `/code-review` ran.

## Test plan

- `TestJoinedSessionSplits` (`tools/replay/joined_test.go`): a joined session that commits plan and build and pushes neither has no note; one that commits a build and no plan keeps it. Results are in the tests verdict; the gate runs after this session.

Gotchas: in a replay case, `origin.git` has the item's branch from the claim on but lags the session's commits; read the clone for what a session did.

## Not checked

- Nit: no replay with real sessions was run; the sessions in the test are faked, as AC-1 asks.
