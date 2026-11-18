# T-060 ship notes

## Summary

Ship round: no commit outside `docs/work-items` since the tests verdict's sha (03024a3), so `/code-review` and the acceptance reviewer did not run; the gate passed at the merged head and smoke passed. The tests verdict has no findings; the build's Not checked lines are carried below. Test plan: `factory gate T-060` (`make check`, `make smoke`). Gotchas: AC-5 (`[tried]`) is not met, so the item is not marked done.

## Timings (8-core Mac, warm build cache)

| Run | Before (origin/main 443c207) | After |
|---|---|---|
| `time make test` (`go test -count=1 ./...`) | 3m22s | 2m33s |
| `go test -count=1 ./internal/runner` | ~185s | ~60s |
| `go test -count=1 -v ./...`, `--- PASS` lines | 812 | 827 |
| `go test -list '.*' ./...`, names missing from the before list | | none |

AC-5 (`[tried]`) asks for under 60s and under 30s; neither is reached on this machine. `internal/runner`'s serial tests, which the item keeps serial (the pace tests set `FACTORY_*`, the adopt tests `PATH` and `ADOPT_*`), take about 47s by themselves; Go runs them before the parallel ones. `cmd/factory` (~140s) is all parallel already and is bound by process start-up (about 410s of system time across the run).

## Not checked

- Important: AC-5's times are not reached here (2m33s for `make test`, ~60s for `internal/runner`): the serial pace and adopt tests set a floor of ~47s for `internal/runner` that the item's scope keeps, and `cmd/factory` is bound by the processes its tests start. Getting under a minute needs a further item: the pace tests reading their `FACTORY_*` from the runner rather than the environment, and fewer `git` and binary processes per `cmd/factory` test.
- Nit: the fixtures of the other packages and `cmd/factory`'s other helpers (`plugGit`, `logGit`, `toolsGit`-based repos in `claim_test.go`, `tools_test.go`, `nextid_test.go`, …, `internal/brief`, `internal/items`, `internal/dashboard`, `internal/tools`) still build their repositories from scratch; the item named only `clone`, `newRepo` (three packages) and the runner's helpers.
- Nit: `TestNoTestIsLost` reads `443c207` and, once T-060 is done, the commit that made it done; a shallow clone without them fails the test. CI checks out with `fetch-depth: 0`.
- Nit: `TestNoTestIsLost` compares top-level tests and `t.Run` names written as string literals; a name built at run time (`fmt.Sprintf`) is not compared, so the `--- PASS` count is recorded by hand above.
