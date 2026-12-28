---
judge: spec
verdict: pass
sha: c2641984ee3bdede49ed9772301491cadf21d1d8
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is `make check`'s answer to an arm file; AC-2 the sessions a stubbed run starts and the states its case repositories reach; AC-3 the report; AC-4 is a paid run and a judgment on its result, the owner's, marked `[tried]` with the command |
| 2 one session's worth | yes | the arm format, the replay run and its report, and the development view; a plan can stage the arm and the report apart |
| 3 scope in and out | yes | Scope names the three parts; Not in scope names the real route and steps, judge-eval's arms and the effort arm |
| 4 no open call | yes | Notes give the options for how the session is joined and for a plan with owner questions, and hand both to the plan; Scope has the format recorded as a decision extending D-130 and D-223 §6 |
| 5 within the vision | yes | this repository's benchmark tooling; the engine and the step library stay as they are |

## Findings

None.

Notes for the plan, not findings:

1. A text arm rebuilds the factory with one edited step file (`tools/judgeeval/evalcase/prepare.go:21`), and `Arm.Apply` leaves the frontmatter as it is (`arm.go:97`). Joining the steps also touches the route or a step's `to:`, so do it in the arm's copy of the source, never in `steps/` or the engine.
2. Bugs run the build step too. If the joined session is an edited `steps/build.md`, its added text must not reach T-107 and T-108, the two `kind: bug` cases, or AC-2's "as the baseline does" fails for them.
3. For AC-3, `report.json` already holds each run's `seconds` (`tools/replay/report.go`, `Result`); the printed table has no seconds column, and the JSON has no totals per arm.
4. The count in AC-2 is of the plan and build sessions. The baseline may also run a questions judge between them, and both run the spec judge, the tests judge and ship. Settle what the arm does with open owner questions in the decision, and have the report show a case that stopped there, since it would otherwise read as a cheaper arm.
