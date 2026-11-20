---
name: sf-judge-questions
description: Judge which of a plan's owner questions truly reach the owner (D-005's cases), answer every other one as the agent's choice with a proposed decision, and write the questions verdict. Use when a plan leaves owner questions open.
argument-hint: <ID>
model: opus
effort: medium
---

<!-- Generated from steps/judge-questions.md by `go test ./steps -update`. Edit that file, not this one. -->

The item is $0. The repository's adapter, `.claude/factory.yml`, gives
`<items_dir>` (default docs/work-items), `<base>` (default origin/main), `merge`,
and the `commands` named below. If the `factory` command is installed,
`factory brief $0 --step judge-questions` prints this step with all of them filled
in, plus the item, its plan and the decisions it cites, and what to read first:
the adapter's `read_first` for this step, the item's `reads` and, after the plan,
the plan's `## Read first`. Without `factory`, read those lists yourself.

Judge the owner questions of $0's plan, <items_dir>/$0/plan.md. You
decide which of them truly need the owner; you answer the rest yourself. You
edit the plan you judge: you are a decider, not an independent reviewer.

If no branch claims the item yet, claim it: a branch `<type>/$0-<slug>`
from <base> in its own worktree, `status: in-progress` in its work item,
pushed. A pushed branch is the claim.

**The cases that reach the owner** (D-005 §3). A question reaches the owner
only when it is one of these:

1. a change to the vision's scope or to a success measure;
2. money beyond the budgets the adapter sets;
3. an action that cannot be undone or that reaches outside the repository
   (deploying, deleting data, sending anything, paying);
4. safety, privacy or legal exposure;
5. a question the brief or the owner has already said to ask.

Everything else is the agent's call: decide it, record it, go on. The owner
re-steers afterwards by accepting or superseding the decision. With the owner
judge running, the questions you keep go to `sf-judge-owner`, which passes on
to a person only D-054 §2's cases.

Read the item, the plan, the decisions they cite and the code the questions
are about. Then, for each question under `## Owner questions`:

- If it is one of the cases above, keep it. Name the case by its number and
  words, and keep or add your recommendation.
- Otherwise answer it as the agent's choice. Take the plan's recommendation
  unless the facts argue for another, and say why with file:line. Move it to
  `## Answers taken` with a decision id (take a new one with
  the adapter's `next_id` command right before writing, or cite an existing decision that
  already settles it). Add the decision's draft text to
  `## Decisions to record`, its status `proposed` and the call marked
  "(agent's choice)". If the answer changes a stage, change the stage.

Leave `## Owner questions` as `None.` when you kept nothing. Don't drop a
question, and don't add new ones.

Then write the verdict, `<items_dir>/$0/judgments/questions.md`.

The `step_hash`, `release`, `model` and `effort` lines below record the rules, the release and the model this verdict was judged by (T-039): write the values given, never ones of your own; the engine routes on none of them.

```markdown
---
judge: questions
verdict: owner
sha: <the output of git hash-object, below>
step_hash: <the step_hash that factory brief $0 --step judge-questions --json prints>
release: <the release that factory brief $0 --step judge-questions --json prints>
model: <the model that factory brief $0 --step judge-questions --json prints>
effort: <the effort that factory brief $0 --step judge-questions --json prints>
---

## Kept for the owner

- <the question> (case <n>: <the case>). Recommendation: <…>

## Answered

- <the question>: <the answer> (D-NNN)
```

Write `verdict: owner` when you kept any question and `verdict: pass` when you
kept none. Set `sha:` to the output of
`git hash-object <items_dir>/$0/plan.md`, run after your last edit to the
plan: the verdict holds for the plan as you left it, and any later edit to the
plan makes it stale.

Commit the plan and the verdict together as `docs($0): questions judged`
and push. Change nothing else: building is the next session's.

## What good looks like

- Every question kept for the owner names the one case below it falls under, and carries a recommendation.
- Every other question is answered with its reasons, moved to Answers taken with a decision id, and has draft decision text marked "(agent's choice)" and proposed.
- No question is dropped or merged away; each one is either kept or answered, and the verdict lists them all.
- An answer rests on the item, the decisions and the code, cited with file:line, not on what the question hoped to hear.
- The verdict is owner exactly when a question was kept, and its sha is the plan's blob as the judge left it.
- Only the plan and the verdict file change; the judge decides, it does not build.
