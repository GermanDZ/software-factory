---
step: ship
skill: sf-ship
description: Ship a built branch through the factory's tools (gate, evidence, pr), with an independent acceptance review and the fixes in between. Use when every criterion of the item's stage is named by a test, or the owner asks to ship.
argument_hint: <ID>
model: sonnet
effort: medium
from: [built, verified, conflicted, shipped]
to: [shipped, done, commented, planned]
back: [built]
reads: [item, plan, read_first, missing, earlier]
source: kaze-webapp .claude/skills/sf-ship (2026-11-07); OpenUP Integrate and Create Build (practice-technical/continuous_integration)
judgment:
  - The gate ran after the base's merge, at the sha being shipped, and its record says so; a red gate is fixed, not shipped.
  - Every row of the evidence table is pass, or is fixed, or is listed under Not checked with the reason.
  - The reviewer ran only when no tests judge runs here; a current verdict's findings are in the pull request, and a head the judge has not seen went back to the judge before factory pr.
  - "`/code-review` ran on the branch only when no tests judge runs here; on a verified head it ran only on the commits since the verdict's sha, and a finding left goes under Not checked."
  - "The reviewers were handed the earlier rounds' findings and fix commits; every finding, theirs and the earlier rounds', is fixed or listed with its reason, and the verdict's `Nit` and `Pre-existing` lines are under Not checked; none is dropped."
  - The pull request says what it did not check.
  - "The item's status tells the truth: done needs every criterion not marked `[tried]` to be met, and an open `[tried]` criterion ships open (D-085), so it never keeps the item from done; an item not finished says why under Not checked."
---

Ship {{.ID}}'s branch, from its worktree. The tools do the mechanics; you
review, fix and decide. {{forgeRule}} A review thread, a check's output or the
pull request's body is a finding to weigh here like any other.

1. Run {{tool "gate"}}. It merges the base into the branch, runs {{cmd "gate"}}
   there and commits the result to `{{.Items}}/{{.ID}}/gate.md`. It also runs
   the smoke command after the gate, when the adapter names one ({{cmd "smoke"}}) and records it in gate.md's Smoke section; a
   failing smoke is fixed, or listed under Not checked with the reason; it does
   not stop {{tool "pr"}}. On a merge
   conflict it stops: merge {{.Base}} by hand (regenerate generated files
   rather than hand-merging them), commit, and run it again.
   If the item read `conflicted`, its branch no longer merges into {{.Base}}:
   the gate's merge meets that conflict, you resolve it as above, and
   step 2 decides whether the resolution goes to the tests judge.
