---
judge: spec
verdict: pass
sha: ff46621555bae00798f49150b8085e397514b09f
step_hash: 95d10e9d3084
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 read `make test-churn`'s total and per-package lines (`tools/churn/main.go:102-104`) and a `tools/churn` test on the bound; AC-3 reads a writer's object store and what a parallel asker sees; AC-4 a helper started twice against one directory; AC-5 is `[tried]` with how to try it, a timing target (D-152 §2) |
| 2 one session's worth | yes | Notes split it into five stages (shared binary, `tools/process`'s tree, writers on shared histories package by package, the bound and its decision, the try) |
| 3 scope in and out | yes | Scope's Changes and Not in scope (engine behaviour, BUG-049's leftovers, test assertions, the gate) |
| 4 no open call | yes | Notes draft the ceiling of 86,500, alternates over worktrees, the per-run binary directory and lock, and the stamped build in `cmd/factory/binary_test.go:20` staying its own; the last spec finding is answered in AC-4, Scope and Notes |
| 5 within the vision | yes | only tests, test-only packages, the `Makefile` and the development view change |

## Findings

None.
