---
judge: tests
verdict: pass
sha: e259b86483e6ef3fb1517b7a621957cbac2e6282
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261123200311-311a98c3c1c6
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/prtest/template_test.go:72` `TestPRTemplateFilled`, `:196` `TestPRTemplateOwnSections` | `ok github.com/GermanDZ/software-factory/cmd/factory/prtest 11.312s` (On base: red, fails: the template's unticked `- [ ] High risk` and second copy of each heading reach the body) |
| AC-2 | `cmd/factory/prtest/template_test.go:114` `TestPRTemplateUnfilled` | `ok github.com/GermanDZ/software-factory/cmd/factory/prtest 11.312s` (On base: red, fails: no Not checked line names the template) |
| AC-3 | `steps/template_test.go:14` `TestTheShipStepFillsTheTemplate` | `ok github.com/GermanDZ/software-factory/steps 0.201s` (On base: red, does not build, `tools.TemplatePaths` is new; the assertions would fail too, since the base's `steps/ship.md` names no template) |
| AC-4 | `[tried]`: a real ship session in kaze-webapp filling its own template; no test here can run that session, so the mark holds | waiting for a try |
| smoke | `make smoke` | `smoke: pass` |

How each was tried: AC-1's tests run `factory pr` in-process on a fixture repository with the template and notes committed at the head, read the body file a fake `gh` logged and, with `forge: none`, the committed `shipped.md`; they count heading lines in output `pr` assembled, not fixture values, and the base run shows they fail without the change. AC-2 covers notes lacking one and two headings, no `ship-notes.md` (removed by a commit), notes quoting the template in a fence, and no template, asserting the Not checked line names exactly the missing headings. AC-3 renders the ship step for a brief (runner and not) and the skill context and reads the generated `skills/sf-ship/SKILL.md`, with the path order taken from `internal/tools/pr.go`'s `templatePaths`. Also run: `go test -count=1 ./steps ./internal/tools ./tools/process` all ok (skill drift, conformance, architecture names).

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/ship.md` and `skills/sf-ship/SKILL.md` change together and `go test ./steps` (drift) passes; the new text uses existing `Ctx` fields; the judgment list is unchanged |
| R-3 | not quite: the new file sits in `prtest` and calls `t.Parallel()`, but its helpers are unprefixed (Nit below) |
| R-4 | held: the new code in `internal/tools/pr.go` reads only git through the existing `git` helper and writes no stdout or env |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Pre-existing: `templatePaths` (`internal/tools/pr.go:31`) leaves out `docs/PULL_REQUEST_TEMPLATE.md` and the `.github/PULL_REQUEST_TEMPLATE/` directory (9ac9b1a, ship-notes Not checked) | left: no commit since 9ac9b1a changed `internal/tools/pr.go` |
| Nit: whether the session ticked the right box is not checked by `pr`, by design (9ac9b1a, ship-notes Not checked) | left: by design (D-001, D-149 §2) |

## Findings

- Nit: cmd/factory/prtest/template_test.go:13: R-3 asks a new command-test file to prefix its helpers with its own name so parallel branches' files compile together, but `riskTemplate`, `filledNotes`, `templateHeadings`, `notCheckedOf` and `countLines` are generic package-level names in `prtest` (no collision today); rename them with a `tmpl` prefix.
- Nit: docs/architecture/development-view.md:117: the dependency paragraph says `steps`' tests import `state`, but `steps/template_test.go:8` now imports `internal/tools` (for `TemplatePaths`); add "and `tools`, for the template paths the ship step names" to that sentence.
