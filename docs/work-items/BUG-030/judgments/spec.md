---
judge: spec
verdict: pass
sha: 634252a3de8aae0a84fdaa446fc258a0d8b76d5a
step_hash: 39a04210de02
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2 and AC-3 each read a command's exit, its message and the origin's or clone's refs; fixtures are drafted in Notes |
| 2 one session's worth | yes | one error path in internal/tools/claim.go and three tests beside the race test |
| 3 scope in and out | yes | Scope names what changes and what stays (naming, fetch, interrupted-claim push, D-020 lock, T-095) |
| 4 no open call | yes | how to tell a held branch (ls-remote through the fetch URL, not parsing git's output), and the lookup-fails case, are drafted in Notes |
| 5 within the vision | yes | a clearer claim message for sessions, inside the factory's own tools |

## Findings

None.
