---
judge: tests
verdict: pass
sha: 523a1635c30543b1a30c57bd6a45087bad14802c
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261201084732-9c9f786fd0ff
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/maxline_test.go:37` (spec loop: judge-spec then revise-item, BUG-1 left claimed, last line `--max 2 … BUG-1 next sf-judge-spec … run again`), `internal/runner/maxline_test.go:99` (failed last read still returns 2 results, no error); On base: red (fails) | `ok  github.com/GermanDZ/software-factory/internal/runner 2.795s` |
| AC-2 | `internal/runner/maxline_test.go:78` (max 2 and 10, two steps, `no item needs a session` once, no `--max`); On base: red (fails), since the base printed nothing at max 2 | `ok  github.com/GermanDZ/software-factory/internal/runner 2.795s` |
| AC-3 | `cmd/factory/sessiontest/maxline_test.go:11` (built binary, `--max 1`, exit 0, table on stdout with BUG-1 only, stderr `--max 1` line naming `BUG-2 next sf-judge-spec`); On base: red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/sessiontest 1.627s` |
| smoke | `make smoke` | `smoke: pass` |

Every test reaches the system (a real temp repository with a fake `claude`, the runner's real `Out`; AC-3 the built binary) and asserts lines the code printed, not values the test supplied; each is red on the base. `go test -count=1 ./internal/runner ./tools/process ./steps` passes (conformance, scenarios and architecture tests included). No `gate.md` at the head.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: the line at `--max` picks with the run's skip set, so a stuck item is not named (6c9de59, Not checked) | left: no commit since changed `internal/runner/runner.go`; it is the item's Scope ("with the same `skip` set") |
| Nit: on a paused base the `--max` line still says `run again to go on` (6c9de59, Not checked) | left |
| Nit: `factory run --max 0` prints a `--max 0` line with no step run (6c9de59, Not checked) | left |
| Nit: runner change and process-view update in separate commits (6c9de59, Not checked) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `cmd/factory/sessiontest/maxline_test.go` sits in the session group's package, reuses that package's `plug*` helpers, and calls `t.Parallel()` first in the test and its subtest |
| R-4 | held: `endAtMax` and `nextPick` print through `r.logf` (the runner's `Out`) and start only `git` through the existing `gitOut`; no `os.Stdout`, `os.Getenv` or bare `gh` |

Docs: `docs/architecture/process-view.md` describes the new end and names `Runner.endAtMax`; scenario `docs/architecture/scenarios/BUG-026.md` quotes the tests; D-160 is a new file, accepted by its owner verdict, and no accepted decision is edited. The item's `status: in-progress` claims nothing beyond the tests.

## Findings

- no findings
