# T-061 ship notes

## Summary

Ship round: the tests judge passed 488c132 with no findings; the branch has no commits outside `docs/work-items` since that verdict, so `/code-review` and the acceptance reviewer did not run. The gate passed at the merged head (`make check`, smoke pass). Test plan: `factory gate T-061`, `factory evidence T-061`. Gotcha: AC-5 is timed on the owner's machine; see Not checked.

## Timings on the builder's machine (2026-11-19, `go test -count=1 -json ./...`, warm cache)

| | origin/main (`1ccb753`) | the branch |
|---|---|---|
| whole suite, wall | 233s | 189s |
| whole suite, CPU (user + sys) | 925s | 989s |
| longest package | `cmd/factory` 230s | `cmd/factory/gatetest` 145s |
| `cmd/factory` packages | one, 230s (175s run alone) | seven: `gatetest` 145s, `claimtest` 135s, `mergetest` 133s, `prtest` 122s, `sessiontest` 121s, `statustest` 58s, `cmd/factory` 47s; `./cmd/factory/...` alone 97s |
| `--- PASS` events under `cmd/factory` | 328 | 333 (`TestPR` split into six top-level tests) |

This machine was slower than the owner's that day (2m21s for `make test` after T-060). With no one package holding it, the run is now bound by CPU: about 990s of CPU on 8 cores, mostly `git` and the binary as child processes (`sys` 559s). Splitting packages further cannot take it under 60s; fewer processes per test would.

## Not checked

- Important: AC-5 (`make test` under 60s, no `cmd/factory` package over 60s) is open and, judging from the numbers above, likely fails. Every `cmd/factory` package but `statustest` and `cmd/factory` took 120–145s here, because the whole suite saturates the CPU once no package holds it. A person tries it on the owner's machine. Getting under 60s needs less work per test (fewer `git` and binary processes), which is outside this item's scope.
- Nit: AC-1's test runs each package alone with `-run '^$'`, which builds it and runs its `TestMain`, not its tests. `go test ./...` runs each package's tests in a process of its own, which is running it alone, so running them a second time inside `make test` would double their cost for no new fact.
- Nit: AC-2's `--- PASS` count is measured above, not by a test: counting it in a test means running the suite inside the suite. The test checks every literal `t.Run` name instead, keyed by package.
- Nit: the done-commit branch of AC-2 and AC-3 (read T-061's done commit once it is done) has no test of its own; it is the same pattern as T-060's `TestNoTestIsLost`.
- Nit: `plugBuild` still runs `go build` for each caller (about ten tests), as it did before the split.
