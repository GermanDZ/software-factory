---
judge: tests
verdict: pass
sha: 1a4eec3155191d38302c6b1335fb62d6a2cb8173
step_hash: 444dd2d30724
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/churn_acceptance_test.go:78` (`TestAcceptanceT143Churn`) | `ok github.com/GermanDZ/software-factory/tools/process 0.494s`; On base red (does not build; the base has no `test-churn` target, so `makeDryEnv` would fail the assertion too); Mutants 4/9. It reads the real Makefile with `make -s -n` (at the defaults and under `TEST_P`/`TEST_PARALLEL` overrides), builds the real `tools/churn`, finds its bound by bisection, checks the per-package lines, the total, and a non-zero exit naming total and bound one file above it, and that the bound is a tenth of a dated baseline or a figure a decision naming T-143 records: here 173000, D-236 (accepted by the owner judge), with the 255783 baseline and its date in `tools/churn/main.go`. The counter itself is covered by `internal/testgit`'s `TestChurn` (child run with and without `FACTORY_TEST_CHURN`), `ok ... internal/testgit 0.399s`. |
| AC-2 | `internal/gitfixture/source_acceptance_test.go:314` (`TestAcceptanceT143Source`) | `ok github.com/GermanDZ/software-factory/internal/gitfixture 0.541s`; On base red (does not build, because the package's other branch tests call `Shared`; the scan would still fail on base, which has the factorytest `git init`s the item names and no `--template=`); Mutants 2/9 (the mutated lines are the counter and the fixture, which a source scan does not exercise). It parses the real module and plants offenders and non-offenders in a temp module so the scan is shown not to be blind. |
| AC-3 | `internal/gitfixture/shared_acceptance_test.go:207` (`TestAcceptanceT143Shared`) | `ok github.com/GermanDZ/software-factory/internal/gitfixture 0.541s`; On base red (does not build: no `Shared`); Mutants 2/9. A child `go test` with its own `TMPDIR` calls the real `Shared` twice: same path, one build, no new file under `TMPDIR`. It also calls `Built` twice and commits and pushes in the first: the second writer and the shared reader don't see that commit. |
| AC-4 | none, `[tried]` | waiting for a try; a wall-clock comparison on one machine is a person's try, so the mark holds |
| AC-5 | none, `[tried]` | waiting for a try; `fseventsd`'s CPU can only be watched by a person, so the mark holds |
| smoke | `make smoke` | `smoke: pass` |

Other runs: `go test -count=1 ./tools/churn ./internal/testgit ./internal/gitfixture` all ok; `go test ./tools/process -run 'TestOperatorConfigStaysOut|TestScenarios|TestTestGit|TestNoTrackedBackups|TestTestNames|TestArchitecture|TestDoneItems|TestWorkItems|TestDecisions|TestProcessDoc|TestTestPackages'` ok; `go test -count=1 ./cmd/factory/statustest` ok (20.6s); `make lint` exit 0. No `gate.md` at the head; the ship step runs the gate.

Checks changed: `Makefile` is named by D-237 (test-churn, not in check). `tools/process/churn_acceptance_test.go` is AC-1's own test. The edits to `bugbunny_test.go`, `nextid_test.go`, `scenarios_test.go`, `strayfiles_test.go` and `testgithostile_test.go` move their `git init`/`clone` onto `gitfixture.Init`/`Clone`, as D-239 requires of every `_test.go` file. `testgithostile_test.go` still commits under the hostile config alone, and `TestOperatorConfigStaysOut` passes. `testgit_test.go` also accepts `gitRun` calling `testgit.Env` as wiring. The decisions D-235 to D-239 are new files, none edited, and all are accepted. The development view and gotchas are updated, and `TestArchitecture` passes.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: the title's "a tenth" is not reached; bound 173000 per D-236 (02e21ac6) | left: no commit since changed `tools/churn`; AC-1 allows a higher figure a decision records, and D-236 is accepted |
| Not checked, Pre-existing: `internal/sandbox`'s `TestProfile` fails with `TMPDIR` outside `/private` (02e21ac6) | left |
| Not checked, Nit: only `cliRepo(t, nil)` read-only statustest tests share a repository (02e21ac6) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: no new test file under `cmd/factory`; the edited ones stay in their command group's package, the new helper `cliShared` carries `cli_test.go`'s prefix, and no `t.Parallel()` was removed |
| R-4 | held: the diff touches only test files under `internal/runner` and `internal/tools` and nothing under `cmd/factory/internal/cli`; no `os.Stdout`, `os.Getenv` or bare `exec.Command("gh", …)` added |
| R-7 | held: only `internal/brief`'s tests change, each `git init`/`clone` moved onto `gitfixture`; `brief.Build` and its parts are untouched |

## Findings

- no findings
