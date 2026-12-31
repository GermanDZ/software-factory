---
judge: tests
verdict: pass
sha: 93c0eaf8eaf1ff4bda3eb36ba8481a4f47dd76e2
step_hash: 5def8a236b95
release: v0.4.2-0.20261230230407-335b42dfc84e
model: opus
effort: medium
---

## Criteria

No finding refutes a criterion. Results are from `factory evidence T-150` at 93c0eaf; every criterion is `red (fails)` on the base 3e8ad5f, by assertion and not by a build failure.

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `cmd/factory/sessiontest/apply_acceptance_test.go:369`, `:414`, `:448`, `:463` | pass; red on base; mutants 3/7. Reads the pull request's diff and the item's text from the bare origin, the posted comment, and main after `factory run` merged |
| AC-2 | `cmd/factory/sessiontest/apply_acceptance_test.go:570`, `:611`, `:648`, `:669`, `:685`, `:720` | pass; red on base; mutants 3/7. Reads the pushed branch's one commit and `status --json`; also fails when `buildOwed` is not consulted, and when the live session's hold is ignored (both run by this judge) |
| AC-3 | `cmd/factory/sessiontest/apply_acceptance_test.go:769`, `:807` | pass; red on base; mutants 3/7. The done file's blob is compared before and after the merge |
| AC-4 | `cmd/factory/sessiontest/apply_acceptance_test.go:859`, `:887`, `:909` | pass; red on base; mutants 3/7. Login, date and link come from the fake forge's comment, not from the reply |
| AC-5 | `cmd/factory/sessiontest/apply_acceptance_test.go:973` | pass; red on base; mutants 3/7. The origin's refs are compared before and after, and again after a `factory run` |
| smoke | `make smoke` | `smoke: pass`; no `gate.md` at the head yet |
| other checks | `go test -count=1 ./tools/process ./steps ./internal/state ./internal/tools ./internal/brief`, `make lint` | all `ok`; lint printed no fault |

Mutants: ten were made and three do not build (a `-` between strings), so seven were tried. The same ten serve every criterion. Among them are ones no criterion describes: when kept sessions are pruned, a duplicate-id check in `AllPending`, the quoting of a path in a comment. The low count is therefore no sign of an empty test. This judge ran two more on the lines AC-2 rests on, through a build overlay outside the worktree, and its tests failed on both. A third is the Nit below.

AC-2's "next `sf-plan`" reads `sf-judge-spec` first where a spec judge runs (D-281 §4, accepted); both are tested.

## Earlier findings

No earlier tests verdict exists. These are the lines left under Not checked in `ship-notes.md`.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Acceptance test file's helpers have no prefix of their own, R-3 (9d65809) | left: the file is unchanged since 0502349c |
| A real session's reading of agreement is the step's judgment (9d65809) | left |
| GitHub's timing of `mergeable` and of the first check (9d65809) | left: D-282 §1 records the 15 s wait |
| A session on another clone is not seen before the commit (9d65809) | left: D-280's Consequences record it, and the push is never forced |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are unchanged; `HasWork` only exports it |
| R-2 | held: `go test ./steps` passes, so both skills match their steps; `discuss` keeps 7 judgment bullets |
| R-3 | held for `apply_test.go` (prefix `apply`, `t.Parallel()` first, right package); the acceptance file's unprefixed helpers are the line left above |
| R-4 | held: the new code uses the writers it is given, `environ.Get` and the env passed on; no process-wide read |
| R-7 | held: the new text sits in the part guarded by `discussion`, is read at a ref, and its row in the logical view is updated |

Decisions: D-280, D-281 and D-282 are added and accepted by the owner judge; D-065 and D-276 change only in their superseded-in-part line. The process doc, design graph, three views, both scenarios and gotchas are updated. The item's `status: in-progress` claims nothing beyond the tests.

## Findings

- Nit: internal/tools/apply.go:363: no test covers a symlink or other non-regular file left inside the items or decisions directory; with the `!regular` half of the condition removed, TestAcceptanceT150Outside and TestApplyRefusals still pass. `applying.read` refuses a symlinked item file on its own, so nothing wrong is applied; a case that replaces the item's file with a link would pin the reply the owner gets.
