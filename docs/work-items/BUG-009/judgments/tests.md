---
judge: tests
verdict: pass
sha: 8f5dc8332445d285f34001e748ce22acfc28112f
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/cost_test.go:15` (`TestARetriedStepCountsItsCostOnce`) | `--- PASS: TestARetriedStepCountsItsCostOnce (2.42s)`, all three subtests pass; on base red: attempt 2 `cost_usd 0.9, want 0.4`, result `1.4, want 0.9`, report `$1.4, want $0.9`; same total `cost_usd 0.5, want 0` |

How AC-1 was tested: on the base it fails on its assertions, not on a build, because the base logs the session's total. The test runs the real `Runner.Step` against a fake `claude` in a temp git repository. It reads back the run log file the runner wrote and folds it with `Report`. The expected per-attempt costs (0.4, 0, 0.3) are differences the code has to compute from the fake's cumulative totals; the test does not hand them in. The "went down" subtest would pass on the base too, because the base already takes each total as it is. That is the fallback the item's scope keeps from D-026 §2, and the other two subtests are red on the base. `TestStepResumesUntilTheStateIsReached` (`internal/runner/runner_test.go:77`) now expects $0.50 instead of $1.00, as the scope says. `go test -count=1 ./internal/runner/` gives `ok  github.com/GermanDZ/software-factory/internal/runner 11.067s`.

The diff adds no decision and edits none. The logical view, the development view and the gotcha on cumulative `total_cost_usd` are up to date. The previous verdict's finding at 5064ffa is answered by 8f5dc83: the fix notes now say `prev` carries the cost baseline and `sessionTokens` the token baseline, which matches `internal/runner/runner.go:184-200`. The item stays `in-progress`, and its notes claim no more than the tests show.

## Findings

- no findings
