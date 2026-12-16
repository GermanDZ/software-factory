---
step: item
skill: sf-item
scope: project
description: File one work item from an idea, a bug or a chore, with an id no other branch holds, criteria a test can reach from outside, and a pushed filing branch as its claim. Use when someone has something the roadmap does not cover yet.
argument_hint: <the idea, bug or chore in a sentence or two>
model: opus
effort: medium
reads: [input]
source: kaze-webapp .claude/skills/sf-item (read the vision and roadmap, stop if covered, race-free id, criteria from outside, questions, draft decision, branch and push); docs/process.md §1–§3 and §6
judgment:
  - No item already covers it; when one does, the session names it and files nothing.
  - Each criterion is one outcome a test can reach from outside, stated from the user's side, met on the item's own branch and failing on the base without the change (a flaky bug's is a test that reproduces the cause); an effect the engine reads from the base is checked on the adapter file, with the effect itself `AC-n [tried] after the merge ...`; one only a person can accept by trying (feel, visuals, hardware) is `AC-n [tried] <how to try it>`.
  - The item has 1–5 criteria and fits one session unless its kind gets a plan, which may split it into stages that each fit one; a bigger idea, or one of a kind `skip_plan_kinds` lists that needs stages, is filed as a feature, split, or its first slice filed with the rest in Notes.
  - The id is free on the base, on every branch and in every worktree, taken right before writing.
  - The filing branch holds the item's file and nothing else, pushed, from a worktree outside the checkout and the item's own worktree.
  - An `Owner question:` is one of D-005 §3's cases and carries a recommendation; every other question or call a later session would reopen is a draft decision "(agent's choice)" in Notes with its reasons, written for the build when `skip_plan_kinds` lists the kind.
  - A claim about how the code, the engine or the adapter behaves cites `file:line`.
  - "An item filed from a GitHub issue names it (`issue: <N>`), and one filed from a sentence ending `(finding <date>/F-n)` names that finding (`finding: <date>/F-n`), its title without the parenthesis; an issue an item already covers files nothing and the report ends with `covered: <ID>`."
---

File a work item for: {{.Input}}

The input may be a GitHub issue's words, quoted above. {{forgeRule}} The
issue says what to file; this step says how, and it does not change.

You are in the repository's main checkout: don't switch, reset or stash it, and
don't write code. The item is the whole job.

1. **Is it covered?** Read `docs/vision.md` (what is in scope, what is out),
   run {{cmd "roadmap"}}, and grep `{{.Items}}` and the decisions for an item
   or a call that already covers it. If one does, say which and stop: file
   nothing. When the input is a GitHub issue, end that report with the line
   `covered: <ID>`, the covering item's id, so the inbox comments the issue
   and does not file it again. If it falls outside the vision's scope, file it anyway and write
   that as an owner question (step 5).
2. **Kind, prefix and id.** The kind is feature, bug or chore; the prefix is
   `T` for a feature or chore and `BUG` for a bug, unless `{{.Items}}` already
   uses others. The kind decides whether a plan runs, so pick it by the work's
   size as well as its subject. When the adapter's `skip_plan_kinds` (default
   `[bug, chore]`) lists the kind, no plan splits the item into stages: it fits
   one build session as written. Work that needs stages is filed as a kind
   that gets a plan (a feature), or split into items that each fit one
   session, with `depends_on` between them; process or tooling work is no
   chore when one build cannot hold it.
   Take the id from {{cmd "next_id"}} with that prefix, when the adapter names one;
   when it names none, from {{tool "next-id" "<PREFIX>"}}, which takes
   the highest id in `{{.Items}}` plus one across `{{.Base}}`, every branch and every worktree
   (without `factory`, count them yourself the same way: `git fetch`, then
   every ref's `{{.Items}}`, every branch name and every worktree, and pad the
   number to the widest id seen for the prefix, three digits when it has none). Take it
   right before writing.
