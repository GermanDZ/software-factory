---
judge: tests
verdict: pass
sha: 57b8872b302e2219cd894da259a05772aafe098f
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/state_test.go:653` `TestTestsJudge` "T-029 AC-1: a passing verdict stays verified across a clean merge of the base"; `cmd/factory/ship_test.go:1060` `TestPR` "T-029 AC-1: after factory gate merges a base that brought code, …" | `--- PASS` both; `ok github.com/GermanDZ/software-factory/internal/state 14.534s`, `ok github.com/GermanDZ/software-factory/cmd/factory 60.784s`. On base (e549836): red (fails), a failed assertion (`state_test.go:669` reads `built`, "the tests verdict is stale", after the clean merge) |
| AC-2 | `internal/state/state_test.go:691` `TestTestsJudge` "T-029 AC-2: …" (own commit after a clean merge; a conflict resolved to a third text, to the base's side, to the judged tree); `cmd/factory/ship_test.go:1095` `TestPR` "T-029 AC-2: …" (own commit after a clean merge; a conflict resolved by hand) | `--- PASS` all subtests; same `ok` lines. On base: red (fails) |
| AC-3 | `cmd/factory/ship_test.go:1163` `TestPR` "T-029 AC-3: the gate and smoke records still go stale on a clean base merge" | `--- PASS`; `ok github.com/GermanDZ/software-factory/cmd/factory 60.784s`. On base: red (fails), at its check that the tests verdict stays current beside the stale records; the records going stale is behaviour the base already had, which the criterion says ("still") |
| smoke | `make smoke` | `smoke: pass` (exit 0); the worktree stayed clean |

`factory evidence T-029` at 57b8872: every row `pass`, every `On base` red (fails) at the new merge base e549836, exit 0. `go test -count=1 ./...` green in every package, `make lint` green. Since the previous verdict at 088df45 the only change outside `docs/work-items` is `57b8872 chore(T-029): merge origin/main`. `git merge-tree` of its parents shows its conflicts in `development-view.md`, `logical-view.md`, `scenarios.md`, `design.md`, `gotchas.md`, `steps/ship.md`, `skills/sf-ship/SKILL.md` and `internal/state/state.go`. Every resolution keeps both sides: main's spec verdict (D-036), T-028's review on fix commits and the ship step's D-039 review sit beside T-029's D-041 wording. The `state.go` conflict touches only `OnlyItemsChangedSince`'s comment. The skill matches its step (`./steps` green). The tests reach the system: real temp git repositories with real merges (state), and the built binary running `gate`, `state` and `pr` against a fake `gh` (ship). They assert the engine's own output, not values they supplied. The diff adds D-041 and edits no accepted decision; main has no D-040, and D-041 says why it holds the text the owner accepted as D-040. `status: in-progress` says no more than the tests show.

## Findings

- no findings
