---
judge: spec
verdict: fail
sha: 5fbd72e1e02f95a032b1f3c9d56982db8a672984
step_hash: 39a04210de02
release: v0.2.1-0.20261130095228-9d4a66f2e1d3
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4 |
| 2 one session's worth | yes | a plan can stage it: adapter field and decision, the judge step, the engine's routing, the merge tool, pr's rewrite |
| 3 scope in and out | no | title, `# T-087` heading, `## Scope`, AC-5 |
| 4 no open call | no | `## Notes`, AC-1, AC-3, AC-4 |
| 5 within the vision | yes | the judge is a session whose verdict is a file; the engine reads it (vision's Out of scope, D-001, D-005) |

## Findings

- 3 scope in and out, `## Scope` and the `# T-087` heading: the Scope's Changes and Not changed describe the narrow ask (a field naming a box, the merge tool reading the forge body's tick, the engine reading the box from `ship-notes.md`) and cite AC-1 to AC-4 for things those criteria no longer say (its "(AC-4)" on kaze-webapp's adapter now points at pr's body rewrite); the heading still reads "merge only the pull requests whose body ticks the template's Low risk box". The "Owner's direction" paragraph asks the plan to reconcile them, which leaves two scopes in one file. Rewrite the heading to the title and replace Changes and Not changed with the widened scope: the adapter's rubric field under `merge: self`, the `sf-judge-merge` step and its generated skill, the `merge.md` verdict, the engine's shipped routing on it, the merge tool reading it, `factory pr`'s re-tick, the decision and the views; and Not changed: `merge: owner`, `merge: self` with no rubric, this repository's adapter, how the ship step ticks the box, decisions' pull requests. Keep the Why's code facts as facts about today's path.
- 3 scope in and out, AC-5 against Not changed: Not changed says kaze-webapp's adapter and its D-076 change in kaze-webapp "by its owner or its own item, after the merge", while AC-5 makes that change (adapter to `merge: self`, a rubric, a decision superseding kaze's D-076) part of this item's acceptance. Say in Scope that the kaze-webapp change is a follow-up in kaze-webapp (filed there, not built here) and that AC-5 is tried once it lands; or drop AC-5 to that item.
- 4 no open call, `## Notes`: every draft decision is for the narrow rule (field `merge_if_ticked`, "ticks the box alone", forge body vs `ship-notes.md`, the relation to D-063 §2 as a rule by declared box). None drafts the widened design's calls. Replace them with drafts for: the rubric field's shape and path rules (as D-118 §1, §2: one file, read at the base, refused if absolute or holding `..`); what the merge judge reads and its model and effort; that a rubric is a per-pull-request merge rule and how it stands against D-063 §2 (supersedes §2 only for adapters naming a rubric, or not at all); and whether the judge runs under the owner judge's `judges:` list or whenever a rubric is named.
- 4 no open call, AC-1 and AC-3: `verdict: owner` already means "route to `sf-judge-owner`" for the spec and questions judges (D-005 §5, D-054 §1); here it means next none and a person merges, with no owner judge. Record in Notes that a merge verdict `owner` never routes to `sf-judge-owner` and is not a `needs-owner` or `needs-person` row (as D-151 §4's hand-off), or name the value differently (`hold`), so a later session does not reopen which route it takes.
- 4 no open call, AC-3 and AC-4: the order of steps after the verdict is not drafted. The ship step runs `pr` before the merge judge exists, so AC-4's re-tick needs `factory pr` to run again after the verdict: say which session runs it (the ship step that follows a `merge` verdict, the merge tool, or the judge), and that the verdict's commit, in the items directory, does not make the tests verdict or the gate stale (D-039 §2's items-only rule), so the re-ship does not rerun the gate.
- 1 testable from outside, AC-4: "the merge judge never changes the item's code or tests" is a session's conduct, not an outcome a test reaches. Restate it as a check on the result, e.g. "the commits the merge judge's step adds change only `<items>/<ID>/judgments/merge.md`" (testable on a fixture by the step's `to` or by the runner's diff), or move it to the step's rubric and out of the criterion.
