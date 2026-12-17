---
judge: spec
verdict: pass
sha: 43e287f250d8abeb4f1750f9b41c1bec9fc3dcdf
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1: a run whose session is refused with a 429 while the item is moved to owe no step during the wait; the run's results show the next item run, not the refused one again (the shape of `pace_test.go`'s BUG-043 test with `FAKE_STATUSES=429`) |
| 2 one session's worth | yes | one test, and a fix in `internal/runner/runner.go`'s run loop only if it fails |
| 3 scope in and out | yes | Scope: the 429 case in; the 429 reset time and the 5xx path out |
| 4 no open call | yes | the behaviour is BUG-043's guard (`runner.go` drops `again` when the item's next is no `sf-*` step), already decided; nothing new to decide |
| 5 within the vision | yes | a correctness fix to `factory run`'s waiting, inside M2's runner |

## Findings

None.
