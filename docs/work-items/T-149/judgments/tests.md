---
judge: tests
verdict: pass
sha: 2440f5543d05ae45050fa4a1a3145f29a3365fd9
step_hash: 5def8a236b95
release: v0.4.2-0.20261230191958-b92d0e8db9ca
model: opus
effort: medium
---

## Criteria

Results are `factory evidence T-149`'s at 2440f55; the base is b330ca8. Every base red reads `fails`: the binary's tests in `sessiontest` build there and fail by assertion. The unit tests in `internal/state`, `internal/brief`, `internal/runner` and `internal/dashboard` use symbols the branch adds, so they could not build on the base; no criterion rests on them alone.

| AC | Test (file:line) | Result | On base | Mutants |
|----|------------------|--------|---------|---------|
| AC-1 | `cmd/factory/sessiontest/discuss_acceptance_test.go:442`, `:502`; `cmd/factory/sessiontest/discuss_test.go:60`; `internal/state/discussions_test.go:52`, `:89` | pass | red (fails) | 6/7 |
| AC-2 | `cmd/factory/sessiontest/discuss_acceptance_test.go:563`, `:615`, `:634`, `:666`; `cmd/factory/sessiontest/discuss_test.go:76`, `:98`, `:119`, `:141`, `:157`, `:172`; `internal/brief/discussion_test.go:12`; `internal/runner/discuss_test.go:16`; `internal/state/discussions_test.go:66` | pass | red (fails) | 6/7 |
| AC-3 | `cmd/factory/sessiontest/discuss_acceptance_test.go:688`; `internal/state/discussions_test.go:125` | pass | red (fails) | 6/7 |
| AC-4 | `cmd/factory/sessiontest/discuss_acceptance_test.go:774`, `:814`, `:830`; `cmd/factory/sessiontest/discuss_test.go:270`, `:284`; `internal/dashboard/discussion_test.go:15` | pass | red (fails) | 6/7 |
| AC-5 | `[tried]`: whether a real session's replies follow a real thread is a person's to judge; the mark holds | waiting for a try | waiting for a try | waiting for a try |
| AC-6 | `cmd/factory/sessiontest/discuss_acceptance_test.go:881`, `:910`, `:931`, `:953`, `:967`; `cmd/factory/sessiontest/discuss_test.go:201`, `:226`, `:239`, `:251` | pass | red (fails) | 6/7 |
| smoke | `make smoke` | `smoke: pass` | | |
| conformance | `go test -count=1 -p 2 -parallel 2 ./steps ./tools/process ./internal/adapter` | ok, all three | | |

The acceptance tests run the built binary against a clone, a fake `gh` that keeps the thread on disk and a fake `claude`. They assert on rows, posted comments, session order and prompts the code produced, not on values handed back to them.

The plan reads AC-1 and AC-2 more narrowly than their words in two places, both recorded in accepted decisions: the factory's own marker comments owe nothing (D-275 point 4), and `factory: applied` is read as an answer but refused for posting until T-150 (D-276 point 3). The tests hold the code to those readings.

D-043's edit only appends a `Superseded in part by` line for D-272, which the owner accepted. The item's status is `in-progress`. No path under the adapter's `checks:` changes.

## Earlier findings

No earlier tests verdict exists on this branch. These are the lines in `ship-notes.md`.

| Finding | Now |
|---------|-----|
| The plan's check by hand against this repository's real issues was not run | left: a session holds no `gh` credentials; AC-5's try covers it |
| Two processes of one clone can take the same reply within the same moment | left: no commit since changed the code |
| The step by hand answers the lowest-numbered issue that owes a reply | left: no commit since changed the code |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are untouched in `internal/state/state.go` |
| R-2 | held: `skills/sf-discuss` and `skills/sf-inception` match their steps (`go test ./steps` ok); 6 judgment bullets |
| R-3 | held for package and parallelism; helper names are a nit, below |
| R-4 | held: `gh` runs through `environ.Command` or the tools' `github`; output goes to the writers given |
| R-5 | held: logical view row, both examples, `steps/inception.md`; a bool whose default is off |
| R-7 | held: the thread is guarded by the `discussion` reads key, closed with `mark`, and has its row in the logical view |

## Findings

- Nit: docs/architecture/physical-view.md:46: the Item worktrees row still says "One item, one worktree" and the view never names `<worktrees>/<ID>-discuss`, which each reply now makes, removes, and keeps while it holds a reply the forge did not take (D-276 point 1); add it to that row
- Nit: internal/runner/runner.go:717: when the forge refuses a post and retries are left, the session is resumed and paid to write the same reply again, though the file is still in the worktree and D-276 has the next step post it without a session; run the after tool again, or end the step, when `hasReply` is true
- Nit: internal/runner/runner.go:1369: the comment on `stuckAt` names `stuckReplies`, which does not exist; the function is `leaveStuckReplies`
- Nit: cmd/factory/sessiontest/discuss_acceptance_test.go: helpers such as `nexts`, `wantList`, `ofID`, `jsonLine`, `writeComment`, `heldRepo` and `replyRepo` do not carry the file's `discuss` prefix, as R-3 asks so that files from parallel branches compile together; prefix them
