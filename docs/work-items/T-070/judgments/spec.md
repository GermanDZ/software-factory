---
judge: spec
verdict: pass
sha: 607ebc4ef6e6ced2df8ca46c0021eb34af40d047
step_hash: 39a04210de02
release: v0.1.1-0.20261120145116-53098a5ff9ed
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 read `factory status` and `--json` on fixture branches; AC-3 and AC-4 read the generated skills and rendered briefs, each named by a test |
| 2 one session's worth | yes | a feature, so a plan can split it: the engine's stop read (AC-1, AC-2), then the two steps and the regenerated skills (AC-3, AC-4) |
| 3 scope in and out | yes | Scope names the record, the route, the two steps and the views; it leaves out other stop kinds, a wrong plan and counting stops toward `judge_rounds` (T-055) |
| 4 no open call | yes | the record's place, the one routed kind, the build's push and the route to `sf-revise-item` are drafted in Notes; whether a rewritten item with a plan is re-planned is left to the plan to record |
| 5 within the vision | yes | it keeps the engine reading a file a session wrote (D-001) and takes a stop away from the owner, as the vision's out-of-scope line on stopping for a human asks |

## Notes for the plan

The Scope says a current `spec-mismatch` stop routes "whatever the branch holds", while AC-1 names only the `building` and `planned` branches; the plan should say whether a stop on a branch with every criterion named, or with an open pull request (a build fixing a refuted or commented item), routes too, and test it if so. The line numbers the Why cites in `internal/state/state.go` have moved (the `building` case is at :836-837 on this branch); the plan should cite them afresh.
