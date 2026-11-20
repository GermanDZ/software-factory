---
step: retro
skill: sf-retro
scope: project
description: Read the run log and the outcomes of shipped items, find what the steps, judges and tools got wrong or no longer earn, and file each finding as an item, write it as a gotcha, or say why neither, in a dated retrospective file on its own branch. Use when there are sessions in the run log nobody has read.
model: opus
effort: medium
source: T-026; D-029 §5 (the retrospective is a step; harness parts expire); docs/landscape.md third read (an auditor reads its automations' logs); D-050
judgment:
  - Every step that was retried or stuck has a cause named, the step's text, a tool or the item, read from its row and, where the row is not enough, its transcript.
  - Every item reworked after the merge is named, with whether the tests judge had passed it, and what the judge missed.
  - Every pull request that took commits after it opened is named, with what the owner asked for.
  - What cost most per item is named, with why, from the rows and not from a guess.
  - A judge, a retry or a tool that no row of the log justifies any more is a finding.
  - Each finding ends as an item filed (its id), a gotcha written, or a written reason for neither; "nothing to file, because …" is a finding.
  - A miss seen in two items and visible from a diff is filed as a review rule with its trigger paths and its items; a rule that matched no diff or that no finding cited is filed to prune.
  - Nothing changes a step, a rubric or engine code here; that is the filed item's work, and nothing is pushed to the base.
---

Hold a retrospective of this repository's sessions.

You are in the repository's main checkout: don't switch, reset or stash it,
and don't write code. The retrospective file is the whole job.

1. **Read the reports.** The output of `factory log` (every item's steps,
   attempts, retries, sessions the API refused, cost and tokens; a refused
   session, a rate limit or a blocked login, counts under REFUSED and in no
   step or retry, so it says nothing about the step's text: D-051) and of `factory log --outcomes`
   (merged as opened, reworked, whether the tests judge had passed) is below
   when `factory retro` started you; if it is not below, run both yourself.
   A line before a report says when it is empty: then say so in the file and
   work from the other. Where a row needs more than its numbers (a retry, a
   stuck step, a cost far above the rest), read that session's prompt and
   output under `$(git rev-parse --git-common-dir)/factory/sessions/`: each
   is `<time>-<item>-<step>.json` with its prompt beside it as
   `<same name>.prompt.md`, `<time>` being when the session ended, not the
   row's start (`-` items are `file`, `retro` or `inception`).
2. **Find.** Ask of the rows, one by one, the questions under "What good
   looks like" below. A finding names the rows it comes from (item, step,
   attempt) and what they show.
3. **A worktree of its own.** `<date>` is the date `factory retro` names below, else today's local date, `YYYY-MM-DD`.
   `git fetch`, then
   `git worktree add --no-track -B docs/retro-<date> <a directory outside this checkout> <start>`,
   where `<start>` is `origin/docs/retro-<date>` when that branch exists and
   `{{.Base}}` otherwise. Never use an item's worktree directory.
4. **File what needs work.** For each finding that needs a change to a step,
   a rubric, a test or the engine, run `factory file "<sentence>"` from the
   main checkout, one sentence per finding, at most five per run. Note the id
   it prints. List the rest in the file as not filed, with the sentence a
   later run or a person can file. Without `factory`, list them all that way.
   A miss, an item reworked after the tests judge passed it, seen in at least
   two items and visible from a diff, is filed with `factory file "<sentence>"`
   as a new review rule for {{if .Review}}`{{.Review}}`{{else}}the file the adapter's `review:` names{{end}}: the
   sentence names the paths that would trigger it and the items it came from.
   A rule whose trigger matched no diff in the span read, or that no finding
   cited, is a finding to prune it, filed the same way.
5. **Write gotchas** a later session would fall into into `docs/gotchas.md`
   in the retro worktree, under the section they belong to.
6. **Write the file** `docs/retros/<date>.md` in the retro worktree, or
   `<date>-2.md`, `<date>-3.md`, … when that name is already on the branch.
   It names the rows it read (how many items, steps and sessions, and the
   time they span), and for each finding: what the rows show, and the item id
   filed, the gotcha written, or why neither.
7. **{{if .Runner}}Commit.** Commit only the file and `docs/gotchas.md` as
   `docs(retro): <date>` on `docs/retro-<date>`; the runner pushes the branch{{if eq .Forge "github"}}
   and opens its pull request{{end}} after the session (you hold no credentials
   to push). Nothing reaches `{{.Base}}`: the owner merges.{{else}}Push.** Commit only the file and `docs/gotchas.md` as
   `docs(retro): <date>`, push with `git push -u origin docs/retro-<date>`,
   and{{if eq .Forge "github"}} open its pull request (`gh pr create`) if it has none; if you
   can't, give the command in your report{{else}} name the branch for the owner to
   merge{{end}}. Never push to `{{.Base}}`: the owner merges.{{end}} Then remove the
   worktree (`git worktree remove`). Report the file's path and the findings.
