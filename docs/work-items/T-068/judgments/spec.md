---
judge: spec
verdict: pass
sha: b1b09e5f8e1d1d3cb77f17c9c4fcbcf499db471a
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 by tests; AC-4 [tried] |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | Scope, "Not part of this item" |
| 4 no open call | yes | Notes' four draft decisions |
| 5 within the vision | yes | |

The previous verdict's finding on AC-3 is answered: the second clause now covers only empty-file or `/dev/null` isolation copies and `GIT_CONFIG_NOSYSTEM`, and names `internal/gitfixture/gitfixture_test.go` (whose `:50` sets a hostile `GIT_CONFIG_GLOBAL` and no `GIT_CONFIG_NOSYSTEM`) and the `T-068 AC-2` test as exceptions, so it agrees with Scope's "Not part of this item".

Checked against the code: the six isolating places the Why names are the only `GIT_CONFIG_*` settings in the module's `.go` files (`factorytest/bin.go:36-37`, `dashboard_test.go:25-26`, `bench_test.go:33-34`, `gitfixture.go:135`, `gitcat_test.go:19`, `nextid_test.go:28`); `internal/state` and `internal/runner` set none; `TestFixturesCopyOneBase` exists in both and commits and pushes in a copy (`internal/state/fixture_test.go:44-45`), so AC-2's hostile config reaches it on the base. No `maintenance.auto` or `gc.auto` is set anywhere, as the item says. AC-4's `[tried]` mark holds: it times the whole `make test` on a stated machine, which no test inside that run can measure, and AC-1 reaches the no-maintenance outcome in miniature.

For the build (not a finding): AC-3's scan will also find `docs/work-items/T-063/bin`, whose `gotcha_test.go:90` runs git; Scope's "any other the AC-3 test finds" already covers it.
