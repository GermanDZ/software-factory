---
judge: tests
verdict: fail
sha: c103eb1311a647d27b9c121922b0f4516d5ece1d
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261130095228-9d4a66f2e1d3
model: opus
effort: medium
---

## Criteria

`factory evidence T-087` at c103eb1: every row `pass`, every `On base` row `red (does not build)`. The base has no `merge_rubric`, `MergeVerdict`, `retick`, `factorytest.MergeJudge` or `sf-judge-merge` step, and each test's assertion reads output that only that code produces: the route, the `merge:` line, the re-ticked body, the gate's skip line, the session log. So the assertions themselves would fail on the base, not only the build.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/adapter/mergerubric_test.go:10` (Parse on real YAML), `internal/runner/mergejudge_test.go:144` (a real `Runner.Step` on a temp clone: after the first ship it reads `shipped → sf-judge-merge`, advanced not held; the judge's prompt carries the item, the diff with the branch's hunk, ship-notes' text and the rubric at the base, not the branch's edit; the engine then reads the verdict's `box` and `reason`); the skill's generation is `steps` `TestSkillsInSync` | `ok github.com/GermanDZ/software-factory/internal/adapter 0.214s`; `ok github.com/GermanDZ/software-factory/internal/runner 10.115s`; `ok github.com/GermanDZ/software-factory/steps 0.451s` |
| AC-2 | `cmd/factory/mergetest/mergejudge_test.go:91`, `:111`, `:122` (factory `merge` with a fake `gh`: none, hold, merge on a body ticking High risk, stale, no rubric) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 6.295s` |
| AC-3 | `cmd/factory/mergetest/mergejudge_test.go:12`, `:46`, `:73` (`status --json`, `status`'s DETAIL, `next`; items-only commit keeps the gate record current; code commit makes it stale) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 6.295s` |
| AC-4 | `cmd/factory/prtest/mergejudge_test.go:24`, `:51` (the body `pr edit` sends, kaze-shaped, twice the same; hold, none, no rubric, unknown box), `internal/tools/retick_test.go:10`, `internal/runner/mergejudge_test.go:193` (the second ship's tools `gate ok,pr ok,merge ok`, `gate.md`'s blob unchanged, `pr create` before `pr merge`, the judge's commits change only `judgments/merge.md`) | `ok github.com/GermanDZ/software-factory/cmd/factory/prtest 5.792s`; `ok github.com/GermanDZ/software-factory/internal/tools 0.145s`; `ok github.com/GermanDZ/software-factory/internal/runner 10.115s` |
| AC-5 | `internal/runner/mergejudge_test.go:246` (one `Runner.Run`: the exact session list, BUG-1 merged once and re-ticked, BUG-2 shipped → none, held, and a second run starts nothing) | `ok github.com/GermanDZ/software-factory/internal/runner 10.115s` |
| smoke | `make smoke` | `smoke: pass` |

The verdict a fixture judge writes for AC-1 is the fake's output, as for every judge step. The test checks what the engine reads back from that verdict. The step's own text asks for `box`, the rule per finding and `hold` with no rubric (`steps/judge-merge.md` judgment and body).

## Earlier findings

No earlier tests verdict exists on this branch. The build left these lines under Not checked:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: code commits 61c2399, 40ca306 and the views in f7a0b5e, not the same commits (build) | left |
| Nit: a merge verdict is a file any session on the branch could write; D-155 §11 (build) | left |
| Nit: the merge judge's inputs are written by the sessions it judges; labelled as data (build) | left |
| Nit: the kaze-webapp follow-up is out of scope and not filed here (build) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `state.go` adds the route after the hand-off check; `hasWork` and verdict currency are untouched, and the merge verdict uses `OwnWorkUnchangedSince` |
| R-2 | held: `skills/sf-judge-merge/SKILL.md` matches its step (`TestSkillsInSync`); `{{.MergeRubric}}` is a new `steps.Ctx` field; judgment has 5 bullets |
| R-3 | held: the tests are in `mergetest` and `prtest`, the shared fixture is exported from `factorytest`, and every test calls `t.Parallel()` |
| R-4 | held: no `os.Stdout`, `os.Getenv` or bare `exec.Command("gh")` in `internal/tools`, `internal/runner` or `cli` |
| R-5 | not held: the field is in the logical view's adapter table, both `examples/*.yml` and `checkMergeRubric`, but `steps/inception.md` has no commented `merge_rubric` line (see the findings) |
| R-6 | held: the step puts the rules in a table and writes `- ` lines only for findings |
| R-7 | not held: the parts `rubric`, `diff` and `notes` are guarded by `wants` and closed with `mark`, but the logical view's step `reads` row (`docs/architecture/logical-view.md:153`) does not list them (see the findings) |

Checks changed: `steps/judge-merge.md` is named by D-155 §9, which this branch adds and the owner judge accepted; it is judged on those reasons and holds. No accepted decision was edited: D-155 is new, and D-063 §2 is superseded through D-155, not edited.

## Findings

- Important: steps/inception.md:79: review rule R-5 does not hold: the new adapter field `merge_rubric` has no commented line among the adapter fields that inception writes (`bookkeeping`, `review`, `verify`, `checks`, `gate_owner_exit` all have one), so a new repository's inception never offers it; add a `# merge_rubric: docs/merge-rubric.md   # under merge: self with a forge, a merge judge passes or holds each shipped PR by it, read from the base (D-155)` line and run `go test ./steps -update`.
- Important: docs/architecture/logical-view.md:153: review rule R-7 does not hold: the step `reads` row lists every brief part but the three this branch adds (`rubric`, `diff`, `notes`, the merge judge's, T-087, D-155 §6), so the view no longer names what `brief.Build` reads; add each with its heading and source (the rubric at the base through `mergeRubric`, `Engine.BranchDiff` cut at `brief.MaxPatch`, `ship-notes.md` at the ref).
