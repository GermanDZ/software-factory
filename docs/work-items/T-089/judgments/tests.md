---
judge: tests
verdict: pass
sha: 50343299894133a4c96c4496b69557c1e852ac8f
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261206112256-123946df34f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/waiting_test.go:115` `TestWaiting` "T-089 AC-1: …"; On base red (fails). Runs `factory status` on a clone dated relative to now: T-2's row must read `waiting: 10d` (the `--no-ff` merge, not the branch commit at 12d nor the later done edit at 2d), T-1's `3d`, T-2 before T-1 though its id sorts after. Taking the branch commit, the latest commit, or id order would each fail it. | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 1.957s` |
| AC-2 | `cmd/factory/statustest/waiting_test.go:135` `TestWaiting` "T-089 AC-2: …"; On base red (fails). A spec-`owner` item with an owner `person` verdict committed at now-5d-1h reads `needs-person` with `waiting: 5d`, placed between the 10d and 3d try rows; `--json status --all` decoded into maps: `waiting_since` on T-3 and T-2 equals the commit dates as parsed times, and the `done` and `ready` rows carry no such key. | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 1.957s` |
| AC-3 | `internal/dashboard/waiting_test.go:27` `TestDashboardWaiting` "T-089 AC-3: …"; On base red (fails). `GET /api/state` on a real clone: the queue is `try T-5, person D-1`, each `waiting_since` equal to the dated commit (T-5 made done 9d ago, D-1's verdict rewritten 2d ago); `GET /` has a `waiting` column and the ages `9d` then `2d`. | `ok  github.com/GermanDZ/software-factory/internal/dashboard 15.241s` |
| AC-4 | `tools/process/waiting_test.go:13` `TestVisionTryAge` "T-089 AC-4: …"; On base red (the package also failed to build there because of `internal/state/waiting_test.go`, but the base's row reads "reported per release; no target", which fails the `under \d+ days?` assertion on its own). It reads `docs/vision.md`, requires one three-cell row, an age `under <N> days` and `factory status` plus `waiting` in the source cell. | `ok  github.com/GermanDZ/software-factory/tools/process 54.268s` |
| smoke | `make smoke` | `smoke: pass` |

Also run: `TestGitStartsHalved` in `cmd/factory/statustest` (ok, so no extra git starts on its fixture), `internal/state` (ok, `TestAge`, `TestPersonLast`), and `cmd/factory/mergetest -run TestTry` (ok, T-037's try rows are unchanged).

Checks changed: `tools/process/waiting_test.go` is a new test file under `checks:`. `docs/decisions/D-162.md` (added on the branch, accepted by the owner judge) names it and says why: it holds the vision's row to any age, so a later decision changes only the vision. It adds a test and loosens no check.

Docs: `logical-view.md` (needs-person and try rows, `Engine.All`'s order), `process-view.md` (the dashboard's queue), `development-view.md` (a test-layer row), the scenarios `T-037.md` and the new `T-089.md`, and `gotchas.md` are updated with the code. `vision.md`'s measure row names D-162. No decision log was edited in place: D-161 and D-162 are new, and their status lines came from the owner judge's verdicts on the branch.

## Earlier findings

This is the first tests round on the branch. The lines in `ship-notes.md`'s Not checked come from the build's own review:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `--no-show-signature` on the two `git log` calls has no test (f955304) | left |
| Nit: a try row's moment is the newest unbroken done run, while `outcome.doneAt` takes the first done commit (f955304) | left |
| Nit: `WaitingSince` is computed on every `Engine.All`/`Of`, one `git log` per person's row (f955304) | left |
| Pre-existing: a shipped item whose branch adds a `person` decision reads `needs-person` with `mergeRoute`'s next (f955304) | left |
| Nit: the item-parse check in `Engine.doneSince` has no example test of its own (f955304) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `state.go` adds a field, `personLast` in `All` and a `lastWrite` in `owner`; `hasWork` and the verdicts' currency are untouched |
| R-3 | held, with one Nit below: `waiting_test.go` is in `statustest`, `TestWaiting` and its subtests call `t.Parallel()` first, and `waitItem` and `waitRepo` carry the file's prefix, but `lineOf` does not |
| R-4 | held: `cli.go` adds only `time.Now()` and `state.Age`; the dashboard and runner diffs add no `os.Stdout`, `os.Getenv` or bare `exec.Command` |

## Findings

- Nit: cmd/factory/statustest/waiting_test.go:104: the helper `lineOf` does not carry the file's prefix (R-3), so a parallel branch adding a `lineOf` in `statustest` would not compile beside it; rename it `waitLineOf`.
