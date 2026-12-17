---
judge: tests
verdict: pass
sha: 44cbfabac987817896990e57b39199f0888ced23
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

`bin/factory evidence T-120` at 44cbfab (57 s): every row `pass` on the head, every row red on the base (merge base f2795ad), exit 0. It prints no `Mutants` column, as the ship notes say: the engine reads `.claude/factory.yml` from `origin/main`, which has no `commands.mutants` yet. That is AC-1's behaviour on this repository, not a failure of AC-5, whose test runs a fixture with this repository's lines.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergetest/mutants_test.go:53` (`TestMutants/T-120 AC-1: …`) | `--- PASS` (1.06s); `ok cmd/factory/mergetest 25.089s`. On base `red (fails)`: the package's other T-120 tests fail there. AC-1 describes what the base already did (the four-column table), and the test checks that it still does: header byte-for-byte and no `Mutants` or `mutant` in the output. |
| AC-2 | `cmd/factory/mergetest/mutants_test.go:90` | `--- PASS` (1.46s). Real binary on a fixture repository. It asserts the five-column header, the rows `3/3`, `0/3` and `none`, and the explanatory paragraph. The command's log shows `{base}` was the merge base's sha and `{max}` was 10. On base `red (fails)`. |
| AC-3 | `cmd/factory/mergetest/mutants_test.go:109` | `--- PASS` (1.43s). `0/3` comes from a test that asserts nothing (`exit 0`) and `3/3` from one that fails on any change to `feature`. Both counts come from running the tests against each patch, not from fixture values. On base `red (fails)`. |
| AC-4 | `cmd/factory/mergetest/mutants_test.go:117`, `internal/adapter/adapter_test.go:263` | `--- PASS` (2.11s); `ok internal/adapter 0.012s`. `mutants_max: 3` over five patches tries 3, and the command got `{max}` 3. The patch that removes `helper.sh` reads `2/2`, so a mutant that does not build is not counted. With no `test_build` the cell is `not run (no commands.test_build)`. On the adapter side, unset gives 10, and 0 and -1 are refused by name. On base: mergetest `red (fails)`, adapter `red (does not build)` (`MutantsLimit` is missing there, so the assertion is a new method's). |
| AC-5 | `tools/mutants/evidence_test.go:22` | `--- PASS` (2.78s); `ok tools/mutants 2.795s`. It reads this repository's `.claude/factory.yml` and requires `commands.mutants`. It builds the real binary and runs `evidence` on a fixture Go module, using the adapter's own `test`, `test_build` and `mutants` lines and a copy of `tools/mutants/main.go`. It requires a cell `k/n` with n ≥ 1 and k ≥ 1 (`Less(2, 2)` kills `<=`). On base `red (does not build)`: `tools/mutants` is absent there, and the base adapter has no `commands.mutants`, so the first assertion would fail too. |
| AC-6 | `cmd/factory/mergetest/mutants_test.go:207` (`TestMutantsBrief`) | `--- PASS` (1.61s). It runs the real binary's `brief T-1 --step judge-tests`. With the command set, the brief holds `` `Mutants` column `` and the command's line. Without it, the brief holds neither. On base `red (fails)`. D-215 (accepted by the owner judge) takes "carries the column" to mean the step names and explains the column, since a brief runs no test. |
| smoke | `make smoke` | `smoke: pass` |

`go test -count=1 ./steps ./tools/process`: both `ok` (skills in sync, the views name the code).

## Earlier findings

No earlier tests verdict is on this branch. The lines are from the ship notes' `## Not checked`. Each was written in a68e8361 or 03a59cec, and no commit outside `docs/work-items` has come since 03a59cec.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: a command-test criterion counts a mutant that breaks `bin/factory`'s build as killed (`test_build` compiles the test package, not the binary) (a68e836) | left |
| Nit: `tools/mutants` mutates lines no test covers, and those mutants survive (D-214 §4) (a68e836) | left |
| Important (code review): a mutant that loops forever stalls `evidence` and `pr`, since no deadline applies, as for the head and On base runs (03a59ce) | left |
| Important (code review): on this repository a mutant that only trips `go vet` reads killed (`test_build` passes `-vet=off`) (03a59ce) | left |
| Nit (code review): a killed `factory evidence` leaves a `factory-mutant-*` worktree registered until `git worktree prune` (03a59ce) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/judge-tests.md` and `steps/inception.md` changed, the skills were regenerated (`go test ./steps` ok), `{{.Mutants}}` is a new `steps.Ctx` field, and the judgment list is unchanged |
| R-3 | partly: `mutants_test.go` is in `mergetest` beside `evidence_test.go`, and every test calls `t.Parallel()` first. But the helpers `featureTo` and `deleteHelper` carry no `mutants` prefix (Nit below) |
| R-4 | held: `internal/tools/mutants.go` prints on `env.Stderr`, runs `/bin/sh` with the locked env it was given, and runs git through `git()`; there is no `os.Stdout`, `os.Getenv` or bare `gh` |
| R-5 | held: `mutants_max` has a row in the logical view, a commented line in `examples/*.yml` and `steps/inception.md`, a default of 10 through `MutantsLimit()`, and values below 1 are refused by name |
| R-6 | held: the new paragraph in `steps/judge-tests.md` asks for no bullets |
| R-7 | held: `brief.go` sets a `Ctx` flag only, with no new part |

Checks changed: `.claude/factory.yml` is named by D-214 §5 (and D-213), and `steps/judge-tests.md` by D-215 §1. Both are explained, and their reasons hold. The column is a report and routes nothing (D-001). The decisions are added on the branch, judged by the owner judge, and not edited after acceptance. The development view, the logical view, gotchas and scenario T-120 are updated.

## Findings

- Nit: cmd/factory/mergetest/mutants_test.go:26: the helpers `featureTo` and `deleteHelper` do not carry the file's `mutants` prefix (R-3), so a parallel branch adding a same-named helper to `mergetest` would not compile; rename them `mutantsFeatureTo` and `mutantsDeleteHelper`.
