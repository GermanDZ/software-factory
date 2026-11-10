---
judge: tests
verdict: fail
sha: 5064ffa0d74e584e29de523eb09237a5400eb51a
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/cost_test.go:15` (`TestARetriedStepCountsItsCostOnce`) | `--- PASS: TestARetriedStepCountsItsCostOnce (2.67s)`; on base red: attempt 2 `cost_usd 0.9, want 0.4`, result `1.4, want 0.9`, report `$1.4, want $0.9`; same total `cost_usd 0.5, want 0` |

How AC-1 was tested: on the base it fails on its assertions, so it is not a build failure. The base logs the session's total. The test runs the real `Runner.Step` against a fake `claude` in a temp git repository. It then reads back the run log the runner wrote and folds it with `Report`. The code has to compute the expected per-attempt costs (0.4, 0, 0.3) from the fake's cumulative totals; the test does not hand them in. The "went down" subtest passes on the base too, since the base already logs each total as it is. That is the fallback the criterion keeps, and the other two subtests are red on the base. `TestStepResumesUntilTheStateIsReached` (`internal/runner/runner_test.go:77`) now expects $0.50 instead of $1.00, as the item's scope says. It is red on the base and passes on the branch. `go test -count=1 ./internal/runner/` passes: `ok  github.com/GermanDZ/software-factory/internal/runner 12.573s`.

The diff adds no decision and edits none. The logical view, the development view and the gotcha are up to date. Since 539d046, `5064ffa` moved the token baseline back into its own `sessionTokens`. The item's fix notes were not updated to match.

## Findings

- docs/work-items/BUG-009.md:33: the fix notes say `runner.Step` "takes both an attempt's tokens and its cost from" `prev`, but since 5064ffa the tokens come from a separate `sessionTokens` baseline, so an attempt with no `modelUsage` does not reset it (`internal/runner/runner.go:185`, `:197`); reword it to say `prev` carries the cost baseline and `sessionTokens` the token baseline.
