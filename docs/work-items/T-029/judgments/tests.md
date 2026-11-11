---
judge: tests
verdict: pass
sha: 088df45dba0648e614ff747f6835907c89957e2f
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/state_test.go:653` `TestTestsJudge` "T-029 AC-1: a passing verdict stays verified across a clean merge of the base"; `cmd/factory/ship_test.go:1060` `TestPR` "T-029 AC-1: after factory gate merges a base that brought code, …" | `--- PASS` both; `ok github.com/GermanDZ/software-factory/internal/state 25.739s`, `ok github.com/GermanDZ/software-factory/cmd/factory 152.797s`. On base: red (fails), a failed assertion (`state_test.go:669` reads `built`, "the tests verdict is stale", after the clean merge) |
| AC-2 | `internal/state/state_test.go:691` `TestTestsJudge` "T-029 AC-2: …" (own commit after a clean merge, conflict resolved to a third text, to the base's side, to the judged tree); `cmd/factory/ship_test.go:1095` `TestPR` "T-029 AC-2: …" (own commit after a clean merge, conflict resolved by hand) | `--- PASS` all subtests; same `ok` lines. On base: red (fails), package granularity; the Not checked assertions that exclude the base's commit and the clean merge would fail on the base's `git log <sha>..<head>` |
| AC-3 | `cmd/factory/ship_test.go:1163` `TestPR` "T-029 AC-3: the gate and smoke records still go stale on a clean base merge" | `--- PASS`; `ok github.com/GermanDZ/software-factory/cmd/factory 152.797s`. On base: red (fails), at its check that the tests verdict stays current beside the stale records. The gate and smoke records going stale is behaviour the base already had, which the criterion says ("still") |
| smoke | `make smoke` | `smoke: pass` (exit 0); the worktree stayed clean |

`factory evidence T-029` at 088df45: every row `pass`, every `On base` red (fails), exit 0. The tests reach the system: real temp git repositories with a pushed base and real merges (state), and the built `factory` binary running `gate`, `state` and `pr` against a fake `gh` (ship); they assert the engine's output (state, notes, `--draft` in the `gh` log, the body's Tests judge and Not checked text), not values they handed it. Since the previous verdict at 95504a1, the head changes only comments (D-040 to D-041 in `state.go`, `pr.go`, `state_test.go`, `ship_test.go`) and scenario 6's sentence, which answers both of its findings; `go test` of `./internal/state ./cmd/factory ./internal/tools ./steps ./tools/process` and `make lint` are green. The diff adds D-041 and edits no accepted decision; D-040 is named only in the plan and the questions verdict, as the id the owner accepted it under, which D-041 says. Remaining "brought code" wording names the AC-1 test and `OnlyItemsChangedSince`'s rule for the records, both still true. The item's `status: in-progress` says no more than the tests show.

## Findings

- no findings
