---
judge: spec
verdict: pass
sha: 74f255b1b543fa1528aa09ad45ea9698d497fc39
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4: each is a command's output (`factory brief`, `--json`, `--step build`, the inbox's filing input) or a derived state (`factory status`), reachable with the fake forge threads and issues the existing CLI and inbox tests already use |
| 2 one session's worth | yes | one brief change (fence the thread notes, a JSON field), two step bodies, one view; the plan can split brief and steps if needed |
| 3 scope in and out | yes | `## Scope` lists the changes and leaves out the authors read (D-043 §6, D-066), the answer forms, and any engine filter (D-001) |
| 4 no open call | yes | stop phrase and fence/label are drafted decisions in Notes; the owner question on other forge text carries a recommendation already worded into AC-3, so the questions judge can settle it without holding the item |
| 5 within the vision | yes | the brief and the step library are in scope; the item adds no gate or grading (vision, Out of scope) |

## Findings

None. Observations for the plan, not failures: AC-1's heading sentence should be the fixed label the second Notes draft names, so the conformance test can find it; `--json` is a global flag (`factory --json brief <ID>`), and AC-2's `factory brief <ID> --json` should be read as that; AC-4 may already hold today (`internal/state/state.go:572` parks only from `status: parked`), so its test guards against a regression rather than driving a change.
