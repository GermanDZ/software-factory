---
judge: spec
verdict: pass
sha: 7db872dc12d24ff6fbccc4bd9bd035a4ce8bc7c3
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | every AC-n is a state and next step, a `factory status` count, a brief, a rendered step or a run-log outcome, reachable with a fake `gh` on `PATH` |
| 2 one session's worth | yes | a plan can stage AC-5 to AC-7 (re-judging an open pull request, the steps' `to`/`back`) before AC-1 to AC-4 (threads) |
| 3 scope in and out | yes | Scope's last bullet; the AC references now point at AC-4 |
| 4 no open call | yes | AC-7 and its Notes draft say which steps count done where; state names, the answer form and how `verified` ends are left to the plan by name |
| 5 within the vision | yes | GitHub is the vision's forge; the route blocks nothing and the engine checks nothing new |

Both findings of the last verdict are answered: AC-7 covers the build ending at `shipped` and the ship ending at the review state (`runner.Step` counts `to` only when the next step is another's and `back` only on a changed state, internal/runner/runner.go:221-233, and both cases satisfy that), and Scope and Notes cite AC-4 for the build step's prose.

## Findings

None.
