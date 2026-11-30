---
judge: tests
verdict: pass
sha: 7ce7942ed25dc41e2066e6b969222924aacf5862
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261130095228-9d4a66f2e1d3
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/adapter/mergerubric_test.go:10`, `internal/runner/mergejudge_test.go:144` | `ok github.com/GermanDZ/software-factory/internal/adapter 0.230s`, `ok github.com/GermanDZ/software-factory/internal/runner 126.106s`; On base: red (does not build). The runner test runs the real ship and judge steps with a fake `claude`: after the first ship the item is advanced (not Held) at `shipped → sf-judge-merge`, and the judge's prompt holds the item, the rubric as the base holds it (the branch's edit absent), the diff hunk and the ship notes. The verdict is then read back as `merge`, `Low risk`, R-1, next `sf-ship`. Every asserted route and brief heading is code the branch adds, so the assertions would fail on the base too, not only fail to build |
| AC-2 | `cmd/factory/mergetest/mergejudge_test.go:91`, `:111`, `:122` | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 82.250s`; On base: red (does not build). A fake `gh` log holds one `pr merge` under `merge`, none under `hold`, no verdict or a stale one (the `merge:` line holds the reason), and today's merge with no rubric |
| AC-3 | `cmd/factory/mergetest/mergejudge_test.go:12`, `:46`, `:73` | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 82.250s`; On base: red (does not build). The real `status` and `next` cover no verdict, hold (DETAIL, skipped by next) and merge, staleness after a code commit, an items-only commit keeping the tests verdict and gate record current, and no rubric |
| AC-4 | `cmd/factory/prtest/mergejudge_test.go:24`, `:51`, `internal/runner/mergejudge_test.go:193`, `internal/tools/retick_test.go:10` | `ok github.com/GermanDZ/software-factory/cmd/factory/prtest 93.615s`, `ok github.com/GermanDZ/software-factory/internal/runner 126.106s`, `ok github.com/GermanDZ/software-factory/internal/tools 0.579s`; On base: red (does not build). The judge step's diff is only `judgments/merge.md`, `gate.md`'s blob is unchanged across the second ship, the forge log has `pr` before `merge`, and the body is re-ticked `Low risk` with the reason line |
| AC-5 | `internal/runner/mergejudge_test.go:246` | `ok github.com/GermanDZ/software-factory/internal/runner 126.106s`; On base: red (does not build). One `Run` gives exactly five sessions; BUG-1 is merged once and re-ticked, BUG-2 is held at `shipped → none`, and a second run starts nothing |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: steps/inception.md:79: R-5, no commented `merge_rubric` line in the inception step (c103eb1) | fixed in 7ce7942: the line is in `steps/inception.md` and the regenerated `skills/sf-inception/SKILL.md`, and `TestTheInceptionStepOffersTheMergeRubric` (`steps/steps_test.go`) holds it |
| Important: docs/architecture/logical-view.md:153: R-7, the `reads` row lacks `rubric`, `diff`, `notes` (c103eb1) | fixed in 7ce7942: the row names each part with its heading and source (`mergeRubric`, `Engine.BranchDiff` cut at `brief.MaxPatch`, `ship-notes.md` at the ref) |
| Nit: the architecture views follow the code in f7a0b5e, not the same commits (ship-notes Not checked) | left |
| Nit: a merge verdict is a file any session on the branch could write (ship-notes Not checked) | left |
| Nit: the merge judge's inputs are written by the sessions it judges (ship-notes Not checked) | left |
| Nit: the kaze-webapp follow-up is not filed here (ship-notes Not checked) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `state.go`'s change adds the merge route in `case open:` and the `Verdict` fields; `hasWork` and the verdicts' currency are untouched |
| R-2 | held: `skills/sf-judge-merge/SKILL.md` and `skills/sf-inception/SKILL.md` come from their steps (`go test ./steps` passes), and `judge-merge.md`'s judgment list has 5 bullets |
| R-3 | held: the new tests are in `mergetest` and `prtest`, start with `t.Parallel()`, and the shared helper is exported from `factorytest/mergejudge.go` |
| R-4 | held: no added `os.Stdout`, `os.Getenv` or bare `exec.Command` under `internal/tools`, `internal/runner` or `cmd/factory/internal/cli` |
| R-5 | held: `merge_rubric` has its row in the logical view, a commented line in both examples and in `steps/inception.md`, no default (unset is none), and `checkMergeRubric` refuses absolute, `..`, blank and `.` |
| R-6 | held: `judge-merge.md` asks for the rule table as a table and keeps `- ` lines for the findings the verdict rests on |
| R-7 | held: `rubric`, `diff` and `notes` are read at the ref or base through the engine, each guarded by `wants` and closed with `mark`, and have a row in the logical view's `reads` |

## Checks changed

`steps/judge-merge.md` (+94) is the one check path the branch changes. D-155 §9 names it for the reason given there: the merge judge's rubric is a check this branch adds, and D-155 is accepted by the owner judge.

## Findings

- no findings
