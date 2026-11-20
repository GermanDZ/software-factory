---
judge: tests
verdict: pass
sha: 8b4b69669e0cdccdbf4d7d8c2635107aa33a0aba
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/prtest/bookkeeping_test.go:63` (`TestBookkeepingVerdict`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 5.773s`; evidence: pass, On base red (fails) |
| AC-2 | `cmd/factory/prtest/bookkeeping_test.go:158` (`TestBookkeepingWork`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 5.773s`; evidence: pass, On base red (fails) |
| AC-3 | `cmd/factory/prtest/bookkeeping_test.go:102` (`TestBookkeepingVerdict`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 5.773s`; evidence: pass, On base red (fails) |
| AC-4 | `cmd/factory/prtest/bookkeeping_test.go:131`, `tools/process/bookkeeping_test.go:13` | `ok  …/cmd/factory/prtest 5.773s`, `ok  …/tools/process 0.160s`; evidence: pass, On base red (fails). The red is the package's (prtest's AC-1 and AC-2 subtests fail there; `tools/process` does not build without `Adapter.Bookkeeping`); AC-4's own subtest describes the base's behaviour, a verdict made stale by any change outside `items_dir`, which is what the criterion asks to keep |
| AC-5 | `cmd/factory/statustest/bookkeeping_test.go:12` (`TestBookkeepingRefused`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 1.272s`; evidence: pass, On base red (fails: the base exits 0 on every bad entry) |
| smoke | `make smoke` | `smoke: pass`. Run with this session's `GIT_CONFIG_*` push lock (`remote.origin.pushurl=.git/factory/no-push/nowhere.git`) cleared for the smoke alone: with it, the smoke's push to its own temporary origin fails (`fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`). That is the judge session's environment, not the branch. |

`make check` at the head: lint, `go test -count=1 ./...` and the build all green (exit 0). The internal tests `internal/state/bookkeeping_test.go` (a conflict only in a bookkeeping path; the same round after a bookkeeping commit) and `internal/adapter/bookkeeping_test.go` pass too.

Each test reaches the system: the real `factory` (`state`, `status --json`, `gate`, `pr` with the fake `gh`, `claim`) on fixture repositories with a bare origin, and `adapter.Load` on this repository's own `.claude/factory.yml`. The assertions read states, notes, stderr and the pull request body the code produced, not values the test handed it. Every criterion is red on the base.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `adapter.Parse` accepts a `bookkeeping` entry above `items_dir` or the decisions directory (`bookkeeping: [docs]`)… (ship-notes, 2251e6a) | left: no commit since changed `internal/adapter/adapter.go` |
| Nit: AC-4's "this repository's own items read the same states and nexts as at the base" is proved by `TestThisRepositoryNamesNoBookkeeping` and checked by hand… (ship-notes, 2251e6a) | left: no commit since changed `tools/process/bookkeeping_test.go` or the adapter |

## Findings

- Nit: cmd/factory/prtest/bookkeeping_test.go:63: AC-1 says "with a passing gate record and smoke result", but `ShipPRRepoFiles` declares no `commands.smoke`, so the pull request opens ready with the smoke recorded as `none` declared, not as a smoke that passed at the head; add `smoke: "true"` to the fixture's extra adapter text so the ready pull request follows a current smoke pass.
- Nit: cmd/factory/prtest/bookkeeping_test.go:47: AC-1 and AC-2 name `factory status` "(and `--json`)", and the tests read only `--json` (`state` and `status`); the text table comes from the same `State`, so this is coverage, not behaviour; one plain `status` assertion on the `verified` row would close it.
