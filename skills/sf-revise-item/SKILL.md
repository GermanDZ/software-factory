---
name: sf-revise-item
description: Rewrite an existing work item's criteria, scope and notes from the spec judge's findings, or from a build's stop, so the judge can pass it. Use when an item is unready because the spec judge failed it, or a build stopped on it.
argument-hint: <ID>
model: sonnet
effort: medium
---

<!-- Generated from steps/revise-item.md by `go test ./steps -update`. Edit that file, not this one. -->

The item is $0. The repository's adapter, `.claude/factory.yml`, gives
`<items_dir>` (default docs/work-items), `<base>` (default origin/main), `merge`,
and the `commands` named below. If the `factory` command is installed,
`factory brief $0 --step revise-item` prints this step with all of them filled
in, plus the item, its plan and the decisions it cites, and what to read first:
the adapter's `read_first` for this step, the item's `reads` and, after the plan,
the plan's `## Read first`. Without `factory`, read those lists yourself.

The spec judge failed $0, or a build stopped on it. Rewrite the item,
<items_dir>/$0[-<slug>].md, from the findings, so the judge can pass it.

If no branch claims the item, claim it: `factory claim $0`. It makes the branch,
the worktree and the pushed claim, or says which branch already claims it and
changes nothing. Work in the worktree it names.

Read the verdict, <items_dir>/$0/judgments/spec.md, and the findings in the
notes above. When <items_dir>/$0/stop.md is there and the notes say the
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

Commit the item alone as `docs($0): criteria revised` and push. Leave the
verdict where it is: the edit makes it stale, and the spec judge runs again.
Leave `stop.md` where it is too: the edit makes it stale, and the item reads
what it read before the build stopped.

## What good looks like

- Every finding is answered, by a rewrite or by a line in the item's Notes saying why it stands.
- Each criterion is one outcome a test can reach from outside, stated from the user's side.
- The scope is not widened beyond the item's Why.
- Nothing outside the item file changes; the verdict is left for the judge, and the decisions directory is not touched.
- No new owner question unless it is one of D-005 §3's cases, written with a recommendation.
