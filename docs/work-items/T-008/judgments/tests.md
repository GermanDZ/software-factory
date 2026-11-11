---
judge: tests
verdict: fail
sha: ae99470c0dd12266d0039eaa153d18b54023fe89
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/spec_test.go:60` `TestSpecJudge` "T-008 AC-1: a ready item with no spec verdict at its file's sha goes to the spec judge before sf-plan or sf-build" | `--- PASS` (`ok github.com/GermanDZ/software-factory/internal/state 13.996s`); On base: red (fails), assertion `T-7 with no verdict: … Next:sf-plan` |
| AC-2 | `internal/state/spec_test.go:142` `TestSpecJudge` "T-008 AC-2: a fail at the item's sha leaves it unready with the findings in its notes and the item step next" | `--- PASS`; On base: red (fails), assertion `fail on the base: … State:ready Next:sf-plan` |
| AC-3 | `internal/state/spec_test.go:107` `TestSpecJudge` "T-008 AC-3: a pass at the item's sha gives the usual next step, and an edit to the item makes it stale" | `--- PASS`; On base: red (fails), assertion `T-7 passed on the base: … Notes:[]` |
| smoke | `make smoke` (`tools/smoke/smoke.sh`) | fail: `smoke: factory status --all does not say sf-plan` (`T-1  ready  sf-judge-spec  no spec verdict at the item's sha`), `make: *** [smoke] Error 1` |

Every test is red on the base because its assertion fails, not because it does not build. Each one runs against a real bare origin and clone, with real `git hash-object` blobs and an engine from `adapter.Parse`. They check `State`, `Next` and the notes the engine derives, never a value they passed in. `go test -count=1 ./...` is green: every `internal/...`, `steps`, `tools/...` and `cmd/factory` package reads `ok`. The decisions D-036, D-037 and D-038 are added, not edited, and D-038 supersedes only D-019 §5's condition for T-008. design.md, the logical view, the process view, the scenarios and gotchas name the new route. The item's `status: in-progress` claims nothing beyond the tests.

## Findings

- tools/smoke/smoke.sh:53: the smoke command fails on this branch: its adapter (line 26) sets no `judges`, so the default `spec` judge makes `factory status --all` read `T-1 ready sf-judge-spec`, but the script still expects `sf-plan` (and `sf-plan T-1` from `factory brief` at :58), and neither the plan nor the item says why the smoke should fail; expect `sf-judge-spec` at :53 and `sf-judge-spec T-1` at :58, the route a user now sees.
