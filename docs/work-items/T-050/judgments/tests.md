---
judge: tests
verdict: pass
sha: 9e32666c945311915016d8d7a9d152f62ec67003
step_hash: 3a0a46bb10a8
release: v0.1.1-0.20261121080111-59480fa4d646
model: opus
effort: medium
---

## Criteria

I ran `factory evidence T-050` at 9e32666. Every criterion passes on the branch and is red on the base (59480fa). AC-2 to AC-5 read `fails` there. AC-1 and AC-6 read `does not build`.

- AC-1: on the base an observed `fail` has no observe path, so it reads `refuted` and the assertion would fail anyway.
- AC-6: this criterion describes what the base already does, since with no `observe:` items route as today. Its test cannot build on the base only because other tests in the same package use `ObservedCoversHead` and `SpecCurrent`.

The only commit since round 1 outside `docs/work-items` is 9e32666. It adds a commented line to the inception step, its skill and the kaze example, and adds the variable clean-up to `tools/smoke/smoke.sh`. It touches none of the criteria's code or tests.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/observe_test.go:20`, `:51` (`TestObservedTestsJudge`) | `ok  github.com/GermanDZ/software-factory/internal/state 71.018s` |
| AC-2 | `internal/state/observe_test.go:84`, `:112`; `internal/brief/observe_test.go:28` | `ok  .../internal/state 71.018s`; `ok  .../internal/brief 8.231s` |
| AC-3 | `cmd/factory/prtest/observe_test.go:27`, `:92`; `internal/brief/observe_test.go:66`; `internal/state/observe_test.go:156` | `ok  .../cmd/factory/prtest 77.904s`; `ok  .../internal/brief 8.231s` |
| AC-4 | `cmd/factory/mergetest/observed_test.go:58`, `:109`, `:139` (`TestOutcomesObserved`, the binary's `log --outcomes` and `--json`) | `ok  .../cmd/factory/mergetest 73.105s` |
| AC-5 | `cmd/factory/statustest/observe_test.go:12` (`TestObserveRefused`); `internal/adapter/adapter_test.go:209` | `ok  .../cmd/factory/statustest 72.254s`; `ok  .../internal/adapter 0.221s` |
| AC-6 | `internal/state/observe_test.go:127` (`TestNoObserveUnchanged`) | `ok  .../internal/state 71.018s` |
| smoke | `make smoke` | `smoke: pass`, exit 0. This session ran it with the runner's push lock in place, and the smoke now passes there without clearing anything by hand. |

I also ran `go test -count=1` over `./internal/tools ./internal/outcome ./steps ./tools/process`, and all are `ok`. `./steps` passing means the inception skill matches its step.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: steps/inception.md:72 and examples/kaze.factory.yml:16: `observe` has no commented line in the inception template or the kaze example (R-5) (13479db) | fixed in 9e32666: `steps/inception.md:73`, `skills/sf-inception/SKILL.md` and `examples/kaze.factory.yml:17` carry the line |
| Pre-existing: tools/smoke/smoke.sh:17: the smoke does not clear `GIT_CONFIG_COUNT`/`KEY_n`/`VALUE_n`/`GIT_CONFIG_PARAMETERS`, so the runner's push lock reaches its clone (13479db) | fixed in 9e32666: `tools/smoke/smoke.sh:18-26` unsets them, and `make smoke` passes in this session |
| Nit: `internal/outcome/observed.go`: `ObservedRows` reads `items_dir` and `bookkeeping` from today's adapter (fddaf70) | left |
| Nit: AC-3's brief half is tested on a `verified` item with `--step build`, not on a `commented` item (fddaf70) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are unchanged; nothing in them changed since round 1 |
| R-2 | held: `steps/inception.md` and `skills/sf-inception/SKILL.md` changed together, and `go test ./steps` passes |
| R-3 | held: the new tests are in `statustest`, `prtest` and `mergetest`, with prefixed helpers, and each calls `t.Parallel()` first |
| R-4 | held: the changed non-test files under `cli`, `runner` and `tools` have no `os.Stdout`, `os.Getenv` or bare `exec.Command("gh", …)` |
| R-5 | held: the logical view's adapter table has the `observe` row; `examples/kaze.factory.yml:17`, `examples/studiolo.factory.yml:26` and `steps/inception.md:73` have the commented line; the default is nil, which means every judge is enforced |
| R-7 | held: no new part; `earlier` reads git as before, and with `observe:` absent the brief is the same bytes |

The decision log is appended to (D-126 and its owner verdict are new files). The item's `status` reads `in-progress`.

## Findings

- no findings
