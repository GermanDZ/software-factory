## Summary

factory's logic is `cli.Run(ctx, args, dir, env, stdin, stdout, stderr) int` (`cmd/factory/internal/cli`); `main` is a thin wrapper. The runner, the tools and the forge lookups take the environment they were given (`internal/environ`), so `factorytest.Factory`, `ShipRun` and `ToolsRun(Bin, …)` run commands in-process, many at once. D-102 (proposed) records the calls.

Ship: the tests judge's pass (fa17c21, at e8928b4) holds for this head: no commit outside `docs/work-items` since its sha, so `/code-review` and the acceptance reviewer did not run. The gate passed at fa17c21, smoke passed. Under load `make check` ran 42–90s per cmd/factory package, so AC-5 (a `[tried]` criterion) stays open for a person.

Gotchas: AC-5's 60s/30s targets are not met under load; the remaining time is git processes (T-062's ground).

## Timings

On the builder's 8-core Mac, with other sessions' work loading it (load average 57–67), so the numbers compare poorly with T-062's 1m36s:

- `make test` at the branch's start (T-062, measured 2026-11-19 on an idle machine): 1m36s.
- `go test -count=1 ./...` after the refactor, helpers still on the binary: 1m38s (250 s user, 347 s sys).
- `go test -count=1 ./cmd/factory/...` with the helpers in-process: 1m06s; claimtest 54s, gatetest 65s, mergetest 58s, prtest 56s, sessiontest 54s, statustest 30s (before: gatetest 74s, mergetest 65s, prtest 61s, claimtest 60s, sessiontest 60s).
- `make test` at the tip, under load average 67: 1m53s (287 s user, 395 s sys); gatetest 87s, mergetest 77s, prtest 74s, claimtest 73s, sessiontest 72s, internal/runner 85s.

What the factory process cost was not most of a test's time: each test still starts git many times (its fixture, the engine's reads, claim's pushes, the gate's shells), and that is what dominates. AC-5 is waiting for a try on an idle machine.

## Not checked

- Important: AC-5 (under 60s for `make test`, under 30s per cmd/factory package) is not met on this machine under load, and the numbers above suggest it will not be met on an idle one either: the remaining time is the git processes, which T-064 leaves (T-062's ground). The person trying AC-5 judges it.
- Nit: `T-064 AC-4`'s pass count runs only with `T064_PASS_COUNT=1`, as it runs the whole suite twice; it was run here: 801 `--- PASS` lines at f3d1ced, 829 at the tip.
- Nit: the dashboard's budget reads (`runner.BudgetFor`, `ReadUsage`) and its forge writes (`tools.OpenPR`, `tools.OpenIssue`) still use the process's environment (D-102 §4): only the binary runs the dashboard.
- Nit: engines the runner builds through `r.Engine` are not closed when `Run` returns; their `git cat-file` ends on its 2 s idle timer, as it did in the binary.
- Nit: in-process `run` and `dashboard` register a SIGINT/SIGTERM handler for the test process while they run (D-102 §5), so no in-process test runs them.
- Nit: `Run` takes `stdin` and gives no command it today: nothing read the process's stdin before either.
- Nit: the regression test for a removed working directory passes on macOS before the fix too (its `getcwd` still answers); it fails before the fix on Linux.
