---
judge: tests
verdict: pass
sha: 2f5cb75f886a8aca6cf873ccb4a6ff928049bc67
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `cmd/factory/sessiontest/runtmp_test.go:269` (two cases: `STATICCHECK_CACHE` named; none, with a `HOME` of the test's own) | pass; on base red (fails). A real `factory run` on a git fixture; a fake session and the gate command write files, and the test lists the operator's directory before and after and stats the directories they wrote to |
| AC-2 | `cmd/factory/sessiontest/runtmp_test.go:310` | pass; on base red (fails). The fake session measures both directories on disk at each step's start; two separate 1 MiB caps would leave 1200 KiB and fail it |
| AC-3 | `internal/runner/sandbox_bug054_test.go:39` (three cases: a value outside the fence, none, a `go` that does not answer) | pass; on base red (fails). Run again with `-v`: all three cases ran under the real sandbox, none skipped |
| mutants | the evidence's column | 0/0 for each criterion: the mutants made did not compile, so the column says nothing |
| smoke | `make smoke` | `smoke: pass` |
| inherited environment | `STATICCHECK_CACHE=<dir> go test -count=1 -p 1 -parallel 4 ./cmd/factory/sessiontest ./internal/runner` | both packages ok and the directory stayed empty, so the item's trap (a run's gate has the variable set) is covered |
| docs | `go test -count=1 ./tools/process` | ok; the process and physical views, the scenarios, the gotcha and D-265 describe the change |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the new tests sit in `sessiontest`, and each test and subtest calls `t.Parallel()` first |
| R-4 | held: the runner's change only adds to the environment it is given, with no process-wide read or bare command |

## Findings

- no findings
