---
judge: spec
verdict: pass
sha: f2d9e85076ee969551b94100a572e6290b685ff6
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are read from `factory status --all`'s state and reason on fixture items |
| 2 one session's worth | yes | two checks in `items.Parse`/`add` (`internal/items/items.go:104-115`, `:194`) and their tests |
| 3 scope in and out | yes | Scope: id and status in; `kind`, `priority`, `milestone` out |
| 4 no open call | yes | the four statuses are process.md §1's; a file with no `id` keeps taking its file name's (`add`), which neither criterion changes |
| 5 within the vision | yes | an engine fix to reading items; no scope or measure touched |

A builder note, not a finding: a file with no `status:` line is "not one of the four" by the title's words; process.md §1 makes the field required, so reading it unready too follows the item as written.
