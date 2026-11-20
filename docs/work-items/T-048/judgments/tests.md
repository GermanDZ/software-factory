---
judge: tests
verdict: pass
sha: 0b6eea48ed31f24bdc1b788bcd0b55e2ca150914
step_hash: c2caaee33505
release: v0.1.1-0.20261120184913-bbde514cfe71
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/verify_test.go:49` (`TestVerifyBriefs/T-048 AC-1: …`) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 3.396s`; On base: red (fails) |
| AC-2 | `cmd/factory/statustest/verify_test.go:70` (`TestVerifyBriefs/T-048 AC-2: …`) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 3.396s`; On base: red (fails) |
| AC-3 | `cmd/factory/prtest/verify_test.go:15` (`TestPRVerify/T-048 AC-3: …`, subtests a pass, a fail, no result line, not run, none declared) | `ok github.com/GermanDZ/software-factory/cmd/factory/prtest 15.700s`; On base: red (fails, panics at verify_test.go:103 reading a body with no `## Verify`) |
| AC-4 | `cmd/factory/statustest/verify_test.go:90` (`TestVerifyBriefs/T-048 AC-4: …`) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 3.396s`; On base: red (fails) |
| AC-5 | `cmd/factory/statustest/verify_test.go:108` (`TestVerifyBriefs/T-048 AC-5: …`) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 3.396s`; On base: red (fails). By hand: the base's binary and the head's, on this repository (no `verify:`), print the same `brief T-048 --step build` byte for byte and the same `--step judge-tests` but for its `step_hash` line (the step file changed, as expected), with the same stderr |
| smoke | `make smoke` | `smoke: pass`. Run as the session's environment stands it fails at the smoke's own `git push` to its temporary origin (`fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`): the judge session sets `GIT_CONFIG_COUNT`/`remote.origin.pushurl`, which `tools/smoke/smoke.sh` does not clear; with those unset it passes. The branch does not touch the smoke (Pre-existing finding below) |

The tests reach the system: `statustest` runs `factory brief` on clones whose base holds the adapter and `SKILL.md`, and the AC-4 case adds a `SKILL.md` on the branch only, so a branch read would show; `prtest` runs `factory pr` with the fake `gh` and checks the recorded `--draft` and the body's order. Every one is red on the base. `go test -count=1 ./steps ./internal/adapter ./internal/brief ./internal/tools ./tools/process`: all `ok`.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: steps/judge-tests.md changes a `checks:` path no decision names (14827e7) | fixed in 52bd03e: D-124 names `steps/judge-tests.md` and gives the reason (the paragraph shows only when the base holds a verify skill; adds a check, weakens none); accepted by the owner judge in 0b6eea4. Judged on its reasons: the judge-tests brief here, with no `verify:`, is the base's but for `step_hash`, and no sentence or bullet was removed |
| Important: steps/inception.md:74 lacks a commented `verify:` line, R-5 (14827e7) | fixed in 52bd03e: `# verify: .claude/skills/verify …` after `review:`, `skills/sf-inception/SKILL.md` regenerated, `go test ./steps` ok |
| Nit: AC-5's test does not compare with the base's bytes or `Render` at `Verify: ""` (14827e7) | left: in ship-notes' Not checked with its reason, and the test file is unchanged since |
| Pre-existing: `internal/runner/runner.go:289` drops `Brief.Notes` (Not checked) | left |
| Nit: `factory brief --json` notes now carry their label (Not checked) | left |
| Nit: `factory pr` reads only a bare `result:` line (Not checked) | left |
| Nit: AC-5 test compares briefs with each other, not with the base (Not checked) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/build.md`, `judge-tests.md` and `inception.md` changed with their skills, `go test ./steps` ok; `{{.Verify}}` is on `steps.Ctx`; no judgment bullet added |
| R-3 | held: `statustest/verify_test.go` and `prtest/verify_test.go` sit in their command groups, helpers prefixed `verify*`, `t.Parallel()` first |
| R-4 | held: `cli.go`'s change prints notes on the writer it is given; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added |
| R-5 | held: `verify` row in the logical view's adapter table, commented lines in `examples/studiolo.factory.yml` and `steps/inception.md`, no default with its reason (unset is none, doc comment), `checkVerify` refuses absolute and `..` naming `verify` |
| R-6 | held: the judge's new paragraph asks for a `verify` row in the Criteria table, not bullets |
| R-7 | held: `verifySkill` reads `SKILL.md` with `e.Show(a.Base, …)`; `verify` adds no part, only `Ctx.Verify`, and with it unset the brief is unchanged (AC-5, and the by-hand diff above) |

Docs: the logical view (adapter row, `reads` row, brief paragraph and `Brief.Notes`), the development view, scenario `T-048.md` and `17.md`, and `docs/landscape.md` follow the change. D-123 and D-124 are new files; no accepted decision was edited. The item's `status: in-progress` claims nothing the tests do not show.

## Findings

- Pre-existing: tools/smoke/smoke.sh:17: the smoke clears `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_NOSYSTEM` but not `GIT_CONFIG_COUNT`/`GIT_CONFIG_KEY_*`/`GIT_CONFIG_PARAMETERS`, so in a judge session whose environment sets `remote.origin.pushurl` to a no-push path its own push to the temporary origin fails and `make smoke` reads red on any branch; unset those in the script as `internal/testgit` does.
