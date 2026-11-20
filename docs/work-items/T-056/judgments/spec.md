---
judge: spec
verdict: fail
sha: 12d211ce2aadd13dc559e4776de83575e03b3396
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 reach a `make check` failure, an exit code and a `report.json` with stand-in judge and grader commands |
| 2 one session's worth | yes | a plan can stage it: format and check, the tool with stand-ins, the grader, the seed |
| 3 scope in and out | yes | Scope In/Out |
| 4 no open call | no | AC-5, Notes "what an eval case gives the judge" |
| 5 within the vision | yes | the engine reads no report and gates nothing (vision "Out of scope", D-001, D-005) |

## Findings

- 4 no open call, AC-5: AC-5 requires BUG-005 as an incident case, but AC-1 requires each case to name "the item" and the commit a judge judges, and BUG-005's defect has no such item: the sentence it fixed (`steps/plan.md`, process.md §8) came in with `ae61659 feat(steps): step library…`, before the item process (D-004) and before any judge existed (D-005), so no spec, questions, tests or owner judge ever had an item whose brief carried the defect; the Notes leave "which judge should have caught it" to the plan, which may find there is none. Smallest rewrite: either name in AC-5 (and the Notes) the item, the commit and the judge the BUG-005 case judges, checked against the history (for example the tests judge on BUG-005's own branch with the fix reverted, if that is the intent), or drop BUG-005 from AC-5 for "at least one incident whose cause was a merged item judged by a judge, picked by the plan from `factory log --outcomes` or a `BUG-` naming its cause item".
- 4 no open call, Notes "what an eval case gives the judge": the draft decision says the judge gets "the brief `factory brief <ID> --step <judge>` prints there", but leaves open which binary renders it and how the engine sees the past; the engine reads `origin/main` and pushed branches, not the checkout, so a clone "at the case's commit" alone does not give it the old item state, and rendering with the case commit's own binary would measure the old rubric (or none, before the judges existed) rather than the `step_hash` under test. Smallest rewrite: one sentence in that draft decision: the brief is rendered by the binary and `steps/` under test (whose `step_hash` the report names), against a clone whose base ref and item branch the tool sets to the case's commit(s), so AC-2's per-`step_hash` report measures the current rubric on the past item.
