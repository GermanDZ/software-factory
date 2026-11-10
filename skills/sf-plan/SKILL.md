---
name: sf-plan
description: Plan one work item before it is built (stages, facts with file:line, owner questions, draft decisions), and claim it. Use when an item is ready and is not a bug or chore, or the owner asks for a plan.
argument-hint: <ID>
model: opus
effort: medium
---

<!-- Generated from steps/plan.md by `go test ./steps -update`. Edit that file, not this one. -->

The item is $0. The repository's adapter, `.claude/factory.yml`, gives
`<items_dir>` (default docs/work-items), `<base>` (default origin/main), `merge`,
and the `commands` named below. If the `factory` command is installed,
`factory brief $0 --step plan` prints this step with all of them filled
in, plus the item, its plan and the decisions it cites, and what to read first:
the adapter's `read_first` for this step, the item's `reads` and, after the plan,
the plan's `## Read first`. Without `factory`, read those lists yourself.

Plan $0.

Claim it: `factory claim $0`. It makes the branch, the worktree and the pushed
claim, or says which branch already claims it and changes nothing. Work in the
worktree it names.

Read the item, every decision and item it cites, the design doc for its area,
and the code it will touch. Look around before deciding: other callers of that
code and the tests that cover it. Check the item's claims against the code; if
the code already differs, say so first.

Write <items_dir>/$0/plan.md with these sections. Start it with
`factory new plan $0`.

- `## Owner questions`: only the calls the owner must make, each with your
  recommendation. Write `None.` when there are none. The questions judge reads
  this section next and keeps for the owner only the cases D-005 lists.
- `## Answers taken`: calls already made, each with its decision id.
- `## Facts`: what the plan rests on, each with file:line.
- `## Stages`: each mergeable on its own, with the AC-n it proves and how its
  test reaches the system.
- `## Decisions to record`: draft text for each new decision. Mark defaults you
  chose "(agent's choice)".
- `## Verification`: the commands and manual checks that show each stage works.
- `## For the build session`: the traps, gotchas and stale docs you found, for
  the build to write where they belong. Write `None.` when there are none.
- `## Read first`: the sections the build, the judges and ship need for this
  item, chosen from the views and gotchas you read, one bullet each as
  `` `path#heading` `` (a whole file as `` `path` ``). Every later step's brief
  copies them in, so name only what this item needs.

A trap found while planning goes into the plan's `## For the build session`
section, not into a doc: the plan branch changes nothing outside <items_dir>.
Any other commit, a revert included, makes the item read building before
anything is built.

Commit it as `docs($0): plan` and push. Don't build: the next session does.

## What good looks like

- Every AC-n of the item lands in exactly one stage, and each stage says how its test will reach the system.
- Each fact cites file:line and was checked against the code, not taken from the item's wording.
- Owner questions are only the calls that change scope, safety or privacy, each with a recommendation; every other call is a default written down as "(agent's choice)".
- No question is silently guessed. A blocking one is asked; a non-blocking default is stated.
- Each stage fits one session and can merge on its own; it names the files it adds or changes and what it deliberately leaves alone.
- A call a later session would reopen has draft decision text.