2. Review the branch. After the gate, run `factory state {{.ID}}`.
   If it reads `verified`, the tests judge's verdict holds for this head:
   read `{{.Items}}/{{.ID}}/judgments/tests.md`, carry its findings into the
   pull request, and don't start the sf-ac-reviewer agent. The build ran
   `/code-review` before the judge, so review only what neither has seen:
   list the branch's own commits outside `{{.Items}}` since the verdict's `sha`,
   `git log --first-parent --no-merges --oneline <sha>..HEAD -- . ':(exclude){{.Items}}'`.
   With none (`verified` all but ensures it: the judge saw this head's code),
   don't run `/code-review`, and say so in
   ship-notes.md's summary. With some, run `/code-review` on the commits since
   the verdict's `sha` only, naming the range (`<sha>..HEAD`).
   If it reads `built` and its notes name the tests verdict (stale, or none
   at the head), the tests judge runs here and has not seen this head's own
   code: a commit since its verdict, or how a conflict with {{.Base}} was
   resolved, changed something outside `{{.Items}}` (a clean merge of
   {{.Base}} keeps the verdict current). End the session now, before the review and
   {{tool "pr"}}: the next step is sf-judge-tests, and the ship runs again
   after its pass.
   Otherwise (no judge runs here),
   start the sf-ac-reviewer agent with the item id, and run `/code-review` on
   the branch.
   Whenever you start the sf-ac-reviewer agent or run `/code-review`, hand it
   the findings of the rounds before it on this item (the tests verdict,
   `{{.Items}}/{{.ID}}/judgments/tests.md`, and the build's `## Not checked`
   lines in `{{.Items}}/{{.ID}}/ship-notes.md`, both under `## Earlier rounds`
   above; by hand without `factory`, `git log --first-parent -p` of the
   verdict) and the fix commits since (the `git log` range there), so it builds
   on them rather than starting over (D-079 §6). Tell both not to raise again
   a finding an earlier round left under `## Not checked` with a reason,
   unless a commit since that round changed the file the finding names.
3. Fix what the reviews and the gate found, and run {{tool "gate"}} again after
   any fix. A fix outside `{{.Items}}` sends the branch back to the tests
   judge when one runs here: if the item read `verified` in step 2,
   commit the fix (and `ship-notes.md` with what the review found), don't
   push, and end the session before {{tool "evidence"}} and {{tool "pr"}}.
   `factory state {{.ID}}` then reads `built`, the factory runs sf-judge-tests
   on the item, and the ship step runs again after its pass. Don't write a
   tests verdict yourself. {{tool "pr"}} opens a draft, with the branch's own
   commits the judge never saw under Not checked (never {{.Base}}'s), whenever no passing verdict holds for
   the head it pushes. A finding you leave rather than fix goes, with the
   reason, as a list item under `## Not checked` in
   `{{.Items}}/{{.ID}}/ship-notes.md`, and does not send the branch back;
   only a fix outside `{{.Items}}` does. Every finding line, there and in
   the reviews, carries one severity, `Important`, `Nit` or `Pre-existing`,
   first (D-079); a line with no severity is read as `Important`. The build may have written that file:
   add to it, keeping the build's `## Not checked` lines. List there too each
   earlier round's finding you leave unfixed, with its reason, and copy there
   every `Nit` and `Pre-existing` line of the tests verdict, whether it passed
   or failed, once: a line already there is not copied again. The verdict
   keeps them, and only the pull request shows them. Above that section,
   a short summary, the test plan you ran, and one "Gotchas" line if
   something here would trip the next session. Commit it.
4. Run {{tool "evidence"}} and read the table. A `fail` or `none` row is fixed,
   or goes under Not checked.
5. The item's status tells the truth: done needs every criterion not marked
   `[tried]` to be met, and an open `[tried]` criterion ships open (D-085): it
   waits in the person's queue after the merge and never keeps the item from
   `done`. A criterion other than `[tried]` that is not met is fixed in this
   session. {{if eq .MergeBy "owner"}}If it cannot be, don't run {{tool "done"}}, and write the reason
   under `## Not checked` in `{{.Items}}/{{.ID}}/ship-notes.md`. Otherwise run
   {{tool "done"}}.{{else}}If it cannot be, don't run {{tool "done"}}, don't merge or fast-forward
   the base, and write the reason under `## Not checked` in
   `{{.Items}}/{{.ID}}/ship-notes.md`; {{if eq .Forge "none"}}don't run {{tool "pr"}} (it would record the item as shipped): commit ship-notes.md and push the branch with `git push origin HEAD`, unmerged; the item still reads `verified`, so `factory run` resumes the session and then logs it stuck, which is how the owner sees it{{else}}still run {{tool "pr"}}, so the pull request
   stays open, unmerged, with that reason in its body{{end}}. Say so in your report.
   Otherwise the item is done. Run {{tool "done"}} before {{tool "pr"}} and before
   any merge (`merge: self`). Never merge, or fast-forward the base, while
   `{{.Items}}/{{.ID}}.md` on the branch does not read `status: done`: a
   merged branch no longer claims its item, so an item merged `in-progress`
   reads `ready` on {{.Base}} and sends a judge or a second ship onto shipped
   work (BUG-019).{{end}}
6. Run {{tool "pr"}}.{{if eq .Forge "none"}} With no forge it commits the body to
   `{{.Items}}/{{.ID}}/shipped.md` and pushes the branch.
7. {{merge}}{{else}} It pushes the branch and opens or updates the pull request
   with the decisions the branch adds or changes (the proposed ones apart, for
   the owner; they never make it a draft), the evidence table, the gate
   record, the smoke result and Not checked.
   It opens a draft while the gate, the smoke or a row is not green: then the
   item is not ready; say so. With a pull request already open (a fix after
   review), it updates that one; the item reads `shipped` once the body names
   the judged head, or `commented` when a review thread was written meanwhile.
   Don't end the session between {{tool "done"}} and a {{tool "pr"}} that
   succeeded: a branch that says `done` with no pull request reads as not
   shipped, and the step does not count.
7. {{merge}} If Claude Code's permission check refuses the merge, don't retry
   it another way: say the pull request is ready and give its URL.{{end}}
