---
judge: spec
verdict: pass
sha: 7ebed92aef8d2e7bd4fb70390dcfb492b156b362
step_hash: 39a04210de02
release: v0.3.1-0.20261207194354-85fbe4c7f511
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are a command's stdout, stderr and exit code on fixture repositories; `cmd/factory/statustest/cli_test.go:124-141` already runs `next` that way, and `cmd/factory/internal/factorytest/ownerjudge.go` gives a fixture with the owner judge and a proposed decision |
| 2 one session's worth | yes | one print in the `next` case, `cmd/factory/internal/cli/cli.go:596-611`, and two tests |
| 3 scope in and out | yes | Scope names the stderr line as the change and keeps stdout, `--json`, the pick order, the no-ready exit and `status` out |
| 4 no open call | yes | stderr versus stdout, the field order, no line under `--json` and the chore kind are drafted in Notes; the separator is left to the build, with the tests matching on the four fields, so AC-1's two-space line is an example |
| 5 within the vision | yes | an M4 chore on the engine's own output, from study finding 2026-12-06/F-11 |

## Notes for the build

One thing in Notes does not match the code: `factory status` has no title column. Its rows are `ID STATE NEXT BRANCH DETAIL` (`cli.go:1149-1194`). So "the same fields as the item's status row" means id, state and next in status's order, with the title added last. The layout the item drafts already reads that way, so nothing has to be reopened. Line references in Why have moved since filing (the bare print is now `cli.go:610` and the usage line `cli.go:631`).
