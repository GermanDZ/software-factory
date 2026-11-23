---
judge: spec
verdict: pass
sha: c632c3e2cdf632494423f58fba045f967e658bff
step_hash: 39a04210de02
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 a test's failure; AC-2 the stage's argv, env and working directory and the prompt; AC-3 the files and the pushed branch on origin; AC-4 the run log and the data file; AC-5 the exit, the output and the removed directory |
| 2 one session's worth | yes | a plan can stage it: the step and skill; the adapter's two commands and the stage's lifetime; the record, data, commit and push |
| 3 scope in and out | yes | Scope: In and Out (T-080, browsers, T-082) |
| 4 no open call | yes | Notes draft the stage contract, the record's place and sections, the runner-written frontmatter, the timeout and process group, the model, the branch and worktree, and the product read (D-141 §5, as D-143) |
| 5 within the vision | yes | vision.md In scope line 37; D-140 §5.3 to §5.5 |

## Notes

The previous verdict's three findings are taken: AC-3 now pushes `docs/study-<date>` and names whose day and where the repeat is counted; AC-5 covers a failing `commands.stage`; Notes draft the walk's read of the product directory. One citation is stale and is the plan's to fix, not a finding: `internal/adapter/adapter.go:395` is `Rounds`, not `session.max_budget_usd`.
