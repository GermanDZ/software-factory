---
judge: spec
verdict: fail
sha: 1efc84118bd345eaf85bd1d5a509a944d80de863
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-3: claim's exit status and message, reachable with a locked worktree or a git on PATH that fails the cleanup call |
| 2 one session's worth | yes | the push-failure path of `undo` and `pushFailed` in `internal/tools/claim.go` |
| 3 scope in and out | no | Scope vs AC-1 |
| 4 no open call | yes | Notes draft run-every-step and the kept push wording |
| 5 within the vision | yes | |

## Findings

- 3 scope in and out, Scope vs AC-1: Scope says both of undo's variants are covered, naming the runner's existing worktree's `switch --detach` (`internal/tools/claim.go:141-144`), but no criterion names a failed `switch --detach`: AC-1 is about a cleanup that "cannot remove the worktree", which only the new-worktree variant does (`worktree remove --force`, `:158-161`), and AC-2 is about `branch -D`. A build can meet every criterion and still drop `switch --detach`'s error, so the message says the worktree was put back when it was not. Smallest rewrite: extend AC-1 to "... whose cleanup cannot remove the worktree, or, when claim ran in the runner's existing worktree, cannot detach it, exits non-zero ... it says the worktree was kept and carries git's reason ...", or drop `switch --detach` from Scope and list it under "Left as they are".
