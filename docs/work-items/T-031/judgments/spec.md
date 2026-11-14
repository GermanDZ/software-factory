---
judge: spec
verdict: fail
sha: 1a68fefaa8195a387f911693aeb6d72a659b6825
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3, AC-4, AC-5 |
| 2 one session's worth | yes | plan can stage decisions (AC-1 to AC-3) before the needs-owner route (AC-4, AC-5), as Notes' "Size" says |
| 3 scope in and out | yes | |
| 4 no open call | no | Notes' two owner questions; AC-4 and AC-5's verdict file and state |
| 5 within the vision | yes | the vision's out-of-scope line and measures change under D-054's Consequences, which the owner accepted |

## Findings

- 1 testable from outside, AC-3: it bundles four outcomes (the verdict file and its fields, `accept` editing the decision, `supersede` adding a decision, the run log row) and states them as what a model session does, which no test can run; split it into one criterion per outcome, each reachable without a live session, e.g. "AC-3 `factory status` and `factory next` stop listing a decision once `docs/decisions/judgments/D-NNN.md` with `verdict: accept` and its blob as `sha` is on the base", "AC-n a `supersede` verdict lists the decision no more and its reasons show in `factory state D-NNN`", "AC-n `factory step D-NNN` with a stub session appends a run-log line with step `judge-owner`, the model and effort", and put what the session writes (status `accepted`, the new decision) in the step's rubric instead of an AC.
- 1 testable from outside, AC-4: "the questions verdict holds for the plan as edited" is an implementation detail, and moot: with no open questions the item reads `planned` whatever the verdict says (D-011 §4, internal/state/state.go:504); "`ready` for the spec judge's" is wrong on a claimed branch, since answering edits the item, the spec verdict goes stale and the item reads `claimed` with next `sf-judge-spec` (internal/state/state.go:849); rewrite as two criteria from the outside: "an item whose questions verdict is `owner` reads next `sf-judge-owner` in `factory status`, and once no owner question is left open in its plan it reads `planned`", and "an item whose spec verdict is `owner` reads next `sf-judge-owner`, and once the item file changes it reads next `sf-judge-spec` again".
- 1 testable from outside, AC-5: three outcomes in one (a person row in `factory status` with reasons, the item waiting, `factory run` going on) and the state is unnamed; name the state and the verdict file it reads (see the point 4 finding) and split it, e.g. "AC-n an item or decision whose owner verdict is `person` reads `needs-person` in `factory status` with the verdict's findings as notes" and "AC-n `factory run` with a stub session, given a `needs-person` item and a ready one, runs the ready one and exits 0".
- 4 no open call, Notes "Owner question: … Accepted by …": not one of D-005 §3's cases (nor D-054 §2's); turn it into a draft decision "(agent's choice)" with its recommendation, `**Accepted by**: owner judge, <date>, verdict <path>`.
- 4 no open call, Notes "Owner question: … money beyond the adapter's budgets …": D-054 §2, accepted by the owner, already settles that everything outside its list is the owner judge's, and AC-5's list omits money while the Notes recommend adding it; decide it as a draft decision "(agent's choice)" (either follow D-054 §2 as written, or route it to a person until the pacing runner, citing D-054 §5) and make AC-5's list match it.
- 4 no open call, AC-4 and AC-5: the Notes say where a decision's verdict lives but not where the owner judge's verdict for a needs-owner item lives, nor the name of the person state, nor how the engine tells "owner judge owed" from "owner judge routed to a person" for an item; add a draft decision, e.g. `<items_dir>/<ID>/judgments/owner.md`, `verdict: answered | person`, `sha` the blob of the file whose questions it answered (the plan for a questions `owner`, the item for a spec `owner`), and a state `needs-person` whose next is "person", which `factory run` skips.
