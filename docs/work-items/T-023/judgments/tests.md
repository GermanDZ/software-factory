---
judge: tests
verdict: fail
sha: 38501d6b8c2127b9d475f137eabb34e14424a0ce
---

## Criteria

Every T-023 test is red on the base (`does not build`, or for AC-4 a failed assertion on the rendered step). The binary tests exercise the real binary with a fake `gh` that fails on unknown calls, and the state and runner tests use real temp git repositories. The evidence table reads `fail` for AC-1, AC-3 and AC-6 because it runs `./cmd/factory` as a whole package. Run alone, those T-023 tests pass. The package fails on T-028 AC-1 (see Findings).

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | internal/state/review_test.go:190; cmd/factory/review_threads_test.go:92 | ok internal/state; `--- PASS` (cmd/factory, run alone); package `FAIL github.com/GermanDZ/software-factory/cmd/factory` |
| AC-2 | internal/state/review_test.go:229 | ok github.com/GermanDZ/software-factory/internal/state 76.759s |
| AC-3 | cmd/factory/review_threads_test.go:159 | `--- PASS` (run alone); package `FAIL github.com/GermanDZ/software-factory/cmd/factory` |
| AC-4 | steps/steps_test.go:325 | ok github.com/GermanDZ/software-factory/steps 0.161s |
| AC-5 | internal/state/review_test.go:54; internal/state/review_test.go:258 | ok github.com/GermanDZ/software-factory/internal/state 76.759s |
| AC-6 | internal/state/review_test.go:89; internal/state/review_test.go:131; internal/runner/runner_test.go:481; cmd/factory/ship_test.go:1200 | ok internal/state; ok internal/runner 50.257s; `--- PASS` (TestPR, run alone) |
| AC-7 | internal/runner/runner_test.go:660 | ok github.com/GermanDZ/software-factory/internal/runner 50.257s |
| smoke | `make smoke` | smoke: pass |

## Findings

- cmd/factory/review_test.go:28: T-028 AC-1 (`TestTheBuildReviewsItsBranch`) fails on this branch with "/code-review at 1832 is not between Finish every stage (2366) and Done means (3720)", so `go test ./cmd/factory` and `make check` are red. The cause is the new `commented` paragraph in steps/build.md:49 ("Run `/code-review` on your fix commits only"), which puts the first `/code-review` before "Finish every stage". Smallest fix: in steps/build.md:49, refer to the review paragraph below without the literal `/code-review` (for example "the review below covers only your fix commits"), or have the test search for the branch-diff `/code-review` after `finish`. Then run `go test ./steps -update` and `make check`.
