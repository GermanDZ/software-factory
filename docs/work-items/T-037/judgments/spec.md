---
judge: spec
verdict: fail
sha: 7b280e0e8fd495269d48c73256a624f876d64b7d
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-5 cites the wrong criterion for the person's queue |
| 2 one session's worth | no | Notes, "Size" still uses the old AC numbers |
| 3 scope in and out | yes | |
| 4 no open call | yes | Notes: draft decisions, including superseding D-082 §3 |
| 5 within the vision | owner case once 1 and 2 are fixed | Notes, both owner questions: they name the vision's "Stopping for a human" sentence and its "Items and decisions waiting on a person" measure (D-005 §3, a change to the vision's scope and a success measure). Keep them as written: the next spec judge routes the item as `owner` |

## Findings

- 1 testable from outside, AC-5: "the person's queue (T-031 AC-5)" points at the wrong criterion. T-031 AC-5 is about `factory brief <D-NNN>` for `sf-judge-owner`. The person's queue is T-031 AC-10 (`needs-person` rows in `factory status`) and AC-11 (`factory run` skips them). A test written from AC-5 would follow the wrong reference. Fix: change "(T-031 AC-5)" to "(T-031 AC-10, AC-11)".
- 2 one session's worth, Notes "Size": the split still uses the numbers from before the rewrite. It says "AC-1 to AC-3 first (the mark, the evidence, the judges, the queue in `factory status`)" and "AC-4 and AC-5 (the dashboard actions; needs T-033)". Now the judges are AC-4, the queue in `factory status` is AC-5, and the dashboard actions are AC-6 and AC-7. Fix: "ship AC-1 to AC-5 first (the mark, the evidence, the pull request, the judges, the queue in `factory status`; needs T-031 only), and AC-6 and AC-7 (the dashboard actions; needs T-033) as a second item depending on it".
