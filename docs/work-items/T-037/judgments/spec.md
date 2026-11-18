---
judge: spec
verdict: fail
sha: 93b06c5264c4da596469a80fa074d956ed4f996f
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2, AC-5 |
| 2 one session's worth | yes | Notes, Size: AC-1 to AC-3 then AC-4 and AC-5 as a second item |
| 3 scope in and out | yes | |
| 4 no open call | no | Notes, "Ordering with T-036" |
| 5 within the vision | no | Notes, both owner questions |

## Findings

- 1 testable from outside, AC-2: "the tests judge's verdict and the owner judge's verdict pass without a finding" is what a model session decides, which no test reaches, and the owner judge (T-031) judges proposed decisions and needs-owner questions, never a branch's criteria, so it has no verdict on them to pass; rewrite AC-2 as outcomes a command shows: `factory brief <ID>` for `sf-judge-tests` lists each marked criterion as left to a person and not among the criteria to refute, and an item whose unmarked criteria are named and whose tests verdict passes at its head reads `shipped` once its pull request is open and `done` on `origin/main` after its merge; leave the judges' behaviour on marks to the rubric in `steps/judge-tests.md` (Scope already says so) and drop the owner judge from the criterion.
- 1 testable from outside, AC-1: one criterion carries four outcomes (`built` in `factory status`, the conformance test passing, the `factory evidence` row and exit code, `factory pr` opening ready); split it into AC-1 (state `built` and the conformance test with no test naming the marked criterion), a criterion for `factory evidence` (the `waiting for a try` row, not counted toward the exit code) and one for `factory pr` (the row in the table, opened ready when everything else is green), so a failing test names the outcome that broke.
- 1 testable from outside, AC-5: it does not say when or where the criterion reads `rejected`: the bug is on its own filing branch (`docs/BUG-n-file`), which the engine does not read as the done item's record, and "no longer shows the criterion in the queue but reads it `rejected`" names no command; say where the rejection record is written (on the bug's filing branch or a pull request of its own, as the `tried/AC-n.md` draft decision implies) and the outcome after which pull request merges: e.g. "after the rejection's pull request merges, `factory status` no longer lists the criterion in the person's queue and `factory evidence <ID>` reads it `rejected (BUG-n)`", and before that merge what `factory status` shows.
- 4 no open call, Notes "Ordering with T-036": the note is stale; T-036 is done and D-082 §3 is accepted ("Accepted by a person:" in Notes with an owner question, so the item waits), and `steps/adopt.md` says so, so this item's build must supersede an accepted decision; add a draft decision (agent's choice) that supersedes D-082 §3 with the `[tried]` mark, list `docs/decisions/D-082.md` and `steps/adopt.md` in the item's reads or Notes, and replace the ordering note with "T-036 landed first; this item's build updates `steps/adopt.md` and supersedes D-082 §3".
- 5 within the vision, Notes owner questions: the vision's out-of-scope line says only deploying, deleting data, sending anything, paying, and safety, privacy or legal exposure wait on a person, and its measure "Items and decisions waiting on a person" counts only D-054 §2's cases; a `try` row waiting on a person contradicts both as written, and the owner questions name D-054 §2 and process.md §2 but not these lines; keep the two owner questions and name in them the exact vision lines the item changes (the "Stopping for a human" out-of-scope sentence and that success measure) and the rewrite recommended for each, so the next spec judge routes the item as `owner` (D-005 §3: a change to the vision's scope or a success measure) for the owner judge to decide.
