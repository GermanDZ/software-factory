---
judge: tests
verdict: pass
sha: 201538075be46c3170b545f9e1c3c4de5b534ab1
---

## Criteria

`factory evidence T-023` at 2015380 shows every criterion passing on the branch and red on the base (42c4071). AC-4 fails an assertion on the base's rendered step. The other criteria read `does not build`, and their assertions would also fail there: they expect `Commented`, `Built`, `Verified` or `Refuted` on an open pull request, and the base reads every open pull request as `Shipped` and reads no threads.

The tests reach the system. The state tests go through `Engine.Of` on real temp git repositories. The runner tests go through `runner.Step` with a fake claude. AC-1 and AC-3 run the built binary with a fake `gh` that answers `pr list` and `api graphql` and fails on anything else. AC-4 renders `sf-build`.

The assertions are on states, next steps and notes the engine produced from thread data, not on values echoed from a fixture. AC-2's "resolved is not counted" is also proved on the binary: a resolved thread (PRRT_c) goes through `GitHubThreads` and is left out of "3 open, 1 answered".

Since the last verdict (a3d7f05), the only change is 2015380. It adds the scenario 23 row to the scenarios summary table, which answers that verdict's one finding.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | internal/state/review_test.go:190; cmd/factory/review_threads_test.go:92 | ok github.com/GermanDZ/software-factory/internal/state 50.727s; ok github.com/GermanDZ/software-factory/cmd/factory 189.494s |
| AC-2 | internal/state/review_test.go:229 | ok github.com/GermanDZ/software-factory/internal/state 50.727s |
| AC-3 | cmd/factory/review_threads_test.go:159 | ok github.com/GermanDZ/software-factory/cmd/factory 189.494s |
| AC-4 | steps/steps_test.go:325 | ok github.com/GermanDZ/software-factory/steps 0.140s |
| AC-5 | internal/state/review_test.go:54; internal/state/review_test.go:258 | ok github.com/GermanDZ/software-factory/internal/state 50.727s |
| AC-6 | internal/state/review_test.go:89; internal/state/review_test.go:131; internal/runner/runner_test.go:481; cmd/factory/ship_test.go:1200 | ok internal/state 50.727s; ok github.com/GermanDZ/software-factory/internal/runner 38.161s; ok cmd/factory 189.494s |
| AC-7 | internal/runner/runner_test.go:660 | ok github.com/GermanDZ/software-factory/internal/runner 38.161s |
| smoke | `make smoke` | smoke: pass |

`tools/process` passes too (3.234s).

Diff checks:

- D-042 and D-043 are new files with status `proposed`, and D-024 is not edited.
- The logical view and the README both say sixteen states.
- Scenario 23 is in the summary table and in the body, and the planned row for review threads is gone.
- The BUG-006 gotcha is replaced by the new route.
- The item's `status` is `in-progress`.
- The plan puts every AC-n in a stage, cites its facts by file:line, and leaves no owner question.

## Findings

- no findings
