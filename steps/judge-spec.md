---
step: judge-spec
skill: sf-judge-spec
description: Judge whether an item's criteria and scope are good enough to plan or build before a session is spent on it, and write the spec verdict with one line per finding. Use when an item is ready or claimed with no plan and no spec verdict holds for its file.
argument_hint: <ID>
model: opus
effort: medium
from: [ready, claimed]
before: [claim]
after: [push]
to: [claimed, unready, needs-owner]
reads: [item, decisions, items, read_first]
source: OpenUP task-spec rubric (open-up-for-ai-agents .claude/rubrics/task-spec-rubric.md), cut to five points; D-005 §1 and §3; T-008's plan
judgment:
  - Every finding names the rubric point it fails and the AC-n or line it is about, with the smallest rewrite that would fix it.
  - No pass for a criterion a test cannot reach from outside, unless only a person can accept it and it is marked `[tried]` with how to try it; nor for one stated as an implementation detail.
  - The verdict is owner only for one of D-005 §3's cases, named; every other doubt is a fail finding or passes.
  - The sha is the item file's blob after the claim commit, so the verdict holds for the item as it is on its branch.
  - Only the claim and the verdict change; the judge never edits the item.
---

Judge whether {{.ID}}, {{.Items}}/{{.ID}}.md, is good enough to plan or build.
You read; you do not rewrite. A fail sends the item to a session that
rewrites it from your findings, so each finding must say what to change.

{{if .Runner}}The runner claimed it before this session: you are in its worktree, on its branch. Work there.{{else}}Claim it first: {{tool "claim"}}. It makes the branch, the worktree and the
pushed claim, or says which branch already claims it and changes nothing. Work
in the worktree it names.{{end}} The claim edits the item's `status:`, which changes
the item file's blob, so judge and hash the item only after the claim is
committed{{if not .Runner}} and pushed{{end}}.

Read the item, the items and decisions it cites, `docs/vision.md`'s scope, and
the code the criteria are about. Then check the item against these five points:

1. **Testable from outside.** Each AC-n is one outcome a test can reach from
   outside (a command's output, a file written, a request answered, a record
   persisted), stated from the user's side, never an implementation detail.
   One exception (D-085): a criterion only a person can accept by trying the
   work (feel, visuals, hardware) passes when it is written `AC-n [tried]
   <how to try it>`; a mark on a criterion a test could reach fails.
2. **One session's worth.** The item fits one session, or a plan can split it
   into stages that each fit one.
3. **Scope in and out.** The item says what it covers and what it leaves out.
4. **No open call.** No call a later session would reopen is left unrecorded:
   it is a decision, or drafted in the item's Notes.
5. **Within the vision.** Nothing in the item contradicts `docs/vision.md`'s
   scope.

Write `verdict: pass` when all five hold and `verdict: fail` when any does
not. Write `verdict: owner` only when the item cannot go on without one of the
cases D-005 §3 keeps for the owner (a change to the vision's scope or a success
measure, money beyond the adapter's budgets, an action that cannot be undone or
reaches outside the repository, safety, privacy or legal exposure, or a
question the owner said to ask; `steps/judge-questions.md` holds the list), and
name the case in the finding. With the owner judge running, an `owner` verdict goes to
`sf-judge-owner`, which passes on to a person only D-054 §2's cases.

Then write the verdict, `{{.Items}}/{{.ID}}/judgments/spec.md`.

The `step_hash`, `release`, `model` and `effort` lines below record the rules, the release and the model this verdict was judged by (T-039): write the values given, never ones of your own; the engine routes on none of them.

```markdown
---
judge: spec
verdict: fail
sha: <the output of git hash-object, below>
step_hash: {{.StepHash}}
release: {{.Release}}
model: {{.Model}}
effort: {{.Effort}}
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2 |
| 2 one session's worth | yes | |

## Findings

- 1 testable from outside, AC-2: <what fails>; <the smallest rewrite>
```

Put the five points in the table, never as bullets: every line of the body that
starts with `- ` or `* ` is read as a finding, and a fail carries them to the
next session as its notes. Set `sha:` to the output of
`git hash-object {{.Items}}/{{.ID}}.md`, run after the claim commit: the
verdict holds for the item as it is, and any later edit to it makes the verdict
stale, so the judge runs again after a rewrite.

Commit only the verdict as `docs({{.ID}}): spec judged`{{if .Runner}}; the runner pushes the branch after the session (you hold no credentials to push).{{else}} and push.{{end}} Don't edit
the item, and change nothing else.
