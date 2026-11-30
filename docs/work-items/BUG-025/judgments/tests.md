---
judge: tests
verdict: pass
sha: e5f1299d309c02ec050b8891434d7a7485bcac84
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261129133701-1f05c5695c37
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/prtest/template_test.go:264` (`TestPRTemplatePartlyFilled`), `internal/tools/templatesections_test.go:7` (`TestTemplateSections`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 7.317s`; `ok  github.com/GermanDZ/software-factory/internal/tools 0.130s`; evidence: pass, On base `red (fails)` |
| AC-2 | `steps/template_test.go:59` (`TestTheShipStepCarriesEverySection`) | `ok  github.com/GermanDZ/software-factory/steps 0.154s`; evidence: pass, On base `red (fails)` (every wanted line missing from the skill and both briefs) |
| AC-3 | `[tried]`: a ship in kaze-webapp after the merge, another repository; no test here can reach it, so the mark holds | waiting for a try |
| smoke | `make smoke` | `smoke: pass` |

AC-1's test runs `factory pr` in-process on a fixture repository with the item's three-section template and partly filled notes, reads the body the fake `gh` logged and `shipped.md` committed under `forge: none`, and asserts each heading once, the ticked Low risk box alone, the missing section once as the template writes it, between the notes and `## Decisions`, and the Not checked line naming the heading. These are outputs `pr` produced; on the base the whole template comes first and the assertions fail. `TestPRTemplateUnfilled`'s cases keep the whole-template body for notes holding none of the headings and for no notes (D-154 §2). AC-2's test renders the ship step as a skill and as both briefs (runner on and off) and reads the generated `skills/sf-ship/SKILL.md`; on the base it fails.

## Earlier findings

No earlier tests verdict on this branch; the build's own `## Not checked` lines in `ship-notes.md` (4458912):

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: notes ending inside an open fence or multi-line comment hide what `pr` appends (4458912) | left |
| Nit: the template's last missing section takes any footer after it (4458912) | left |
| Nit: notes holding one shared heading get the other sections without the preamble (4458912) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/ship.md` and `skills/sf-ship/SKILL.md` change together and `go test ./steps` (drift included) passes; no new literal `{{`; `.Items` and `.ID` are existing `Ctx` fields; the judgment list is unchanged |
| R-3 | held: the new test is in `prtest`, calls `t.Parallel()` first, and adds no helpers |
| R-4 | held: `internal/tools/pr.go`'s change adds no `os.Stdout`, `os.Getenv` or `exec.Command` |

D-154 supersedes D-149 §3 in part as a new file; D-149 is not edited. The development view's `factory pr` row names `templateSections` and D-154. The item's `status: in-progress` claims nothing the tests do not show.

## Findings

- Nit: steps/ship.md:140: "but those pr writes itself" names the tool without backticks, unlike `pr` elsewhere in the step; write `` `pr` `` (and regenerate the skill).
