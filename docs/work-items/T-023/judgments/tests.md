---
judge: tests
verdict: pass
sha: 0a59469f2b0b7b4f0a265b0dd98e29562e32b96c
---

## Criteria

`factory evidence T-023` at 0a59469: every criterion passes on the branch and is red on the base (`does not build` for AC-1 to AC-3 and AC-5 to AC-7; a failed assertion on the rendered step for AC-4). The criteria that fail to build on the base would also fail by assertion: the state tests assert `Commented`, `Built`, `Verified` on an open pull request, and the base read any open pull request as `Shipped`. The tests reach the system: the state and runner tests use real temp git repositories through `Engine.Of` and `runner.Step`; the AC-1 and AC-3 tests run the built binary with a fake `gh` that fails on any call it does not know; the AC-4 test renders `sf-build`. What they assert is the engine's own output (states, next steps, notes the code builds from thread data), never a value the test handed back. The previous finding (T-028 AC-1 red in `cmd/factory`, from the commented paragraph's `/code-review`) is fixed by 0a59469: `make check` is green.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | internal/state/review_test.go:190; cmd/factory/review_threads_test.go:92 | ok github.com/GermanDZ/software-factory/internal/state 12.398s; ok github.com/GermanDZ/software-factory/cmd/factory 92.496s |
| AC-2 | internal/state/review_test.go:229 | ok github.com/GermanDZ/software-factory/internal/state 12.398s |
| AC-3 | cmd/factory/review_threads_test.go:159 | ok github.com/GermanDZ/software-factory/cmd/factory 92.496s |
| AC-4 | steps/steps_test.go:325 | ok github.com/GermanDZ/software-factory/steps 0.141s |
| AC-5 | internal/state/review_test.go:54; internal/state/review_test.go:258 | ok github.com/GermanDZ/software-factory/internal/state 12.398s |
| AC-6 | internal/state/review_test.go:89; internal/state/review_test.go:131; internal/runner/runner_test.go:481; cmd/factory/ship_test.go:1200 | ok internal/state 12.398s; ok github.com/GermanDZ/software-factory/internal/runner 4.700s; ok cmd/factory 92.496s |
| AC-7 | internal/runner/runner_test.go:660 | ok github.com/GermanDZ/software-factory/internal/runner 4.700s |
| smoke | `make smoke` | smoke: pass |

`make check`: every package ok (cmd/factory 196.318s, internal/state 44.604s, internal/runner 32.089s, steps 0.174s, tools/process 2.688s).

Diff checks: D-042 and D-043 are new files, `proposed`; D-024 is not edited, and D-042 names the consequence it supersedes. The BUG-006 gotcha is replaced, the architecture views, design.md's graph and table, the landscape row and the scenarios name the new reads and the `commented` state. The item's `status` is `in-progress`. The plan puts every AC-n in a stage, cites file:line facts, and keeps no owner question.

## Findings

- no findings
