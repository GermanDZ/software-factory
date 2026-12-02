---
judge: spec
verdict: pass
sha: 8727d3107ba401855b03d3451d04c4fd526c9e40
step_hash: 39a04210de02
release: v0.2.1-0.20261201084732-9c9f786fd0ff
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 read `Runner.Out` and `Run`'s results on a fixture; AC-3 reads `factory run`'s exit code, stdout and stderr with a fake `claude` |
| 2 one session's worth | yes | one change at the end of `Run`'s loop (`internal/runner/runner.go:674`), two tests and a process-view line |
| 3 scope in and out | yes | Scope names the change, the tests and the view; leaves out `--max`'s default and counting (D-059), the table, `judge_rounds` and the exit code |
| 4 no open call | yes | the line's content, its wording, the inbox left out and the run log left as is are drafted in Notes as the agent's choice |
| 5 within the vision | yes | a run that says why it ended is the runner's own reporting; nothing touches the vision's scope or measures |

## Findings

None. The cited lines hold on the branch: the loop is `for steps < max` at `internal/runner/runner.go:674`, the budget, empty-pick and API-refusal lines are at 679, 718 and 798, `logf` writes `factory: ` lines to `Runner.Out`, which `factory run` sets to stderr (`cmd/factory/internal/cli/cli.go:136`), and `--max` defaults to 20 (`cmd/factory/internal/cli/cli.go:434`).
