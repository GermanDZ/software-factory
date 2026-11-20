---
judge: tests
verdict: fail
sha: 14827e7ac3197f13b5c393fc8f76f52e347deed5
step_hash: c2caaee33505
release: v0.1.1-0.20261120184913-bbde514cfe71
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/verify_test.go:49` (`TestVerifyBriefs` "T-048 AC-1: …"); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 30.315s` |
| AC-2 | `cmd/factory/statustest/verify_test.go:70` ("T-048 AC-2: …"); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 30.315s` |
| AC-3 | `cmd/factory/prtest/verify_test.go:15` (`TestPRVerify` "T-048 AC-3: …", five cases: pass, fail, no result line, not run, none declared, with the fake `gh`'s `--draft` and the body's section order); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 32.414s` |
| AC-4 | `cmd/factory/statustest/verify_test.go:90` ("T-048 AC-4: …"; the branch adds a `SKILL.md` the base lacks, so the base read is shown); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 30.315s` |
| AC-5 | `cmd/factory/statustest/verify_test.go:108` ("T-048 AC-5: …"); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 30.315s` |
| smoke | `make smoke` | `smoke: pass` (exit 0). In this session the first run failed with `fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`: the session's environment sets `remote.origin.pushurl` for every git through `GIT_CONFIG_COUNT`, and that reaches the smoke's temporary repositories. Run again with those variables cleared, it passes; the branch does not touch `tools/smoke` or the Makefile. |

AC-5 describes behaviour the base already has: with no `verify:`, the briefs are what the base prints. Its test is red on base only because it also asks a declaring adapter to add verify text. As a direct check, a binary built at `origin/main` and `bin/factory` at the head printed `factory brief T-048 --step build` and `--step judge-tests` on this repository (no `verify:`) byte-equal on stdout and stderr, except `step_hash` for judge-tests. That line follows from the step file's own change (T-039).

`internal/adapter/verify_test.go` `TestVerify`, `internal/brief`, `internal/tools` and `steps` (skills in sync): `ok`.

| Rule | Holds |
|------|-------|
| R-2 | held: both skills regenerated (`go test ./steps` ok), `{{.Verify}}` is on `steps.Ctx` and `SkillCtx`, judgment lists unchanged |
| R-3 | held: `statustest/verify_test.go` and `prtest/verify_test.go` sit in their groups' packages, helpers `verify*`, `t.Parallel()` first |
| R-4 | held: `cli.go` prints on `p.stderr`; `pr.go` reads through `env.Engine` |
| R-5 | does not hold: `steps/inception.md` has no commented `verify:` line beside its `review:` and `checks:` lines (finding below) |
| R-6 | held: the judge's verify result is asked for as a Criteria table row, not as bullets |
| R-7 | held: `verify` adds no part of its own. It is guarded by `wants(st, "verify")` and reads `SKILL.md` at the base through `e.Show`. With it unset, the brief is unchanged (checked against the base's binary above) |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked, Pre-existing: `internal/runner/runner.go:289` drops `Brief.Notes` (9a4b313) | left: no commit since changes `internal/runner` |
| Not checked, Nit: `factory brief --json`'s `notes` carry their source label (9a4b313) | left: recorded in D-123 §3 |
| Not checked, Nit: `factory pr` reads only a bare `result: pass`/`result: fail` first line (9a4b313) | left: no code commit since 9a4b313 |

## Findings

- Important: steps/judge-tests.md: the branch changes a path the adapter's `checks:` names (+13 −2), and no decision on the branch names it: D-123 describes the judge's verify paragraph but never says `steps/judge-tests.md`, so `factory pr`'s Checks changed section will read `no decision` (D-117's Consequences: "a branch that changes a listed path needs a decision that names it"; D-118 §8 names its paths for this reason); D-123 is accepted and cannot be edited, so add a short proposed decision that names `steps/judge-tests.md` and gives the reason (a paragraph shown only when the base holds a verify skill, which adds a check and weakens none).
- Important: steps/inception.md:74: review rule R-5 does not hold: the new adapter field `verify` has its logical-view row and a commented line in `examples/studiolo.factory.yml`, but no commented line in the inception step's adapter template, where `review:` and `checks:` have theirs, so a repository started by inception never learns of the field; add `# verify: .claude/skills/verify   # …` after line 74, then `go test ./steps -update`.
- Nit: cmd/factory/statustest/verify_test.go:108: AC-5's test compares the no-`verify:` brief with the declaring and the missing ones, never with the base's bytes or with `Render` at `Verify: ""` as the plan's stage 1 said. A whitespace change the template made in every case would pass; the base's binary shows no such change today.
