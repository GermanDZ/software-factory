---
step: revise-item
skill: sf-revise-item
description: Rewrite an existing work item's criteria, scope and notes from the spec judge's findings, or from a build's stop, so the judge can pass it. Use when an item is unready because the spec judge failed it, or a build stopped on it.
argument_hint: <ID>
model: sonnet
effort: medium
from: [unready]
before: [claim]
after: [push]
to: [ready, claimed, planned, building, built, verified, refuted, shipped, commented, conflicted, blocked]
reads: [item, decisions, items, read_first]
source: kaze-webapp .claude/skills/sf-item, its criteria section (2026-11-07); steps/item.md (T-003) and D-035 §4 for questions and draft decisions in the item's Notes; D-005 §5; T-008's plan
judgment:
  - Every finding is answered, by a rewrite or by a line in the item's Notes saying why it stands.
  - Each criterion is one outcome a test can reach from outside, stated from the user's side.
  - The scope is not widened beyond the item's Why.
  - Nothing outside the item file changes; the verdict is left for the judge, and the decisions directory is not touched.
  - No new owner question unless it is one of D-005 §3's cases, written with a recommendation.
---

The spec judge failed {{.ID}}, or a build stopped on it. Rewrite the item,
{{.Items}}/{{.ID}}.md, from the findings, so the judge can pass it.

{{if .Runner}}The runner claimed it before this session: you are in its worktree, on its branch. Work there.{{else}}If no branch claims the item, claim it: {{tool "claim"}}. It makes the branch,
the worktree and the pushed claim, or says which branch already claims it and
changes nothing. Work in the worktree it names.{{end}}

Read the verdict, {{.Items}}/{{.ID}}/judgments/spec.md, and the findings in the
notes above. When {{.Items}}/{{.ID}}/stop.md is there and the notes say the
build stopped, read it too: a build found that the item's criteria or scope do
not match the code, and wrote what it found with `file:line`, why it stopped
and the rewrite it recommends. Answer each of its findings as you answer a spec
verdict's, by a rewrite or a line in the item's Notes. Then rewrite only the
item file:

- its `acceptance` criteria, its scope and its notes; keep its id and
  milestone;
- a fail under the spec judge's point 2, "One session's worth", for a kind the
  adapter's `skip_plan_kinds` (default `[bug, chore]`) lists is fixed by
  changing the kind to one that gets a plan (a feature), so a plan can split
  it into stages, or by narrowing the item to a first slice that fits one
  session, with the rest in Notes as later items a later item session files;
- each criterion one outcome a test can reach from outside (a command's output,
  a file written, a request answered, a record persisted), from the user's
  side;
- every finding answered by the rewrite, or by a line in the item's Notes that
  says why it stands;
- the scope no wider than the item's Why: a bigger idea goes in Notes as a
  later item.

A call a later session would reopen goes in the item's Notes as draft decision
text marked "(agent's choice)": for the build when the adapter's
`skip_plan_kinds` lists the item's kind, since no plan runs for it, and for
the plan to record otherwise. A question that only
the owner can answer (D-005 §3) goes there as `Owner question:` with a
recommendation. Write nothing into the decisions directory.

Commit the item alone as `docs({{.ID}}): criteria revised`{{if .Runner}}; the runner pushes the branch after the session (you hold no credentials to push).{{else}} and push.{{end}} Leave the
verdict where it is: the edit makes it stale, and the spec judge runs again.
Leave `stop.md` where it is too: the edit makes it stale, and the item reads
what it read before the build stopped.
