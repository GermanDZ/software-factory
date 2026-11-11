---
step: ship
skill: sf-ship
description: Ship a built branch through the factory's tools (gate, evidence, pr), with an independent acceptance review and the fixes in between. Use when every criterion of the item's stage is named by a test, or the owner asks to ship.
argument_hint: <ID>
model: sonnet
effort: medium
from: [built, verified]
to: [shipped, done]
back: [built]
reads: [item, plan, read_first, missing]
source: kaze-webapp .claude/skills/sf-ship (2026-11-07); OpenUP Integrate and Create Build (practice-technical/continuous_integration)
judgment:
  - The gate ran after the base's merge, at the sha being shipped, and its record says so; a red gate is fixed, not shipped.
  - Every row of the evidence table is pass, or is fixed, or is listed under Not checked with the reason.
  - The reviewer ran only when no tests judge runs here; a current verdict's findings are in the pull request, and a head the judge has not seen went back to the judge before factory pr.
  - The reviewer's findings are fixed, or listed with the reason they were left; none is dropped.
  - The pull request says what it did not check.
  - "The item's status tells the truth: done only when every criterion is met."
---

Ship {{.ID}}'s branch, from its worktree. The tools do the mechanics; you
review, fix and decide.

1. Run {{tool "gate"}}. It merges the base into the branch, runs {{cmd "gate"}}
   there and commits the result to `{{.Items}}/{{.ID}}/gate.md`. It also runs
   the smoke command after the gate, when the adapter names one ({{cmd "smoke"}}) and records it in gate.md's Smoke section; a
   failing smoke is fixed, or listed under Not checked with the reason; it does
   not stop {{tool "pr"}}. On a merge
   conflict it stops: merge {{.Base}} by hand (regenerate generated files
   rather than hand-merging them), commit, and run it again.
2. Review the branch. After the gate, run `factory state {{.ID}}`.
   If it reads `verified`, the tests judge's verdict holds for this head:
   read `{{.Items}}/{{.ID}}/judgments/tests.md`, carry its findings into the
   pull request, and don't start the sf-ac-reviewer agent.
   If it reads `built` and its notes name the tests verdict (stale, or none
   at the head), the tests judge runs here and has not seen this head's own
   code: a commit since its verdict, or how a conflict with {{.Base}} was
   resolved, changed something outside `{{.Items}}` (a clean merge of
   {{.Base}} keeps the verdict current). End the session now, before the review and
   {{tool "pr"}}: the next step is sf-judge-tests, and the ship runs again
   after its pass.
   Otherwise (no judge runs here),
   start the sf-ac-reviewer agent with the item id.
   Either way, run `/code-review`.
3. Fix what the reviews and the gate found, and run {{tool "gate"}} again after
   any fix. A fix outside `{{.Items}}` sends the branch back to the tests
   judge when one runs here: if the item read `verified` in step 2,
   commit the fix (and `ship-notes.md` with what the review found), don't
   push, and end the session before {{tool "evidence"}} and {{tool "pr"}}.
   `factory state {{.ID}}` then reads `built`, the factory runs sf-judge-tests
   on the item, and the ship step runs again after its pass. Don't write a
   tests verdict yourself. {{tool "pr"}} opens a draft, with the branch's own
   commits the judge never saw under Not checked (never {{.Base}}'s),
   whenever no passing verdict holds for the head it pushes. What you leave, list with the reason in
   `{{.Items}}/{{.ID}}/ship-notes.md` under `## Not checked`; above it, a short
   summary, the test plan you ran, and one "Gotchas" line if something here
   would trip the next session. Commit it.
4. Run {{tool "evidence"}} and read the table. A `fail` or `none` row is fixed,
   or goes under Not checked.
5. If the item is finished, run {{tool "done"}}.
6. Run {{tool "pr"}}.{{if eq .Forge "none"}} With no forge it commits the body to
   `{{.Items}}/{{.ID}}/shipped.md` and pushes the branch.
7. {{merge}}{{else}} It pushes the branch and opens or updates the pull request
   with the evidence table, the gate record, the smoke result and Not checked.
   It opens a draft while the gate, the smoke or a row is not green: then the
   item is not ready; say so.
7. {{merge}} If Claude Code's permission check refuses the merge, don't retry
   it another way: say the pull request is ready and give its URL.{{end}}
