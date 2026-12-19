---
judge: spec
verdict: fail
sha: f80128565996b881700dcc430910438ae382c64c
step_hash: 95d10e9d3084
release: v0.3.1-0.20261219134019-ce09f8a486a8
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope |
| 4 no open call | no | Notes |
| 5 within the vision | yes | |

## Findings

- 3 scope in and out, Scope: the change it scopes has already landed on main: df43500d (BUG-046) made the property build `wantPlain` from `Of(in.env)` (`internal/environ/locked_test.go:47-49`), the item's second option, and `go test ./internal/environ -count=20` passes at the claim (300b4bdb), so AC-1 holds before any build and names no change; rewrite Scope to say the fix is in df43500d and the item's only work is to confirm AC-1 at the base and ship it done with no code change (or park it), and say no generator change is in scope.
- 4 no open call, Notes: the item does not record whether the generator should still be changed to never return a nil env, now that the expectation side was fixed instead; a build would reopen that; add a Notes line recording the call (agent's choice: keep df43500d's `Of(in.env)` fix, leave the generator drawing nil, since a nil env is a real input `Locked` must handle).
