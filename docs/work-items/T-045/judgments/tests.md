---
judge: tests
verdict: pass
sha: 28a3ba2432fc9b0065e4fdd07df6e3e6d81e3fb8
step_hash: 898a410026b9
release: v0.1.1-0.20261120161420-19c6032658bc
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/rules_test.go:150` (`TestReviewRulesMatched`, "T-045 AC-1: …"): the in-process binary on a fixture clone, base `docs/review.md` with three matching and five non-matching or unreadable entries; On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 2.031s` (`-run TestReviewRules`) |
| AC-2 | `cmd/factory/statustest/rules_test.go:166` (same test, "T-045 AC-2: …"): the branch edits R-1, removes R-2, adds R-9; the section holds the base's text only; On base red (fails) | same run, ok |
| AC-3 | `cmd/factory/statustest/rules_test.go:255` (`TestReviewRulesCodeReview`): build's and ship's sections byte-equal to the judge's, each step's `/code-review` sentence, and a verified ship whose commits since the verdict touch only `docs/work-items/` gets no section while the judge's stays; On base red (fails) | same run, ok |
| AC-4 | `cmd/factory/statustest/rules_test.go:182` (`TestReviewRulesSkipped`): R-7 (no `paths:`) and R-8 (no `from:`) left out, one `factory: review rules:` stderr line naming both, brief on stdout, exit 0; On base red (fails) | same run, ok |
| AC-5 | `internal/runner/retro_test.go:214` (`TestRetroReviewRules`, the prompt `Runner.Retro` sends through a fake `claude`) and `steps/review_test.go:62` (`TestRetroSkillReviewRules`, `skills/sf-retro/SKILL.md` read from disk); On base red (does not build): the assertion is on step text the base lacks (`steps/retro.md` has no such sentence at 19c6032), so it would fail, not only not build | `ok  github.com/GermanDZ/software-factory/internal/runner 68.598s`; `ok  github.com/GermanDZ/software-factory/steps 0.289s` |
| AC-6 | `cmd/factory/statustest/rules_test.go:221` (`TestReviewRulesNone`): for judge-tests, build and ship, the brief with no `review:` equals the brief with a `review:` file matching nothing, holds no review text, no stderr, no `review` part; `steps/review_test.go` holds the step without `ReviewRules` equal to the step with the block removed; On base red (fails) | same statustest run, ok |
| AC-7 | `cmd/factory/statustest/rules_test.go:304` (`TestReviewRulesJudgeRows`): the judge's step text holds the one-row-per-rule table sentence with a rule matched and not without; On base red (fails) | same statustest run, ok |
| smoke | `make smoke` | `smoke: pass`, run with the runner's `GIT_CONFIG_COUNT`/`GIT_CONFIG_*` (push URL redirected to `.git/factory/no-push/nowhere.git`) unset; with them set, the smoke's own fixture push fails (`fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`), an effect of the judge session's environment, not the branch, which does not touch `tools/smoke/` |

Also run: `go test -count=1 ./internal/brief ./internal/state ./internal/adapter ./tools/process`, all `ok`.

Review rules: this branch's brief has no `## Review rules for this diff` section, since the base's adapter names no `review:` yet (D-118 §2); none to check.

Checks changed: `.claude/factory.yml`, `steps/judge-tests.md` and `tools/process/review_test.go` are each named by path in D-118 §8, which the branch adds (accepted by the owner judge, `docs/decisions/judgments/D-118.md`); its reasons hold: `review:` is read from the base, the judge-tests edit adds the `review` part and a guarded rule paragraph and removes nothing from the rubric, and the process test adds a check on this repository's rules file.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: the runner does not print or log `Brief.Notes` (a37c156) | left: D-118 §5 chose it; no commit since changed the runner |
| Not checked: the build's and the judge's whole-branch diff includes `items_dir`, the ship's since-verdict diff excludes it (a37c156) | left: no commit since changed `internal/state/review.go` or `internal/brief/review.go` |

## Findings

- Nit: cmd/factory/statustest/rules_test.go:280: AC-3's "matched against the paths of the commits it reviews" is tested at the brief only on its negative side (a verified ship with only `items_dir` commits since gets no section); no brief-level test has a verified ship whose later commit touches a matched path and shows that rule alone. `internal/state/changedpaths_test.go` covers `ChangedPathsSince`, so this is coverage, not behaviour; a later test could add the positive case.
