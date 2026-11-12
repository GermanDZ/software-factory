---
judge: tests
verdict: fail
sha: a3d7f0560929b3cc86f35d2742b59b96e745b296
---

## Criteria

`factory evidence T-023` at a3d7f05 shows every criterion passing on the branch and red on the base, 42c4071. AC-1 to AC-3 and AC-5 to AC-7 read `does not build`. AC-4 is a failed assertion on the rendered step. The criteria that don't build on the base would also fail by assertion. Their tests assert `Commented`, `Built` and `Verified` on an open pull request, but the base reads every open pull request as `Shipped` and has no thread reads.

The tests reach the system. The state tests go through `Engine.Of` on real temp git repositories. The runner tests go through `runner.Step`. The AC-1 and AC-3 tests run the built binary with a fake `gh` that fails on calls it doesn't know. The AC-4 test renders `sf-build`.

The assertions are on output the engine produced: states, next steps, and notes it built from thread data. For AC-2, the binary test feeds a resolved thread (PRRT_c) through `GitHubThreads` and expects it not to be counted ("3 open, 1 answered"), so "resolved is not counted" is not just a value the fake left out.

Since the last verdict (0a59469), the only code change outside `docs/work-items` is the merge of origin/main (83eab95). Its one conflict, in `docs/architecture/scenarios.md`, was resolved by keeping both scenarios and renumbering the review scenario to 23.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | internal/state/review_test.go:190; cmd/factory/review_threads_test.go:92 | ok github.com/GermanDZ/software-factory/internal/state 11.083s; ok github.com/GermanDZ/software-factory/cmd/factory 67.772s |
| AC-2 | internal/state/review_test.go:229 | ok github.com/GermanDZ/software-factory/internal/state 11.083s |
| AC-3 | cmd/factory/review_threads_test.go:159 | ok github.com/GermanDZ/software-factory/cmd/factory 67.772s |
| AC-4 | steps/steps_test.go:325 | ok github.com/GermanDZ/software-factory/steps 0.160s |
| AC-5 | internal/state/review_test.go:54; internal/state/review_test.go:258 | ok github.com/GermanDZ/software-factory/internal/state 11.083s |
| AC-6 | internal/state/review_test.go:89; internal/state/review_test.go:131; internal/runner/runner_test.go:481; cmd/factory/ship_test.go:1200 | ok internal/state 11.083s; ok github.com/GermanDZ/software-factory/internal/runner 11.859s; ok cmd/factory 67.772s |
| AC-7 | internal/runner/runner_test.go:660 | ok github.com/GermanDZ/software-factory/internal/runner 11.859s |
| smoke | `make smoke` | smoke: pass |

`go test -count=1 ./...` passes in every package (cmd/factory 259.352s, internal/state 85.212s, internal/runner 52.723s, steps 0.132s, tools/process 4.868s).

Diff checks. D-042 and D-043 are new files with status `proposed`. D-024 is not edited, and D-042 names the consequence of D-024 it supersedes. `docs/architecture/README.md` and the logical view both say sixteen states. The landscape row names `commented`. The item's `status` is `in-progress`. The plan puts every AC-n in a stage, cites its facts by file:line, and leaves no owner question.

## Findings

- docs/architecture/scenarios.md:58: the Summary table stops at row 22 and has no row for scenario 23 ("A review thread on an open pull request sends the item back to the build"), which this branch adds at docs/architecture/scenarios.md:618; add a row `| 23 | A review thread on an open pull request sends the item back to the build | `state`, `cmd/factory`, `brief`, `runner`, `steps` (build, ship) | D-042, D-043 |`.
