---
judge: spec
verdict: pass
sha: a7568d335c0f6d0dbef66028a87996658feea3b6
step_hash: 39a04210de02
release: v0.2.1-0.20261129093951-989f28a42de1
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 reach gate.md, the draft's body and state, the run log, and `factory status`/`next` output (state, next none, DETAIL); AC-4 is `[tried]` with how to try it, needing kaze-webapp's adapter and a branch there |
| 2 one session's worth | yes | adapter field, the gate tool's exit handling, the pr body, one state route for the handed-off draft, tests, one view |
| 3 scope in and out | yes | Scope's In and Out |
| 4 no open call | yes | Notes: the adapter field over a hard-coded 3, and the hand-off as the repository's merge policy (to be drafted as a proposed decision); AC-3 now says what a push does |
| 5 within the vision | yes | Notes place the hand-off as a merge policy like `merge: owner`, no `needs-person` row and no stop of the line, so vision.md's "Stopping for a human" and the waiting-on-a-person measure hold |

The previous verdict's two findings are addressed: AC-3 names the route (shipped, next none, a DETAIL) and that the hand-off does not survive a push, and Notes record the merge-policy reading as the agent's choice. The code claims hold: `internal/tools/gate.go:229-231` returns an error for every non-pass result, `internal/tools/pr.go:150` drafts for a red gate, and `internal/runner/runner.go:483-485` retries until stuck.
