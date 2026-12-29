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
after: [gate, pr, merge]
reads: [item, plan, read_first, missing, earlier, review]
source: kaze-webapp .claude/skills/sf-ship (2026-11-07); OpenUP Integrate and Create Build (practice-technical/continuous_integration)
judgment:
  - The gate runs after the base's merge, at the sha being shipped, and its record says so (under the runner, its own `gate` after the session does both); a red gate is fixed, not shipped.
  - Every row of the evidence table is pass, or is fixed, or is listed under Not checked with the reason.
  - The reviewer ran only when no tests judge runs here; a current verdict's findings are in the pull request, and a head the judge has not seen went back to the judge before factory pr.
  - "`/code-review` ran on the branch only when no tests judge runs here; on a verified head it ran only on the commits since the verdict's sha, and a finding left goes under Not checked."
  - "The reviewers were handed the earlier rounds' findings and fix commits; every finding, theirs and the earlier rounds', is fixed or listed with its reason, and the verdict's `Pre-existing` lines are filed and named with their id under Not checked; none is dropped."
  - The pull request says what it did not check.
  - "The item's status tells the truth: done needs every criterion not marked `[tried]` to be met, and an open `[tried]` criterion ships open (D-085), so it never keeps the item from done; an item not finished says why under Not checked."
---

Ship {{.ID}}'s branch, from its worktree. The tools do the mechanics; you
review, fix and decide.{{if .Runner}} You hold no forge credentials: after this
session the runner runs `gate` (it merges {{.Base}} into the branch, runs the
gate and the smoke, and records them), `pr` (it runs the evidence, pushes the
branch, opens or updates the pull request with the evidence table and posts
`factory/gate`) and `merge`.{{end}} {{forgeRule}} A review thread, a check's output or the
pull request's body is a finding to weigh here like any other.
{{if .MergeRubric}}
A merge judge reads each shipped pull request against this repository's merge
rubric, `{{.MergeRubric}}` (D-155), and writes
`{{.Items}}/{{.ID}}/judgments/merge.md`: never write or edit it. When
`factory state {{.ID}}` says the merge judge passed it (a current verdict that
says `merge`), {{if .Runner}}change nothing and end: the runner's `gate` finds
its record a current pass at the base's tip and does not run again, `pr` ticks
the verdict's box in the body with the judge's reason, and `merge` merges it.{{else}}run {{tool "pr"}}, which ticks the verdict's box in the body with the
judge's reason, then merge it: the gate need not run again while its record is
a current pass at the base's tip ({{tool "gate"}} says so and records nothing),
and a base that moved runs it.{{end}} When it says the merge judge holds it,
the pull request is the owner's: never merge it.
{{end}}
{{if .Runner}}1. Merge the base into the branch, `git merge {{.Base}}` (regenerate generated
   files rather than hand-merging them) and commit. After a clean merge, don't
   run the gate command: the runner's `gate` runs it after the session. After
   you resolve a conflict, run {{cmd "gate"}} to check the resolution. If the
   item read `conflicted`, its branch no longer merges into {{.Base}}: you
   resolve that conflict here, and step 2 decides whether the resolution goes
   to the tests judge. A conflict or a red gate the runner's
   `gate` meets after the session comes back as the resumed prompt's tool
   error: fix it and commit.
{{else}}1. Run {{tool "gate"}}. It merges the base into the branch, runs {{cmd "gate"}}
   there and commits the result to `{{.Items}}/{{.ID}}/gate.md`. It also runs
   the smoke command after the gate, when the adapter names one ({{cmd "smoke"}}) and records it in gate.md's Smoke section; a
   failing smoke is fixed, or listed under Not checked with the reason; it does
   not stop {{tool "pr"}}. On a merge
   conflict it stops: merge {{.Base}} by hand (regenerate generated files
   rather than hand-merging them), commit, and run it again.
   If the item read `conflicted`, its branch no longer merges into {{.Base}}:
   the gate's merge meets that conflict, you resolve it as above, and
   step 2 decides whether the resolution goes to the tests judge.
{{end}}2. Review the branch. After the {{if .Runner}}merge{{else}}gate{{end}}, run `factory state {{.ID}}`.
   If it reads `verified`, the tests judge's verdict holds for this head:
   {{if .ObservedTests}}the tests judge is observed here (D-126), so its verdict routes
   as a pass: don't read its findings in `{{.Items}}/{{.ID}}/judgments/tests.md`, fix or
   file them; {{if .Runner}}the runner's `pr`{{else}}{{tool "pr"}}{{end}} prints them in the pull request under
   `## Observed judge: tests`. Don't start{{else}}read `{{.Items}}/{{.ID}}/judgments/tests.md`, carry its findings into the
   pull request, and don't start{{end}} the sf-ac-reviewer agent. The build ran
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
   {{.Base}} keeps the verdict current). End the session now, before the review{{if not .Runner}} and
   {{tool "pr"}}{{end}}: the next step is sf-judge-tests, and the ship runs again
   after its pass.
   Otherwise (no judge runs here),
   start the sf-ac-reviewer agent with the item id, and run `/code-review` on
   the branch.
{{if .ReviewRules}}   Whenever you run `/code-review`, give it the review rules {{if .Runner}}under
   `## Review rules for this diff` above{{else}}that `factory brief {{.ID}} --step ship`
   prints under `## Review rules for this diff`{{end}} (matched against the commits
   it reviews), and have it check each: a rule that does not hold is a finding
   like any other.
{{end}}   Whenever you start the sf-ac-reviewer agent or run `/code-review`, hand it
   the findings of the rounds before it on this item (the tests verdict,
   `{{.Items}}/{{.ID}}/judgments/tests.md`, and the build's `## Not checked`
   lines in `{{.Items}}/{{.ID}}/ship-notes.md`, both under `## Earlier rounds`
   above; by hand without `factory`, `git log --first-parent -p` of the
   verdict) and the fix commits since (the `git log` range there), so it builds
   on them rather than starting over (D-079 §6). Tell both not to raise again
   a finding an earlier round left under `## Not checked` with a reason,
   unless a commit since that round changed the file the finding names.
