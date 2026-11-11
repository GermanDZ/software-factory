---
judge: tests
verdict: pass
sha: 598ede2002c1fb23e1231f070582eb3674693c93
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/state_test.go:660` `TestWork` "BUG-007 AC-1: a plan branch that merged the base reads planned, not building, after the base moves on" | `--- PASS: TestWork/BUG-007_AC-1:_…` (1.62s); on base 52e2890 it fails its own assertion: `state_test.go:669: base moved on: {… State:building Next:sf-build …}` |
| AC-2 | `internal/state/state_test.go:683` `TestWork` "BUG-007 AC-2: a branch with a commit of its own outside items_dir still reads building after it merges the base and the base moves on" | `--- PASS: TestWork/BUG-007_AC-2:_…` (0.82s); green on base too: the package's red there is AC-1, AC-3 and the revert case. The criterion describes behaviour the base already had (a branch with its own code reads building) and guards it against the new rule; it is not a finding |
| AC-3 | `internal/state/state_test.go:696` `TestWork` "BUG-007 AC-3: a branch that only adds decisions outside items_dir reads filing, not shipped, while its pull request is open" | `--- PASS: TestWork/BUG-007_AC-3:_…` (1.02s); on base it fails its own assertion: `state_test.go:723: an added decision: {… State:shipped Next:merge …}` |

All three run on a real temp repository with a bare origin, read through `adapter.Parse` and `state.New`; the asserted states are derived by the engine from git (`hasWork`, `internal/state/state.go:685`), not echoed. AC-3 also checks the edges: no `decisions` in the adapter, an edited base decision, and code beside an added decision all read `shipped`. `go test -count=1 ./steps ./tools/...` passes (no skill drift, conformance holds).

Diff checks: D-028 is a new `proposed` decision; no decision edited. process.md §8, gotchas.md, logical and process views, scenarios, and `steps/plan.md` (with `skills/sf-plan/SKILL.md` regenerated) are updated to the tree rule and to reverts no longer counting; no stale mention of the old `rev-list` rule remains outside D-028's context. The item reads `status: in-progress`, which claims no more than the tests show.

## Findings

- no findings
