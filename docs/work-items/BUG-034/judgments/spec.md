---
judge: spec
verdict: pass
sha: d06ca812323bea6836e2ccb4b010d4b4921bb3ae
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-3: a marker file each hook writes, read after whole commands |
| 2 one session's worth | yes | two git helpers (`internal/tools/git.go:17-33`, `internal/runner/runner.go:2080`) |
| 3 scope in and out | yes | Scope: the tools' and runner's git in, a session's own and the operator's by hand out |
| 4 no open call | yes | Notes: draft decision that the operator's hooks are skipped too |
| 5 within the vision | yes | |

The previous findings hold as fixed: AC-3 now runs `adopt` with no adapter on origin's default branch, so `adoptRefusal` (`internal/runner/adopt.go:121-126`) no longer stops it before the worktree add, and the cited lines match the code (`gate.go:165`, `:236`; `claim.go:105`, `:180`, `:184`; `done.go:43`). The only other git the tools start, `CommitOnRef`'s closure (`internal/tools/steer.go:38`), runs plumbing that runs no hook, and its push and fetch go through `git()`.
