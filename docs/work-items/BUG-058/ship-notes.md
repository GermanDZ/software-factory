## Summary

A joined replay's report said "no plan on its branch" of sessions whose plan was committed but not yet pushed. `hasPlan` (`tools/replay/run.go`) now reads the item's branch in the case's clone. What the held-out tests score (`prepared.reached`) is unchanged.

The tests judge passed the branch at 0c01c44 with no findings. The runner's gate then failed at 73126f6 on `TestDoneItemsCriteriaAreNamedByTests`: the criterion was named only on table rows, not in a test declaration. The two BUG-058 cases now have their own `t.Run` lines, with the loop body moved to `joinedSplit.check` (`tools/replay/joined_test.go`, tests only). The tests judge then passed the branch at bf109e3 with no findings. No commit outside `docs/work-items` follows that verdict, so the ship ran no `/code-review` and no acceptance reviewer.

## Test plan

- `TestJoinedSessionSplits` (`tools/replay/joined_test.go`): a joined session that commits plan and build and pushes neither has no note; one that commits a build and no plan keeps it. Results are in the tests verdict; the gate runs after this session.

Gotchas: `AC-n` must be on a `func Test` or `t.Run(` line, not only in a table row; `make test-fast` shows this only once the item reads `done`. In a replay case, `origin.git` has the item's branch from the claim on but lags the session's commits; read the clone for what a session did.

## Not checked

- Nit: no replay with real sessions was run; the sessions in the test are faked, as AC-1 asks.
