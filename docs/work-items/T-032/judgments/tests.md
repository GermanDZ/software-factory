---
judge: tests
verdict: pass
sha: a523779cbad1c6fe4720b092e578bb03cfcc878a
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/pace_test.go:101`, `:119`, `:135`, `:148`, `:159` (`TestFactoryRunPacesToTheBudgets`, five `T-032 AC-1` subtests: the hour, the day, room for the step's median, no budget, `--budget`) | `--- PASS: TestFactoryRunPacesToTheBudgets (3.66s)`; `ok github.com/GermanDZ/software-factory/internal/runner`. On base: red (does not build); the windows are new, so each assertion (a sleep until the aged-out entry's time + 1h or + 24h before any session) would fail on base, where `Run` never waits |
| AC-2 | `internal/runner/pace_test.go:180`, `:181`, `:216`, `:237` (`TestFactoryRunWaitsOnA429`: `resets 6:40pm`, `resets 8am`, the doubling back-off, 403 and 401) | `--- PASS: TestFactoryRunWaitsOnA429 (3.82s)`. On base: red (does not build); base stops on a 429 (D-049 §3), so the wait and the re-run would fail. The 401/403 half is base behaviour ("as today"), kept by `BUG-012 AC-4` now on a 403 |
| AC-3 | `internal/runner/pace_test.go:276` (`TestFactoryRunPacesToTheAccountsUsage`, eight subtests: block over, week over with a gap block, both under read before each session, env overrides, no limit no command, missing / unparsable / no-blocks noted once) | `--- PASS: TestFactoryRunPacesToTheAccountsUsage (5.40s)`. On base: red (does not build); base has no usage read |
| AC-4 | `cmd/factory/estimate_test.go:56` (`TestStatusEstimates`, built binary, fixture run log; medians by hand, refusal left out, retry summed, all-kinds fallback named, due dates ordered and bound by the hourly budget, `COST`/`DUE` columns) | `--- PASS: TestStatusEstimates (1.26s)`. On base: red (fails): no `estimate` and the old header |
| AC-5 | `cmd/factory/pace_test.go:51`, `:124` (real binary: SIGINT during a wait, no session, no commit or push, last line `interrupted: true`; `factory log`'s `waited` line apart from row seconds); `internal/runner/pace_test.go:371`, `:400` | `--- PASS: TestARunThatWaits (0.29s)`, `--- PASS: TestEveryWaitIsARunLogLine (0.87s)`. On base: red (fails): `did not wait on the hourly budget`, no `waited` line |
| smoke | `make smoke` | `smoke: pass` |

Whole packages: `ok github.com/GermanDZ/software-factory/internal/runner 70.702s`, `ok github.com/GermanDZ/software-factory/cmd/factory 206.205s`, `ok .../tools/process`, `ok .../internal/adapter`, `ok .../steps`.

Checked beside the criteria: D-049 is not edited; its 429 case is superseded by the new proposed D-056, and D-057 to D-062 are new files. The item's criteria were changed by `docs(T-032): criteria revised` (60b065f) before the spec judge's pass, not during the build. The process and logical views, scenario 11, the new scenario `T-032.md`, gotchas, design.md and vision.md:42 (narrowed as the questions judge answered) follow the change; `status: in-progress` claims no more than the tests show. `ship-notes.md` says what was not checked (the real `ccusage` output, `wallSleep` across a machine's sleep), none of which a criterion requires.

## Findings

- no findings
