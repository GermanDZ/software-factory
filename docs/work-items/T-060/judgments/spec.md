---
judge: spec
verdict: fail
sha: daff4b8c982ac5135aa60c1ce1462545cfb14b78
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-3 against Notes; `newPaced`'s `FACTORY_*` |
| 5 within the vision | yes | |

## Findings

- 4 no open call, AC-3 and Notes: the first Note lets the adopt tests stay serial when they change `PATH` for a binary the runner starts (the fake `gh`, `adopt.go:154`; `adopt_test.go:64` and `:264`), but AC-3 fails whenever any `internal/runner` test sets `PATH` "to reach a fake", so a plan that keeps them serial cannot pass AC-3; decide it in the item: either AC-3 exempts `PATH` set for a fake `gh` (naming `adoptRepo` and the `T-036 AC-5` gh subtest), or the Note is dropped and AC-2's field (or a second one for `gh`) must carry the fake `gh` too.
- 4 no open call, Scope and AC-3: `newPaced` (`pace_test.go:55`) and `usageFile` (`pace_test.go:306`) and the `FACTORY_BLOCK_USD` subtest (`:371`) set `FACTORY_USAGE_COMMAND`, `FACTORY_BLOCK_USD` and `FACTORY_WEEKLY_USD`, which the runner itself reads with `os.Getenv` (`pace.go:168-174`), not the fake; changing that is out of scope ("any change to what the engine does"), so the pace tests stay serial, yet Scope lists `newPaced` among the helpers whose tests go parallel; add to "Not part of this item" that the `FACTORY_*` `t.Setenv` calls in `internal/runner`'s pace tests stay and those tests stay serial, and drop `newPaced` from the parallel list or say only its `FAKE_*` settings move.
- 1 testable from outside, AC-3: "a top-level test that does not change process-wide state" has no definition a source check can apply (a test changes it through helpers such as `newPaced` or `usageFile`); define it in the criterion, e.g. "a top-level test whose body, or a package helper it calls, calls `t.Setenv`, `os.Setenv`, `os.Unsetenv` or `os.Chdir` for a variable other than the fake's settings", and say the check lists the tests it exempts.
- 1 testable from outside, AC-3: the list of fake settings omits `ARGV` (`mergeself_test.go:29`) and `Q` (`mergeself_test.go:153`), which only the fake claude reads, so AC-3 passes with them still set by `t.Setenv` and those tests serial; add them, or word it "any variable only a fake reads (`FAKE_*`, `FAIL_*`, `ADOPT_*`, `ARGV`, `Q`, or `PATH` to reach a fake claude)".
- 1 testable from outside, AC-1: the fixtures set no commit dates, so two tests that each rebuild the base within the same second also get first commits with the same sha, and the criterion passes without the base being built once; state it as "two tests whose fixture calls are at least one second apart get origins whose first commit has the same sha", and say whether it holds for each of `cmd/factory`'s two fixtures (`clone`, `main_test.go:42`, and `newRepo`, `new_test.go:21`) or for one.
