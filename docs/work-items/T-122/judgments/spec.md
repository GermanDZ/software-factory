---
judge: spec
verdict: pass
sha: d3d6d3fa3d0f520dd2f515f307a02e78bb2aa421
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4: `factory status` output and calls counted by a fake `gh`, as `cmd/factory/statustest/forgenone_test.go` does; AC-3's fake listing must be full (the bound) for the per-branch fallback to run, as Notes say a listing under the bound costs the one call |
| 2 one session's worth | yes | one lookup in `internal/state/state.go` (`GitHubPR` at 2529, `lookupPR` at 951, `staleOf`'s `e.LookupPR` at 789) |
| 3 scope in and out | yes | Scope: one listing for every path; out: review threads, paging past the bound, GraphQL |
| 4 no open call | yes | Notes draft the command, the bound, the newest-wins rule, the per-branch fallback, both paths sharing the listing, and a failed listing per D-196; the previous findings are answered |
| 5 within the vision | yes | a speed-up of `factory status`; no scope change |

## Findings

None.
