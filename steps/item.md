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
  - Each criterion is one outcome a test can reach from outside, stated from the user's side; one only a person can accept by trying (feel, visuals, hardware) is `AC-n [tried] <how to try it>`.
  - The item has 1–5 criteria and fits one session; a bigger idea is split, or its first slice filed with the rest in Notes.
  - The id is free on the base, on every branch and in every worktree, taken right before writing.
  - The filing branch holds the item's file and nothing else, pushed, from a worktree outside the checkout and the item's own worktree.
  - Each scope, safety or privacy question is written in Notes with a recommendation, never guessed and never asked of someone who is not there.
  - A call a later session would reopen is drafted in Notes with its reasons, for the item's plan to record.
  - "An item filed from a GitHub issue names it (`issue: <N>`); an issue an item already covers files nothing and the report ends with `covered: <ID>`."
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
   uses others.
   Take the id from {{cmd "next_id"}} with that prefix, when the adapter names one;
   when it names none, from {{tool "next-id" "<PREFIX>"}}, which takes
   the highest id in `{{.Items}}` plus one across `{{.Base}}`, every branch and every worktree
   (without `factory`, count them yourself the same way: `git fetch`, then
   every ref's `{{.Items}}`, every branch name and every worktree). Take it
   right before writing.
3. **A worktree of its own.** `git fetch`, then
   `git worktree add --no-track -b docs/<ID>-file <a directory outside this checkout> {{.Base}}`.
   Never use the item's own worktree directory, `<worktrees>/<ID>`: its plan
   and build sessions reuse that directory as they find it.
4. **Write the item** as `{{.Items}}/<ID>.md` in that worktree, with
   {{tool "new" "item" "<ID>" "<title>"}} run from there, or by copying
   `{{.Items}}/_TEMPLATE.md`: `status: pending`, the kind, a priority and
   milestone that fit the roadmap, `depends_on` for what must land first, and
   1–5 criteria `AC-n`, each an outcome a test can reach from outside (a
   command's output, a file written, a request answered, a record persisted),
   stated from the user's side. A criterion only a person can accept by
   trying the work (feel, visuals, hardware) is written
   `AC-n [tried] <how to try it>` (D-085): no test names it, and it waits in
   the person's queue after the merge. When the input is a GitHub issue, write
   `issue: <N>`, its number, in the frontmatter, so the inbox reads it as
   filed and the ship closes it. Why says what is missing today, who notices
   and the evidence; Scope says what changes and what does not.
5. **Questions and calls go in the item's `## Notes`.** Nobody answers while
   you file. Write each question about scope, safety or privacy as
   `Owner question:` with your recommendation; the item's plan carries it to
   the questions judge. Write each call a later session would reopen as draft
   decision text, marked "(agent's choice)"; the build records it. Write
   nothing outside `{{.Items}}/<ID>.md`: any other file makes the branch read
   as work.
6. **{{if .Runner}}Commit the claim.** Commit `docs(<ID>): file work item` on
   `docs/<ID>-file`; the runner pushes the branch{{if eq .Forge "github"}} and opens its pull
   request, so the item reads `filing`,{{end}} after the session (you hold no
   credentials to push){{else}}Push the claim.** Commit `docs(<ID>): file work item`, push with
   `git push -u origin docs/<ID>-file`, and{{if eq .Forge "github"}} open its pull request (`gh pr create`)
   so the item reads `filing`; if you can't, give the command in your report{{else}}
   name the branch for the owner to merge{{end}}{{end}}. Then remove the worktree
   (`git worktree remove`). Report the id, its title and the branch.
