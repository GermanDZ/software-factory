---
judge: spec
verdict: pass
sha: 751673f31c03fe0840e8e7a2cc9b2ea763d9ff01
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-4 read from `factory state`/`factory next` on a fixture repository; AC-2 from `factory brief`; AC-3 from `factory evidence`, `factory pr`'s body and the tests judge's brief, the three places the checks-changed report already reaches (`internal/state/checks.go`, `internal/tools/checks.go`, `internal/brief/brief.go:105`) |
| 2 one session's worth | yes | a step and its skill, an adapter field, one graph edge, the paths fed to the existing checks report, two views; a plan can stage it |
| 3 scope in and out | yes | Scope: features only; bugs, chores and making it the default are out |
| 4 no open call | yes | Notes draft the default (off unless the adapter turns it on) as the agent's choice and name the `built` trap the plan settles; how the engine marks the acceptance commit and where the tests' paths are kept are the plan's design calls, bounded by AC-1 to AC-4 |
| 5 within the vision | yes | M3, `docs/vision.md:72`: the checks that judge a change out of the change's reach; the engine reports the change and gates nothing (D-117) |

## Findings

None.
