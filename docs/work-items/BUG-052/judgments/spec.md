---
judge: spec
verdict: pass
sha: bb2e08d1036b951d3067c1260b6fe16f4be9ff4b
step_hash: 95d10e9d3084
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 are read from the output of `factory log --outcomes` and its `--json` on a fixture clone with a fake `gh`, as `cmd/factory/mergetest/outcomes_test.go` already does |
| 2 one session's worth | yes | one more field in `prQuery`, a per-commit file check in `internal/outcome`, `Sum`, one decision, the vision's wording and the views |
| 3 scope in and out | yes | Scope names the total, the measure's wording and the views, and leaves out `reworked`, hours to merge and when a step commits |
| 4 no open call | yes | Notes draft the definition that supersedes D-025 §6 for this total; the hand-resolved merge is recorded as a known limit with the two answers the build may give |
| 5 within the vision | yes | the measure's change is already the owner's: D-248 §3, accepted 2026-12-22, reads the measure as BUG-052 defines it, and M5 (a) cites it; so this is no owner case of D-005 §3 |

## Notes for the build

The citations check out: `internal/outcome/outcome.go:216` counts every commit after opening, `:163` asks for zero, and `prQuery` asks for `committedDate` only. The figures in the item's table were not recomputed here.

AC-2's "a commit changing any file outside `items_dir`" is read with the draft decision's "not a merge": a base merge brings such files in and is still not a change to the work (AC-1).

The simpler answer to the hand-resolved merge is the report's note; counting such a merge narrows AC-1's "merges of the base", so the decision would have to say so.

The text report's AFTER column keeps every commit after opening, so a row can show 1 there and still count as merged as opened; the note or a column should let a reader see why.
