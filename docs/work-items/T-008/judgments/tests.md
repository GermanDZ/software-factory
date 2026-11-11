---
judge: tests
verdict: pass
sha: fb93d5c7c206e90da5e2343d28f6ff543b64bd81
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/spec_test.go:60` `TestSpecJudge` "T-008 AC-1: a ready item with no spec verdict at its file's sha goes to the spec judge before sf-plan or sf-build" | `--- PASS` (`ok github.com/GermanDZ/software-factory/internal/state 4.482s`); On base: red (fails), assertion `T-7 with no verdict: … State:ready Next:sf-plan` |
| AC-2 | `internal/state/spec_test.go:142` `TestSpecJudge` "T-008 AC-2: a fail at the item's sha leaves it unready with the findings in its notes and the item step next" | `--- PASS`; On base: red (fails), assertion `fail on the base: … State:ready Next:sf-plan` |
| AC-3 | `internal/state/spec_test.go:107` `TestSpecJudge` "T-008 AC-3: a pass at the item's sha gives the usual next step, and an edit to the item makes it stale" | `--- PASS`; On base: red (fails), assertion `T-7 passed on the base: … Notes:[]` |
| smoke | `make smoke` (`tools/smoke/smoke.sh`) | `smoke: pass` (status --all names `T-1 ready sf-judge-spec`, next is T-1, brief names `sf-judge-spec T-1`), exit 0 |

All three tests are red on the base because their assertions fail. None is red only because it does not build. Each test runs against a real bare origin and clone, takes real `git hash-object` blobs and builds its engine with `adapter.Parse`. Each checks the `State`, `Next` and notes the engine derives from verdict files at real refs, never a value the test handed in. With `Engine.spec` deleted, every assertion that names `sf-judge-spec`, `Unready`/`sf-revise-item` or "stale" would fail. `go test -count=1 ./...` is green: every package reads `ok`.

Since the last verdict (at ae99470) the branch changed only `tools/smoke/smoke.sh`, which now expects the spec judge's route, and its gotchas line. That answers the earlier finding. The decisions D-036, D-037 and D-038 are added, not edited. design.md, the logical, process and scenario views, and gotchas all name the new route. The item's `status: in-progress` claims nothing beyond what the tests show.

## Findings

- no findings
