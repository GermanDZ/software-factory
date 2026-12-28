---
judge: spec
verdict: fail
sha: fe68635b935c41e9fbd0502809d7f428ae68c420
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4: files in the stage, the stub's recorded arguments, what the command prints. AC-5: `[tried]` is right, since real walks spend money, and it names the commands |
| 2 one session's worth | yes | one script, its test, two documents |
| 3 scope in and out | no | Scope In, against Notes line 4: the seed adapter's spending cap |
| 4 no open call | no | Notes line 4 (inception's cap) and Notes line 2 (the decision superseded) |
| 5 within the vision | yes | M4, the stage a study walks |

## Findings

- 3 scope in and out, Scope In and the acceptance list: Notes line 4 recommends that the roadmap seed's adapter set `session: {max_budget_usd: 1}`, but Scope In does not list that change and no criterion checks it. The seed's adapter has no `session:` today (`tools/stage/stage.sh`, `seed_roadmap`), and an unset `max_budget_usd` means no cap (`internal/adapter/adapter.go:701`). A build that meets every criterion could therefore leave a walk's `run`, `step` and `file` sessions uncapped. Add the seed adapter's cap to Scope In, and add to AC-2 that the stub is also called with `--max-budget-usd 1.00`.
- 4 no open call, Notes line 4: "a nested session costs at most a dollar" is false for `factory inception`, which AC-3 and AC-5 (J-6) run. It reads no adapter from the clone and passes a fixed $10 cap (`internal/runner/runner.go:1434`). The spending call the owner judge will take thus rests on a wrong figure. Say that the seed's cap covers `run`, `step` and `file`, per session attempt, and that `inception` keeps its $10. Then draft the call on that $10: accept it for J-6's walks and list changing it under Out, or name the item that would change it.
- 4 no open call, Notes line 2: it has the build supersede D-147, which is already superseded by D-148 (accepted; its point 1 carries D-147's points 1 to 6 over unchanged). Name D-148 as the decision superseded in part, for the point 1 it carries over from D-147.
