---
judge: tests
verdict: pass
sha: 03024a333846f7d46adb78c80442a75b6710ecb4
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/fixture_test.go:12`, `internal/state/fixture_test.go:16`, `internal/runner/fixture_test.go:16` (`TestFixturesCopyOneBase`) | `--- PASS` in each; `ok cmd/factory 3.094s`, `ok internal/state 2.362s`, `ok internal/runner 2.061s`. On base: red (does not build, no `internal/gitfixture`). The assertion would still fail there: on base each fixture runs its own `git init`/`commit` a second apart, so the root commits differ. The tests check real temp repositories: the root sha, an empty first tree, the adapter on `origin/main`, each copy's own remote URL, and that one copy's commit, push and config change don't show up in another's. In `cmd/factory` it calls `clone` with two different item maps and `newRepo` |
| AC-2 | `internal/runner/env_test.go:16` (`TestRunnerEnvReachesClaudeAlone`) | `--- PASS`, `ok internal/runner`. On base: red (does not build, no `Runner.Env`). Without the `cmd.Env` append in `runner.go:1101` the fake claude's `env` record would have no `X=1`, so the test fails. The tool record (the `noop` override as before and after tool, with `FACTORY_` present) has no `X`, and `os.LookupEnv("X")` is unset. Only `r.claude` reads `r.Env`; `childEnv`, `shellIn`, `gh` and `git` are unchanged in the diff |
| AC-3 | `tools/process/runnerparallel_test.go:193` (`TestRunnerTestsRunInParallel`) | `--- PASS`, `ok tools/process`. On base: red (fails). It parses the real `internal/runner` tests and also checks itself against a bad package: fake vars set via `t.Setenv`/`os.Setenv`/range lists, an unlisted serial test, a missing `t.Parallel()`, a listed test that sets no serial var, a missing listed test, and a dynamic key. Exempt list: 6 tests (pace and adopt) |
| AC-4 | `tools/process/testnames_test.go:76` (`TestNoTestIsLost`) | `--- PASS`, `ok tools/process`. On base: red (fails). I counted the `--- PASS` lines by hand: `go test -count=1 -v ./...` at head gives 827, every package ok. At 443c207 (a `git archive` copy) it gives 799; `cmd/factory`, `tools/bench` and `tools/process` partly fail there for lack of `.git`. Head is at or above base in every package (cmd/factory 323≥314, runner 184≥180, state 101≥99, the rest equal or higher) |
| AC-5 [tried] | none | waiting for a try. The criterion is wall-clock time on given hardware, which no test can reach from outside, so the mark stands |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: AC-5's times are not reached here (2m33s / ~60s) (e9ff33c, ship-notes `## Not checked`) | left: AC-5 is `[tried]` and belongs to the person's try. No commit since has changed the files it names |
| Nit: other packages' fixtures and `cmd/factory`'s other helpers still build their repositories from scratch (e9ff33c) | left: the item's scope named only `clone`, the three `newRepo`s and the runner's helpers |
| Nit: `TestNoTestIsLost` reads `443c207`, so a shallow clone fails it (e9ff33c) | left: CI checks out with `fetch-depth: 0`, and no commit since has changed `testnames_test.go` |
| Nit: `TestNoTestIsLost` compares literal names only, so the `--- PASS` count is recorded by hand (e9ff33c) | left: this round re-counted by hand (827 at head, at or above base in every package; see AC-4) |

## Findings

- no findings
