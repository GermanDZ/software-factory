---
judge: spec
verdict: pass
sha: 215789c02cb8aaf8949bec31677c02c4c07b32a8
step_hash: 39a04210de02
release: v0.3.1-0.20261207194354-85fbe4c7f511
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-4 each a command's exit code and output on a fixture, plus `git worktree list`, refs and file content compared before and after |
| 2 one session's worth | yes | one flag on one tool, reusing `baseTip`'s scratch-worktree pattern, `collectEvidence`, `fillBase` and `checksSection` unchanged |
| 3 scope in and out | yes | Scope names the flag and its table; "Not changed" names the flagless path, the merged path, `factory pr`, the runner and the gate |
| 4 no open call | yes | Notes draft the three calls: flag not fallback, `origin/<branch>` via `Engine.Ref` without fetching, scratch worktree removes only itself |
| 5 within the vision | yes | a change to the engine's tools (In scope); it reads git and grades nothing |

Engine.Ref is at `internal/state/state.go:878`, not 867 as Scope cites; the build should use the function, not the line.
