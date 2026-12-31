---
judge: tests
verdict: pass
sha: f66fc765fe59e835595f8fb17de8a540553c5db3
step_hash: 5def8a236b95
release: v0.4.2-0.20261230230407-335b42dfc84e
model: opus
effort: medium
---

## Criteria

Results are `factory evidence T-149`'s at f66fc76; the base is 335b42d. Every base red reads `fails`, a failed assertion, not `does not build`. The mutants column counts all nine mutants tried for every criterion alike.

| AC | Test (file:line) | Result | On base | Mutants |
|----|------------------|--------|---------|---------|
| AC-1 | `cmd/factory/sessiontest/discuss_acceptance_test.go:442`, `:502`; `cmd/factory/sessiontest/discuss_test.go:60`; `internal/state/discussions_test.go:52`, `:89` | pass | red (fails) | 7/9 |
| AC-2 | `cmd/factory/sessiontest/discuss_acceptance_test.go:563`, `:615`, `:634`, `:666`; `cmd/factory/sessiontest/discuss_test.go:76`, `:98`, `:119`, `:141`, `:157`, `:172`; `internal/brief/discussion_test.go:12`; `internal/runner/discuss_test.go:16`; `internal/state/discussions_test.go:66` | pass | red (fails) | 7/9 |
| AC-3 | `cmd/factory/sessiontest/discuss_acceptance_test.go:688`; `internal/state/discussions_test.go:125` | pass | red (fails) | 7/9 |
| AC-4 | `cmd/factory/sessiontest/discuss_acceptance_test.go:774`, `:814`, `:830`; `cmd/factory/sessiontest/discuss_test.go:270`, `:284`; `internal/dashboard/discussion_test.go:15` | pass | red (fails) | 7/9 |
| AC-5 | `[tried]`: whether a real session's replies follow a real thread is a person's to judge; the mark holds | waiting for a try | waiting for a try | waiting for a try |
| AC-6 | `cmd/factory/sessiontest/discuss_acceptance_test.go:881`, `:910`, `:931`, `:953`, `:967`; `cmd/factory/sessiontest/discuss_test.go:201`, `:226`, `:239`, `:251` | pass | red (fails) | 7/9 |
| smoke | `make smoke`, run by this judge; `gate.md`'s `## Smoke` at 8bb1b38 agrees | `smoke: pass` | | |
| changed since 2440f55 | `go test -count=1 -p 1 ./internal/bridge ./cmd/factory-bridge ./steps ./internal/adapter ./internal/dashboard`, and the architecture, scenario and conformance tests of `./tools/process` | ok, all | | |

The acceptance tests run the built binary on a clone with a fake `gh` that keeps the thread on disk and a fake `claude`. They assert on rows, posted comments, session order and prompts the code produced.

Two readings are narrower than the criteria's words, and both are in accepted decisions: the factory's own marker comments owe nothing (D-275 point 4), and `factory: applied` is read as an answer but refused for posting until T-150 (D-276 point 3).

Since the last verdict the branch merged origin/main (T-151's bridge) and fixed the bridge. The merge's one conflict, in `internal/dashboard/view.go`, keeps both sides. `TestColumnOfEveryState` skips the three discussion states, which is right: the dashboard never lists them as items, so no card is made from one. The card's `To answer:` line has its own assertion in `TestDescription`.

The item's `status: done` claims no more than the tests show, with AC-5 left open for its try. D-043 only gains a `Superseded in part by` line for D-272, which the owner accepted. No path under the adapter's `checks:` changes.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| physical-view.md:46 does not name the discussion's worktree (2440f55) | still stands |
| runner.go:717 pays a session to rewrite a reply the forge refused (2440f55) | still stands; ship-notes.md records it as a gotcha |
| runner.go:1369 names `stuckReplies`, which does not exist (2440f55) | still stands |
| discuss_acceptance_test.go helpers lack the file's prefix (2440f55) | still stands |
| Not checked: the check by hand on this repository's real issues | left: no `gh` credentials in a session; AC-5's try covers it |
| Not checked: two processes taking the same reply in the same moment | left: that code has not changed since |
| Not checked: the step by hand answers the lowest-numbered issue | left: that code has not changed since |
| Not checked: no bridge card for an `asked` discussion on a decision that is not proposed or judged | left, with its reason |
| Not checked: a card leaves Needs you while the discussions cannot be read | left, with its reason |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are untouched in `internal/state/state.go` |
| R-2 | held: `skills/sf-discuss` and `skills/sf-inception` match their steps (`go test ./steps` ok); 6 judgment bullets |
| R-3 | held for package and parallelism; the helper names are a nit, below |
| R-4 | held: `gh` runs through `environ.Command` or the tools' `gh`; output goes to the writers given |
| R-5 | held: logical view row, both examples, `steps/inception.md`; a bool whose default is off |
| R-7 | held: the thread is guarded by the `discussion` reads key, closed with `mark`, and has its row in the logical view |

## Findings

- Nit: docs/architecture/physical-view.md:46: the Item worktrees row still says "One item, one worktree" and the view never names `<worktrees>/<ID>-discuss`, which each reply makes, removes, and keeps while it holds a reply the forge did not take (D-276 point 1); add it to that row
- Nit: internal/runner/runner.go:719: when the forge refuses a post and retries are left, the session is resumed and paid to write the same reply again, though the file is still in the worktree and D-276 has the next step post it without a session; run the after tool again, or end the step, when `hasReply` is true
- Nit: internal/runner/runner.go:1369: the comment on `stuckAt` names `stuckReplies`, which does not exist; the function is `leaveStuckReplies`
- Nit: cmd/factory/sessiontest/discuss_acceptance_test.go:228: helpers `jsonLine`, `writeComment`, `nexts`, `wantList`, `ofID`, `heldRepo`, `replyRepo` and `owesTwo` do not carry the file's `discuss` prefix, as R-3 asks so that files from parallel branches compile together; prefix them
