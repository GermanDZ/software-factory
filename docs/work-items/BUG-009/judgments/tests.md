---
judge: tests
verdict: pass
sha: 539d046194b8cf3cb9c8b1702c35edb55675b59c
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/cost_test.go:15` (`TestARetriedStepCountsItsCostOnce`) | `--- PASS: TestARetriedStepCountsItsCostOnce (4.22s)`; on base red: attempt 2 `cost_usd 0.9, want 0.4`, result `1.4, want 0.9`, report `$1.4, want $0.9` |

AC-1 is tried as follows. On base it fails on its assertions, not on a build: the base logs the session's total. The test runs the real `Runner.Step` against a fake `claude` on a temp git repository, reads back the run log file the runner wrote, and folds it with `Report`. The expected per-attempt costs (0.4, 0, 0.3) are differences the code has to compute from the fake's cumulative totals, not values handed to it, and the fallback case (total going down) is covered. `TestStepResumesUntilTheStateIsReached` (`internal/runner/runner_test.go:77`) changes from $1.00 to $0.50, as the item's scope says; it passes on the branch.

The diff appends no decision and edits none. The logical view's run log, the development view's test table and the gotcha on cumulative `total_cost_usd` are brought up to date. The item stays `in-progress`, and its fix notes claim no more than the tests show.

## Findings

- no findings
