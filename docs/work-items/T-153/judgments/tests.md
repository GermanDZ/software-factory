---
judge: tests
verdict: pass
sha: 0e75a36e913daa86ffc0da88b4a423e9763cfe2d
step_hash: 5def8a236b95
release: v0.4.2-0.20261231094349-4311c2a29f5f
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result | On base | Mutants | What it asserts |
|----|------------------|--------|---------|---------|-----------------|
| AC-1 | cmd/factory-bridge/board_acceptance_test.go:232 | pass | red (fails) | 8/10 | four columns by name and slug, no write to a column route, each card's place on two real dashboards, and every state under both `merge` values |
| AC-2 | cmd/factory-bridge/board_acceptance_test.go:399 | pass | red (fails) | 8/10 | assignee and a My tasks reading of the board; cleared when the wait ends; others' assignments kept; nobody named, refused account, pass cut after each write |
| AC-3 | cmd/factory-bridge/board_acceptance_test.go:615 | pass | red (fails) | 8/10 | T-5 with two tries, one, none, by records pushed to the base |
| AC-4 | cmd/factory-bridge/board_acceptance_test.go:688 | pass | red (fails) | 8/10 | each state's one label, swaps, a person's labels kept, 330 labels over pages, a refused label |
| AC-5 | cmd/factory-bridge/board_acceptance_test.go:819 | pass | red (fails) | 8/10 | three passes: one issue, one parking pull request, card back until the merge; the note in Backlog asks nothing |
| AC-6 | cmd/factory-bridge/board_acceptance_test.go:1010 | pass | red (fails) | 8/10 | eight old columns, each card moved, same card ids, names given back, none deleted, second pass writes nothing |
| AC-7 | none, `[tried]` | waiting for a try | waiting for a try | waiting for a try | the operator's own board and judgement; no test could reach it |
| smoke | `make smoke` | `smoke: pass` | | | |
| neighbours | `go test -count=1 ./internal/bridge`, and `./tools/process` with `-run` for its scenario, criteria, decision and doc tests | ok, ok | | | |

The tests run the built `factory-bridge` against real dashboards, or a served answer of their shape, and a fake Kaneo, and read the board that results. The evidence runs the package whole, so its Mutants figure is one figure for all six. The acceptance test and both fakes are unchanged since the acceptance commit be4fb4a. That the fake agrees with the real Kaneo 2.53.0 rests on ship-notes.md's trial, which was not repeated here.

## Earlier findings

No earlier tests verdict exists on this branch; these are the lines ship-notes.md leaves under Not checked. No commit since has changed the files they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: one refused field stops the later writes of that card (ship-notes.md) | left |
| Important: an assignment made during a pass can be replaced (ship-notes.md) | left; docs/bridge.md says so |
| Nit: a kept decision card does not get the issue's link in its description (ship-notes.md) | left |

## Review rules

| Rule | Result |
|------|--------|
| docs/review.md R-1 to R-7 | none is triggered by a path this diff changes |
| Decisions | D-290 and D-291 are added; no accepted decision is edited |
| Docs | docs/bridge.md, scenarios T-151 and T-152, the development view and the gotchas follow the change |
| Item status | `in-progress`, no more than the tests show |

## Findings

- Nit: internal/bridge/config.go:33: the comment on Assignee is garbled ("the user id of whom the cards that wait on a person are assigned to"); write "the user id the cards that wait on a person are assigned to"
