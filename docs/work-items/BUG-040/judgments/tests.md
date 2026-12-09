---
judge: tests
verdict: pass
sha: 5540bddec484a13cf8b22476b8db08f2fc23f06f
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/stuck_test.go:85` (a second run starts no session, says stuck and `factory step BUG-1` tries it again, once; `factory step` still runs it), with guards `:119` (no tip skips nothing), `:129` (another step is picked), `:143` (API refusal records no tip), `:160` (no session id records no tip), `:177` (merge records no tip) | `--- PASS: TestARunSkipsAnItemStuckWhereItWas/BUG-040_AC-1:_a_second_factory_run_starts_no_session_on_an_item_stuck_with_its_branch_where_it_was,_and_says_so (2.47s)`; `ok github.com/GermanDZ/software-factory/internal/runner 2.629s` |
| AC-2 | `internal/runner/stuck_test.go:190` | `--- PASS: TestARunSkipsAnItemStuckWhereItWas/BUG-040_AC-2:_after_a_new_commit_on_the_branch,_factory_run_picks_the_item_again (2.19s)` |
| AC-3 | `internal/runner/stuck_test.go:254`, `:259` (no branch, and a failed claim: skipped across a base change outside the file, picked after the item file is edited and pushed), `internal/state/tip_test.go:12` (a decision's tip is its own file's blob) | `--- PASS: …/BUG-040_AC-3:_a_ready_item_stuck_with_no_branch_starts_no_session_until_its_item_file_on_the_base_changes (2.11s)`; `--- PASS: …/BUG-040_AC-3:_a_ready_item_whose_claim_failed_is_not_claimed_again_until_its_item_file_on_the_base_changes (1.61s)`; `--- PASS: TestTip/BUG-040_AC-3:_a_proposed_decision_with_no_judge_branch_stands_at_its_file's_blob_on_the_base (0.54s)` |
| smoke | `make smoke` | `smoke: pass` |

On base (`factory evidence BUG-040`, merge base 78d1221): every row reads `red (does not build)`, since `Entry.Tip`, `Runner.recordStuck` and `Engine.Tip` are new. Taking each assertion in turn: AC-1's main subtest would fail on the base, because `skip` is made fresh in each `Run`, so the second run would start a second session. AC-3's two subtests would fail the same way, because the claim or session would run again. AC-2 and AC-1's guard subtests (`:119`, `:129`, `:143`, `:160`) assert the behaviour the base already had: an item is picked again. The criterion describes exactly that, and these tests guard against the skip going too far. With the tip comparison removed (always skipping), AC-2 would fail; with the skip removed, AC-1 and AC-3 would fail. All tests reach the system through real temp git repositories, the real `Runner.Run`/`Step`, a fake `claude` and the run log on disk. The assertions read session counts the fake wrote, the run log's lines and the printed output, not values the tests supplied.

`go test -count=1 ./internal/runner ./internal/state`: `ok … internal/runner 73.984s`, `ok … internal/state 34.803s`. `go test -count=1 ./tools/process`: `ok … 21.705s`. This covers conformance, scenarios and architecture views naming the code.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: an interrupted session's stuck line records no tip, with no test that interrupts a session in `internal/runner` (ship-notes, 0793e604) | left |
| Not checked: a `merge` step's stuck line recording no tip is proved on `Runner.recordStuck`, not end to end through a merge refused on pending checks (ship-notes, 0793e604) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `internal/state/state.go` only adds `Engine.Tip`; `hasWork` and verdict currency are untouched |
| R-4 | held: the diff under `internal/runner` prints through `r.logf` and adds no `os.Stdout`, `os.Getenv` or bare `exec.Command` |

No decision was edited after being accepted: D-195 is new and is accepted by its owner verdict. The architecture views (logical, process, development, scenario 11 and the new `scenarios/BUG-040.md`) were updated in the same change, and `tools/process` is green. The item's `status: in-progress` claims nothing beyond the tests.

## Findings

- no findings
