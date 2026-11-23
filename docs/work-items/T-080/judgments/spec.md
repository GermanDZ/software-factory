---
judge: spec
verdict: pass
sha: ee9e2d1fcf04307e7619ceea5a7e4239512ff505
step_hash: 39a04210de02
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is the generated-skill drift test; AC-2 and AC-4 are read from the fake session's prompt and the allowed tools the runner passes it (`internal/runner/runner.go:1240`, `--allow-cmd`); AC-3 is the report on origin's `docs/study-<date>` and the run-log line; AC-5 is the walks started and the prompt for each flag |
| 2 one session's worth | yes | The step and skill, the study runner over T-079's walk runner (`internal/runner/walk.go`), the report check and `--analyze` are separable stages a plan can cut, each one session |
| 3 scope in and out | yes | `## Scope` names In (step, command, flags, report shape, check, `product.filings`, views) and Out (measuring findings, T-081; parallel walks; a schedule; judging a finding) |
| 4 no open call | yes | The report's place, shape and row states, what makes a finding, what the engine checks, observe as the tool's absence, the analyst's model, a stuck walk and `--analyze` are drafted in Notes as agent's choices; `product.filings` already exists and is capped (`internal/adapter/adapter.go:127`, `:260`) |
| 5 within the vision | yes | `docs/vision.md` scope line 37 and M4 (line 73) name this report and its observed start (D-140 §6, §10) |

## Notes for the plan

The plan should pin the report's row format so AC-3's "row for every expectation, by id" reads one way (for example a row naming the journey id, the persona id and the `E-n`), and say which date names the branch when a study's walks cross midnight, since T-079 names it by each walk's local day.