3. Fix what the reviews and the gate found, and run {{if .Runner}}{{cmd "gate"}}{{else}}{{tool "gate"}}{{end}} again after
   any fix. A gate that exits the code the adapter names
   `gate_owner_exit` is no red gate to fix: the owner reads the check files
   the branch changes, and `pr` opens a draft the factory does not merge.
   Never edit a check file, or anything else, to change which exit the gate
   gives.{{if not .Runner}} The hand-off holds only while the gate's record is the
   branch's last commit, so run {{tool "gate"}} again after your last commit
   (`ship-notes.md`, `factory done`) and right before {{tool "pr"}}.{{end}} A fix outside `{{.Items}}` sends the branch back to the tests
   judge when one runs here: if the item read `verified` in step 2,
   commit the fix (and `ship-notes.md` with what the review found), don't
   push, and end the session{{if not .Runner}} before {{tool "evidence"}} and {{tool "pr"}}{{end}}.
   `factory state {{.ID}}` then reads `built`, the factory runs sf-judge-tests
   on the item, and the ship step runs again after its pass. Don't write a
   tests verdict yourself. {{if .Runner}}The runner's `pr`{{else}}{{tool "pr"}}{{end}} opens a draft, with the branch's own
   commits the judge never saw under Not checked (never {{.Base}}'s), whenever no passing verdict holds for
   the head it pushes. A finding you leave rather than fix goes, with the
   reason, as a list item under `## Not checked` in
   `{{.Items}}/{{.ID}}/ship-notes.md`, and does not send the branch back;
   only a fix outside `{{.Items}}` does. Every finding line, there and in
   the reviews, carries one severity, `Important`, `Nit` or `Pre-existing`,
   first (D-079); a line with no severity is read as `Important`. The build may have written that file:
   add to it, keeping the build's `## Not checked` lines. List there too each
   earlier round's finding you leave unfixed, with its reason. Don't copy the
   tests verdict's finding lines there: {{if .Runner}}the runner's `pr`{{else}}{{tool "pr"}}{{end}} carries a current passing
   verdict's finding lines under Not checked itself, each with its severity.
   {{if .ObservedTests}}The tests judge is observed here, so file none of its lines.{{else}}File each `Pre-existing` line of the tests verdict as an item of its own{{if .Runner}},
   as `factory file` would, by `sf-item`'s steps in this session (a nested
   `factory file` cannot push here): take its id with {{tool "next-id" "T"}},
   make a worktree of its own outside the item's, write the item with
   {{tool "new" "item" "<NEW>"}}, commit it on `docs/<NEW>-file`, and remove
   the worktree before you end, so the item's worktree is clean for the gate;
   the runner pushes the branch and opens its pull request after the
   session{{else}} with `factory file "<the line>"`, which files it on its own
   `docs/<NEW>-file` branch{{end}}. Name the filed id beside the line under
   `## Not checked` in that file, as `- <the line, as the verdict writes it>; filed as <NEW>`:
   the bullet then stands for the line in the pull request, so keep its text exact;
   a line whose bullet there already names a filed id is not filed again.{{end}} Above that section,
   a short summary, the test plan you ran, and one "Gotchas" line if
   something here would trip the next session. Then read the repository's
   pull request template from the branch's head, the first of
   `.github/pull_request_template.md`, `.github/PULL_REQUEST_TEMPLATE.md`,
   `docs/pull_request_template.md`, `docs/PULL_REQUEST_TEMPLATE.md`,
   `pull_request_template.md` and
   `PULL_REQUEST_TEMPLATE.md` there (`git show HEAD:<path>`), and, when there
   is one, write it into `{{.Items}}/{{.ID}}/ship-notes.md` filled, above
   `## Not checked`: every section it has, under its `## ` heading as the
   template writes it, and its text above the first heading, each comment it asks you to replace replaced,
   each checkbox group answered by the template's own rules (one box ticked
   where it asks for one, a migration or other change the template names as
   high risk ticked so, from what the branch changes against {{.Base}}), and
   a section about checks a person owes after the merge (the template's own,
   or `## Owed checks` when it has none) listing each criterion that changes
   what a user sees (an `AC-n [tried]` criterion is one), or `None` with the
   reason. Carry every `## ` section of the template but those pr writes
   itself into `{{.Items}}/{{.ID}}/ship-notes.md`, including a section that applies only
   to a choice the branch did not make (a high-risk-only section on a
   low-risk change), written as not applying, with the reason and without
   the template's unticked boxes. {{if .Runner}}The runner's `pr`{{else}}{{tool "pr"}}{{end}} puts the notes in the template's place when
   they hold every `## ` heading of it (but the sections it writes itself,
   such as `## Verify` and `## Not checked`, which stay its own); a section
   the notes leave out, when they hold some of its headings, reaches the body
   unfilled, boxes and all, after them, and notes holding none of them leave
   the whole template unfilled before them; Not checked names what is missing
   (D-149, D-154). A template with no `## `
   heading stays as written, so answer its questions in the summary. Commit it.
{{if .Runner}}4. The item's status tells the truth: done needs every criterion not marked
   `[tried]` to be met, and an open `[tried]` criterion ships open (D-085): it
   waits in the person's queue after the merge and never keeps the item from
   `done`. A criterion other than `[tried]` that is not met is fixed in this
   session. {{if eq .MergeBy "owner"}}If it cannot be, don't run {{tool "done"}}, and write the reason
   under `## Not checked` in `{{.Items}}/{{.ID}}/ship-notes.md`. Otherwise run
   {{tool "done"}} (it commits, locally).{{else}}If it cannot be, don't run {{tool "done"}}, don't merge or fast-forward
   the base, and write the reason under `## Not checked` in
   `{{.Items}}/{{.ID}}/ship-notes.md`; the runner's `pr` still opens the pull request, unmerged, with that reason in its body. Say so in your report.
   Otherwise the item is done. Run {{tool "done"}} (it commits, locally) before the runner's `pr` and before
   any merge (`merge: self`). Never merge, or fast-forward the base, while
   `{{.ItemFile}}` on the branch does not read `status: done`: a
   merged branch no longer claims its item, so an item merged `in-progress`
   reads `ready` on {{.Base}} and sends a judge or a second ship onto shipped
   work (BUG-019).{{end}}
5. End the session with everything committed and the worktree clean: the
   runner's `gate` refuses a dirty tree. Then the runner's `pr`
   opens or updates the pull request (a draft while the gate, the smoke or a row
   is not green).{{if eq .MergeBy "self"}} The runner's `merge` merges it only when it
   reads `shipped` with the gate run on the base's tip, is not a draft, merges
   cleanly and its head's `factory/gate` is `success`.{{else}} The owner merges.{{end}}{{else}}4. Run {{tool "evidence"}} and read the table. A `fail` or `none` row is fixed,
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
   `{{.ItemFile}}` on the branch does not read `status: done`: a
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
   it another way: say the pull request is ready and give its URL.{{end}}{{end}}