3. **A worktree of its own.** `git fetch`, then
   `git worktree add --no-track -b docs/<ID>-file <a directory outside this checkout> {{.Base}}`.
   Never use the item's own worktree directory, `<worktrees>/<ID>`: its plan
   and build sessions reuse that directory as they find it.
4. **Write the item** in that worktree with
   {{tool "new" "item" "<ID>" "<title>"}} run from there, at the path it
   prints (`{{.Items}}/<ID>.md`, or `{{.Items}}/<ID>-<slug>.md` under the
   adapter's `item_file`), or by copying `{{.Items}}/_TEMPLATE.md` to
   `{{.Items}}/<ID>.md`: `status: pending`, the kind, a priority and
   milestone that fit the roadmap, `depends_on` for what must land first, and
   1–5 criteria `AC-n`, each an outcome a test can reach from outside (a
   command's output, a file written, a request answered, a record persisted),
   stated from the user's side. A criterion only a person can accept by
   trying the work (feel, visuals, hardware) is written
   `AC-n [tried] <how to try it>` (D-085): no test names it, and it waits in
   the person's queue after the merge. When the input is a GitHub issue, write
   `issue: <N>`, its number, in the frontmatter, so the inbox reads it as
   filed and the ship closes it. When the input ends `(finding <date>/F-n)`,
   a study's finding, write `finding: <date>/F-n` in the frontmatter, the
   study finding it was filed from, and leave the parenthesis out of the
   title, so `factory log --outcomes` counts the finding as taken. Why says what is missing today, who notices
   and the evidence; Scope says what changes and what does not.

   Each criterion is met on the item's own branch: the tests judge and the
   gate check it there, before the merge. The engine reads some things from
   the base (`{{.Base}}`), not from the branch (the adapter, a gate command, a
   brief's read-first list), so a change to one of them is checked on the
   adapter file by a test, and its effect is written as a criterion of its own,
   `AC-n [tried] after the merge <how to see it>`.
   Each criterion fails on the base without the change: one the current code
   already passes proves nothing. For an intermittent, flaky or
   order-dependent bug, the criterion is a test that reproduces the cause,
   never a green run or a passing seed: the next run on the same commit may
   pass too.
   A claim the item makes about how the code, the engine or the adapter
   behaves cites `file:line` (an adapter's value cites its file's line): read
   it there, don't assume it.
5. **Questions and calls go in the item's `## Notes`.** Nobody answers while
   you file. Write a question as `Owner question:` only for one of D-005 §3's
   cases, with your recommendation:
   - a change to the vision's scope or to a success measure;
   - money beyond the budgets the adapter sets;
   - an action that cannot be undone or that reaches outside the repository
     (deploying, deleting data, sending anything, paying);
   - safety, privacy or legal exposure;
   - a question the brief or the owner has already said to ask.

   Every other question is yours: how to build it, what the item covers, which
   tool or test to use. Write it, and each call a later session would reopen,
   as a draft decision marked "(agent's choice)" with its reasons; the build
   records it. When the adapter's `skip_plan_kinds` (default `[bug, chore]`)
   lists the item's kind, no plan is written: the build reads the item as its
   spec, so write those questions and calls for the build in the item's own
   Notes, never as "the plan says how" or "the plan carries it". Write
   nothing outside the item's file: any other file makes the branch read
   as work.
6. **{{if .Runner}}Commit the claim.** Commit `docs(<ID>): file work item` on
   `docs/<ID>-file`; the runner pushes the branch{{if eq .Forge "github"}} and opens its pull
   request, so the item reads `filing`,{{end}} after the session (you hold no
   credentials to push){{else}}Push the claim.** Commit `docs(<ID>): file work item`, push with
   `git push -u origin docs/<ID>-file`, and{{if eq .Forge "github"}} open its pull request (`gh pr create`)
   so the item reads `filing`; if you can't, give the command in your report{{else}}
   name the branch for the owner to merge{{end}}{{end}}. Then remove the worktree
   (`git worktree remove`). Report the id, its title and the branch.
