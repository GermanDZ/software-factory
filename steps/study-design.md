---
step: study-design
skill: sf-study-design
scope: project
description: Write the product's personas and journeys, each journey with the expectations a study will hold the product to, from the product definition alone and never from the code, on a dated branch the owner merges. Use before a study, when the product directory is empty or the definition has changed.
model: opus
effort: high
source: T-078; D-140 §2, §5 (expectations come from the definition, before any walk, from a session that has not read the code); D-141 §2, §3 (the formats); D-019 §4 (a holdout's author reads no generated repository)
judgment:
  - Each persona is a stakeholder the product definition names, with what they know and what they do not know.
  - Each journey is one task a persona came to do, stated in their words, with no command, path or click.
  - Each journey has one to five expectations, each a single thing an outsider can observe, `[outcome]` when the product's data can show it and `[experience]` when only the walk's record can.
  - The set covers every capability the definition lists before it covers one twice.
  - A run on a directory that already holds journeys keeps their ids, adds journeys for what the definition gained, and names each expectation it changed.
  - Nothing was learned from the code, the tests or the architecture docs; where the definition is silent, the report says so.
  - Nothing reaches the base but by the owner's merge.
---

Design a study of this repository's product: write its personas and its
journeys, each journey with the expectations a study will hold the product to.

You are in the repository's main checkout: don't switch, reset or stash it,
and don't write code. The persona and journey files are the whole job.

1. **Read the definition, and only the definition.** Read what `## Read first`
   names: the product definition. Read the personas and journeys the base
   already holds, listed below under `## The product directory`. Do not open
   the code, the tests, `docs/architecture/`, the design doc, the work items or
   the decisions: an expectation says what the product promises, not what the
   code does, and one written after reading the code expects what the code
   does and finds nothing. Where the definition is silent on something, say so
   in your report; never look it up in the code.
2. **A worktree of its own.** `<date>` is the date `factory study-design` names
   below, else today's local date, `YYYY-MM-DD`. `git fetch`, then
   `git worktree add --no-track -B docs/study-design-<date> <a directory outside this checkout> <start>`,
   where `<start>` is `origin/docs/study-design-<date>` when that branch
   exists and `{{.Base}}` otherwise. Never use an item's worktree directory.
3. **Personas.** One file per stakeholder the definition names, at
   `<dir>/personas/<slug>.md`, `<dir>` the product directory named below and
   `<slug>` lower-case words joined by `-`:

   ```markdown
   ---
   id: <slug, the file's name>
   name: <a short name>
   ---

   Who they are, what they want from the product, what they know and what
   they do not, the words they use, and how long they keep trying before they
   give up.
   ```

4. **Journeys.** One file per task a persona came to do, at
   `<dir>/journeys/J-<n>.md`, numbered from 1 with no two journeys sharing a
   number (`J-1` and `J-01` are one):

   ```markdown
   ---
   id: J-<n>
   title: <the task, in a line>
   personas: [<slug>, …]
   seed: <the name of the state the product starts in, e.g. empty>
   expectations:
     - "E-1 [outcome] <one thing the product's data shows after the task>"
     - "E-2 [experience] <one thing the walk's record shows the persona met>"
   ---

   The task in the persona's words: what they came to do and why. No command,
   path, flag, button or click: the walker finds those, or fails to.
   ```

   One to five expectations per journey, each a single thing an outsider can
   observe, numbered `E-1`, `E-2`, … with no number twice. `[outcome]` when
   the product's data can show it, `[experience]` when only the record of the
   walk can. Each persona a journey names has its file. Cover every capability
   the definition lists before you cover one twice. A file whose name starts
   with `_` is skipped by every reader: use none.
5. **A directory that already holds some.** Keep every id. Revise a journey
   only where the definition changed; add journeys for what it gained. List in
   your report each expectation you changed, with its journey, since a
   changed expectation is not compared with the last study's.
6. **Check.** `factory journeys` reads only the base, so it cannot see your
   branch; read your files once more against the formats above. The runner
   reads them on the branch after you end, and a fault there leaves the run
   stuck.
7. **{{if .Runner}}Commit.** Commit only the files under `<dir>/personas/` and
   `<dir>/journeys/` as `docs(study-design): <date>` on
   `docs/study-design-<date>`; the runner pushes the branch{{if eq .Forge "github"}}
   and opens its pull request{{end}} after the session (you hold no credentials
   to push). Nothing reaches `{{.Base}}`: the owner merges.{{else}}Push.** Commit only the files under `<dir>/personas/` and
   `<dir>/journeys/` as `docs(study-design): <date>`, push with
   `git push -u origin docs/study-design-<date>`, and{{if eq .Forge "github"}} open its pull
   request (`gh pr create`) if it has none; if you can't, give the command in
   your report{{else}} name the branch for the owner to merge{{end}}. Never push
   to `{{.Base}}`: the owner merges.{{end}} Then remove the worktree
   (`git worktree remove`). Report the files you wrote, the expectations you
   changed, and where the definition was silent.
