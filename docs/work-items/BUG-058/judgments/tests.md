---
judge: tests
verdict: pass
sha: bf109e3e3ba8749338a9ba80cb8ec79f605f5c9a
step_hash: 5def8a236b95
release: v0.4.2-0.20261230122344-c47b2eb0f614
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1, plan and build committed, neither pushed: no note | `tools/replay/joined_test.go:35` | pass at bf109e3. On base it fails by its assertions (`:92` on the printed table and `:121` on `split` in `report.json`), both showing the false `ended at built with no plan on its branch`. The faked session commits and never pushes, so the test reproduces the cause. Mutants 1/1 killed |
| AC-1, a build and no plan: the note stays | `tools/replay/joined_test.go:37` | pass at bf109e3, for the table and `report.json`. It is not among the base's failures, as expected: the criterion says `still`, so this half is behaviour the base already had |
| smoke | `make smoke` | `smoke: pass` |
| criteria named by tests, scenarios | `go test -count=1 -v -run 'TestDoneItemsCriteriaAreNamedByTests\|TestScenarios' ./tools/process` | ok |

The test runs the replay on real temporary repositories with faked sessions and reads its stdout and the `report.json` it wrote. `hasPlan` reads `prepared.tip`, the clone's branch alone; `reached`, which the score uses, is unchanged.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| no findings listed (0c01c44) | nothing to settle |
| Not checked: no replay with real sessions was run (ship-notes.md) | left: AC-1 asks for faked sessions |

The one commit since, f6ce0b3, changes only `joined_test.go` outside the item's directory: the two AC-1 cases move from table rows to `t.Run` declarations, and the loop body to `joinedSplit.check`, with its assertions unchanged. That answers the gate's failure at 73126f6.

## Other checks

| Check | Result |
|-------|--------|
| Decision log | no decision edited; D-258 §4 still holds |
| Docs | `docs/architecture/scenarios/T-145.md` and `docs/landscape.md` updated and in line with the item's evidence; the 2026-12-29 report itself is outside the repository and was not read |
| Item status | `done`, no more than the tests show |

## Findings

- no findings
