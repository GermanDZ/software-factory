---
judge: tests
verdict: pass
sha: 4e8abdf311d1f40492107209fab4a8a7eb470748
step_hash: bcf6f8f2e3e5
release: v0.1.1-0.20261120153134-278a5fbe7787
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergetest/checks_test.go:36` (`TestChecksEvidence`, "T-044 AC-1: …"); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/mergetest 43.449s` |
| AC-2 | `cmd/factory/prtest/checks_test.go:65` (`TestChecksPR`, "T-044 AC-2: …"); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 44.764s` |
| AC-3 | `cmd/factory/prtest/checks_test.go:127` (`TestChecksJudgeBrief`, "T-044 AC-3: …"); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 44.764s` |
| AC-4 | `cmd/factory/prtest/checks_test.go:153` (`TestChecksNone`), `tools/process/checks_test.go:15` (`TestThisRepositoryNamesItsChecks`); On base red (fails) for the pair | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 44.764s`; `ok  github.com/GermanDZ/software-factory/tools/process 51.517s` |
| AC-5 | `cmd/factory/statustest/checks_test.go:12` (`TestChecksRefused`, "T-044 AC-5: …"); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 42.314s` |
| smoke | `make smoke` | In this session: exit 2. The runner's push block (`GIT_CONFIG_COUNT` setting `remote.origin.pushurl`) reaches `tools/smoke/smoke.sh`'s fixture clone, so its push fails with `'.git/factory/no-push/nowhere.git' does not appear to be a git repository`. With those five variables unset: `smoke: pass`, exit 0. The branch does not change `smoke.sh`. |

How each criterion was tried:

AC-1: the test runs `factory evidence T-1` in-process on a real clone whose base adapter names `checks: [Makefile, tools/process/]`. It checks the section and its `+2 −1` line after the table, which the code computes from `git diff --numstat` and the test does not supply. It checks the exit code with a passing row and with a failing row, compares each with a `--config` run without `checks:`, and checks that a branch changing only `notes.txt` prints no section. Deleting `printChecks` or `checksSection` would make it fail.

AC-2: the test runs `factory pr` against the fake `gh` and reads the body it was handed. It checks that Decisions, Checks changed and Evidence come in that order, that the `Makefile` line reads `no decision` and the `tools/process/conformance_test.go` line reads `D-9`. D-9 is added on the branch and names that path. It also checks that the section appears once, that a second run gives the same bytes, and that the draft flag is the same without `checks:`.

AC-3: the test reads the real brief's `--json`. It checks that the brief has exactly one heading, that both paths are listed under it, that the rule sentence is in `## The step`, and that `checks` is one of the parts.

AC-4: the first half describes what the base already does ("print what they print at the base"). The test compares a run with no `checks:` against one whose `checks:` names nothing changed, for evidence, pr and the brief, and finds no section, no rule and no part. `steps/checks_test.go` shows that the step's block adds nothing when it is off. On base the cmd half would pass, which is what this half claims. The second half (`tools/process`) does not build on base, so it fails there. It reads this repository's `.claude/factory.yml` and checks that each entry matches tracked files.

AC-5: refused through `--config` and through the base's own adapter with no `--config`, with stderr naming `checks entry "<e>"` and the rule. Good entries, a glob among them, are accepted.

The changed checks: with `--config .claude/factory.yml`, this branch changes `.claude/factory.yml`, `steps/judge-tests.md` and `tools/process/checks_test.go`. D-117 is added on this branch, and its §7 and Consequences name all three paths. The judge step's change adds a rule and removes none. The test file is new. So the checks change is explained.

The diff: D-117 and its owner verdict are added, and no decision is edited. The logical and development views, gotchas, landscape, `examples/studiolo.factory.yml`, the inception step and the regenerated skills are updated in the commits that change the code, and `go test ./steps` (skills in sync) passes. The item still reads `status: in-progress`.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: the brief's and `pr`'s branch for a diff git cannot make has no test (7b213d2) | left: no commit since 7b213d2 changes `internal/brief/brief.go` or `internal/tools/checks.go` |
| Nit: AC-4's "what they print at the base" is proved against the same binary with a `checks:` naming no changed path, plus `steps/checks_test.go` (7b213d2) | left: no commit since 7b213d2 changes `steps/checks_test.go` or `cmd/factory/prtest/checks_test.go` |

## Findings

- Pre-existing: tools/smoke/smoke.sh: inside a runner session, `make smoke` fails at its fixture's push because the runner's `GIT_CONFIG_COUNT`/`GIT_CONFIG_KEY_0=remote.origin.pushurl` push block (T-041) reaches the smoke's own clones; the base has the same behaviour. Smallest fix: smoke.sh unsets `GIT_CONFIG_COUNT` and the `GIT_CONFIG_KEY_n`/`GIT_CONFIG_VALUE_n` variables (or appends `testgit`-style isolation) for the fixture repositories it makes.
