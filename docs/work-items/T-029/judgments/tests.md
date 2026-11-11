---
judge: tests
verdict: fail
sha: 95504a14dae0c0231aee44d487c72ad2a3a3524a
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/state_test.go:653` `TestTestsJudge` "T-029 AC-1: a passing verdict stays verified across a clean merge of the base"; `cmd/factory/ship_test.go:1060` `TestPR` "T-029 AC-1: after factory gate merges a base that brought code, …" | `--- PASS` both; `ok github.com/GermanDZ/software-factory/internal/state 27.454s`, `ok github.com/GermanDZ/software-factory/cmd/factory 148.460s`. On base: red (fails), a failed assertion (`state_test.go:669` reads `built`, stale, after the clean merge) |
| AC-2 | `internal/state/state_test.go:691` `TestTestsJudge` "T-029 AC-2: …" (own commit, third text, base's side, judged tree); `cmd/factory/ship_test.go:1095` `TestPR` "T-029 AC-2: …" (own commit after a clean merge, conflict resolved by hand) | `--- PASS` all subtests; same `ok` lines. On base: red (fails), package granularity, red because the AC-1 subtests in the same packages fail; the Not checked assertions that exclude "code on main" and "Merge" would fail on the base's `git log <sha>..<head>` |
| AC-3 | `cmd/factory/ship_test.go:1163` `TestPR` "T-029 AC-3: the gate and smoke records still go stale on a clean base merge" | `--- PASS`; `ok github.com/GermanDZ/software-factory/cmd/factory 148.460s`. On base: red (fails) at its `verified` check. The gate and smoke records going stale is behaviour the base already had, which the criterion says ("still"); the test's new part is that the tests verdict stays current beside them |
| smoke | `make smoke` | `smoke: pass` (exit 0); the worktree stayed clean |

Each test reaches the system: a real temp git repository with a pushed base and a real merge (state), and the built `factory` binary running `gate`, `state` and `pr` against a fake `gh` (ship). The assertions match output the engine produced (`State`, notes, the `--draft` flag in the `gh` log, the body's Tests judge and Not checked text), not values the tests handed it. The diff edits no accepted decision. D-041 is new and says why its id is not D-040. The item's `status: in-progress` claims no more than the tests show.

## Findings

- internal/state/state.go:580: comments cite D-040 for the new rule, but the decision is D-041, and D-040 is another branch's decision (T-010, `45d6acf`). The same wrong id is at state.go:595, internal/tools/pr.go:353, internal/state/state_test.go:733 and cmd/factory/ship_test.go:1023; change each to D-041.
- docs/architecture/scenarios.md:174: scenario 6 still says the ship ends at `built` with the judge running because "the merge brought code", which D-041 reverses. Say that it ends there when a conflict with the base was resolved outside `items_dir`, since a clean merge keeps the verdict current.
