---
name: sf-merge
description: Merge a judged decision's pull request (docs/D-NNN-judge) under merge self once its checks are green, or say the owner merges it under merge owner. Use when a decision reads judged.
argument-hint: <D-NNN>
model: sonnet
effort: low
---

<!-- Generated from steps/merge.md by `go test ./steps -update`. Edit that file, not this one. -->

The item is $0. The repository's adapter, `.claude/factory.yml`, gives
`<items_dir>` (default docs/work-items), `<base>` (default origin/main), `merge`,
and the `commands` named below. If the `factory` command is installed,
`factory brief $0 --step merge` prints this step with all of them filled
in, plus the item, its plan and the decisions it cites, and what to read first:
the adapter's `read_first` for this step, the item's `reads` and, after the plan,
the plan's `## Read first`. Without `factory`, read those lists yourself.

Don't merge: the owner does. Under `merge: owner`, give the owner the
pull request's URL: `gh pr view docs/$0-judge --json url`.

## What good looks like

- It merges only the decision's own docs/D-NNN-judge pull request, with a merge commit, never another branch.
- It merges only when the pull request is open, not a draft, merges cleanly, and every check it carries is green.
- It changes no file; a conflict, a red check or a changed file outside the decisions directory is reported, not fixed or merged here.
