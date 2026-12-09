---
judge: spec
verdict: fail
sha: 41a08809eb3d51d6e61255c03d752bb7efa947b9
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1: claim's exit status and message, reachable with a git on PATH whose `worktree remove` fails |
| 2 one session's worth | yes | one function's error handling in `internal/tools/claim.go` |
| 3 scope in and out | no | Scope vs AC-1 |
| 4 no open call | no | Scope, Notes |
| 5 within the vision | yes | |

## Findings

- 3 scope in and out, Scope vs AC-1: Scope says "Report undo's failures in claim's error", but `undo` has four git calls on two paths (`internal/tools/claim.go:141-144`, the runner's existing worktree: `switch --detach` and `branch -D`; `:158-161`, a new worktree: `worktree remove --force` and `branch -D`) and runs after three failures (setStatus `:166`, commit `:178`, push `:304`), while AC-1 names only a failed `worktree remove` after a failed push. A build can meet AC-1 and leave the rest unreported, or change the rest with no criterion naming it. Smallest rewrite: either narrow Scope to "a failed `worktree remove` after a failed push; undo's other git calls and the setStatus and commit failures are left as they are", or add criteria, e.g. "AC-2 `factory claim <ID>` whose push fails and whose cleanup cannot delete the branch exits non-zero and its message says the branch was kept and carries git's reason" and "AC-3 `factory claim <ID>` whose claim commit fails and whose cleanup fails exits non-zero with the commit's error and the cleanup's, git's reason for each".
- 4 no open call, Scope/Notes: two calls a build would make and a later session reopen are not drafted. (a) Whether undo stops at its first failing git call or runs every step and reports each (a failed `worktree remove` then still tries `branch -D`, so the message can say which of the two were put back). (b) How "Not the push-failure wording" squares with AC-1, which itself replaces "its worktree put back" in the push-failure message: say the push clause and git's push reason stay as BUG-030 left them and only the cleanup clause changes. Smallest rewrite: add a `## Notes` with both, e.g. "undo runs every step and reports each failure (agent's choice); the push-failure part of the message is kept word for word, only the 'branch was deleted and its worktree put back' clause says what failed".
