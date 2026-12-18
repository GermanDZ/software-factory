---
judge: tests
verdict: pass
sha: c7f09047d37afd4efbf759fbf73352c256d60efe
step_hash: 444dd2d30724
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/replay/acceptance_test.go:873` (`TestAcceptanceT128Run`) | `ok  	github.com/GermanDZ/software-factory/tools/replay	59.873s`; evidence: pass, On base red (does not build) |
| AC-2 | `tools/replay/acceptance_test.go:1036` (`TestAcceptanceT128Prepare`) | same run: ok; evidence: pass, On base red (does not build) |
| AC-3 | `tools/replay/acceptance_test.go:1148` (`TestAcceptanceT128HeldOut`) | same run: ok; evidence: pass, On base red (does not build) |
| AC-4 | `tools/replay/acceptance_test.go:1235` (`TestAcceptanceT128Arms`) | same run: ok; evidence: pass, On base red (does not build) |
| pins | `tools/process/replaycases_test.go` (`TestReplayCasesPinned`, `TestBenchmarksAreWellFormed`) | `ok  	github.com/GermanDZ/software-factory/tools/process	19.856s` |
| smoke | `make smoke` | `smoke: pass` (exit 0); no `gate.md` at the head, so no `## Smoke` section to read |
| mutants | not shown | `factory evidence T-128` with the adapter's `mutants:` line did not finish within 590 s and was stopped; evidence was run again with an adapter copy lacking that line (process substitution, no file written), so the Mutants column was not read |

On base reads `does not build` for all four: `score_test.go` imports `tools/replay/replaycase`, absent on the base. Reading the acceptance tests, committed before the build (7ac1c55), each would also fail by its assertions there: every one takes the tool's line from `make -s -n bench B=replay …` (`accToolLine`), and the base Makefile has no `./tools/replay` line, so AC-1 and AC-4 fail their `line == ""` checks and AC-2 and AC-3 have no tool to run. Each test reaches the system from outside: the real Makefile, the built `./tools/replay` and `./cmd/factory`, a fixture source repository made with git, a fake `claude` and a failing fake `gh` on `PATH`, and it reads the written `report.json`, the printed table and the git objects in the made `origin.git` and clone. The assertions compare against values the code produces (states, own and bug counts, failing tests with kind and cause, blobs and commits absent from the case repositories, `--model sonnet` and the text overlay marker appearing only in the arm's sessions). They are not echoes of fixture values.

## Checks changed

| Path | Decision | Judged |
|------|----------|--------|
| `Makefile` (+13 −1) | D-223 §6, §7 names it | Adds the `B=replay` branch and the `ARM=` refusal (exit 2 with the usage line). It weakens no other check, and the shareshed path is unchanged |
| `tools/process/benchmarks_test.go` (+7 −2) | D-223 §7 names it | Skips a directory holding `cases.yml`, and the skip is covered by the unit fixture (`replayish/cases.yml`, still three problems). The replay directory is checked instead by `TestReplayCasesPinned` |
| `tools/process/replaycases_test.go` (+65) | D-223 §7 names it | A new check that holds the pins to the history. It adds checking and removes none |

## Review rules

| Rule | Finding |
|------|---------|
| Decision log appended, not edited | D-223 is a new file; the only later edit is the owner judge's status line (c7f0904) |
| Docs the change affects | Updated: `CLAUDE.md`, the development and physical views, scenario T-128, `benchmarks/README.md` (rule and replay section with reference counts), `docs/gotchas.md` |
| Item status | `in-progress`, which claims nothing beyond the tests |
| Plan rubric | Every AC-n is in a stage (AC-2 and AC-3 in stage 1, AC-1 and AC-4 in stage 2). Facts cite file:line, and the owner questions are none |

## Earlier findings

No earlier tests verdict on this branch. The lines are the build's own `## Not checked` in `ship-notes.md` (dd7796d). No commit since changed the files they name: c7f0904 touches only `docs/decisions/D-223.md` and its judgment.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: output directory made before arms and pins are checked, leaving an empty `O` after a refusal (dd7796d) | left |
| Nit: T-076's bugs are BUG-036 and BUG-046 by the line rule, not the plan's none (dd7796d) | left |
| Nit: BUG-034's three tests and BUG-036's read `build` on every result, the merge included (dd7796d) | left |
| Nit: the line rule does not follow a file renamed after the merge (dd7796d) | left |
| Not run: a real replay with real sessions, the owner's (dd7796d) | left |

## Findings

- Nit: tools/replay/score.go:197: a held-out test that `go test -json` reports `skip` is counted failing with cause `fail`, though it did not fail. Either give `skip` its own cause or say in D-223 §4's wording that a skip counts as a fail.
