---
judge: tests
verdict: pass
sha: a3d0f508319589ce549a023868236812704241bc
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207194354-85fbe4c7f511
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/cli_test.go:201` `TestNextDescribes` "T-103 AC-1: …" | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 9.679s`; evidence: pass, On base red (fails: `next stderr "", want "T-2  ready  sf-build  second\n"`) |
| AC-2 | `cmd/factory/statustest/cli_test.go:234` `TestNextDescribes` "T-103 AC-2: …" | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 9.679s`; evidence: pass, On base red (fails: `next stderr "", want "D-1  proposed  sf-judge-owner  Name the thing\n"`) |
| smoke | `make smoke` | `smoke: pass` (`factory next is T-1`: stdout stays the bare id) |

Both criteria fail on the base with a failed assertion, not a build error, and pass at the head. Each test runs `cli.Run` in-process on a real temp clone with a bare origin, and compares stderr with a literal that holds the fixture's title (`second`, `Name the thing`) next to the state and step the engine works out. The engine produces that state and step: they are not values the test passes in. AC-1 also checks the line's state and step against `factory status --all`'s row for T-2. It checks that `--json next` still prints the row through `cliOK`, which requires an empty stderr. AC-2's adapter adds `owner` to `judges` and sets `decisions:`, so `sf-judge-owner` comes from the owner judge's route. The `Parity`/in-process tests in all six command packages pass with `{"next"}` in their list. `ac3-next.golden` gains the stderr line, which is what the change is for. T-002 AC-2's test now reads stdout through `cliRun`, as D-184's Consequences says.

Docs: the usage line, `development-view.md` (the command table and the test table), `scenarios/1.md` (step 4 and the two new test lines), `gotchas.md` and the new D-184 (accepted by the owner judge, verdict at `docs/decisions/judgments/D-184.md`) are all updated. No decision was edited in place. `docs/landscape.md:107` names `factory next --json`, which this change does not touch. The item's `status: in-progress` claims no more than the tests show.

| Rule | Holds |
|------|-------|
| R-3 | held: `TestNextDescribes` is in `statustest`, calls `t.Parallel()` first and in each subtest, and adds no new helper |
| R-4 | held: the new print goes to `p.stderr`; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added |

## Findings

- no findings
