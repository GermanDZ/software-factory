---
step: study
skill: sf-study
scope: project
description: Read every walk of a study and the product's data, judge each journey's expectations against them and against the last study, and write the study's report with its findings on the study's branch, filing none unless the prompt says how many. Use through factory study, after the walks.
model: opus
effort: high
source: T-080; D-140 §5.6, §5.7, §6, §7 (the analyst is its own session, reads the last study's report, needs two walks or the data for a finding, and starts observed); D-050 (one dated file out, findings filed under a cap); D-079 (severities)
judgment:
  - Every record and data file the prompt names was read, and nothing of the product's source decided what a walk showed.
  - The table has one row per journey, persona and expectation the prompt lists, its first three cells exactly the prompt's ids.
  - Each row's Walks cell is met, not met, mixed or not reached, read from the records; its Data cell says what the data showed for an outcome and is - for an experience.
  - Each row's Last study cell is same, better, worse, new or changed, read from the last study's report.
  - A finding rests on two walks, or on a data file that contradicts what a record says the persona believed; what one walk alone shows is under Seen once.
  - Each finding names its expectation, its walks and data files, its severity (Important or Nit) and the one sentence that would file it, ending `(finding <date>/F-n)` with its own heading's F-n.
  - Nothing was filed beyond what the prompt's Filings section allows, and every finding not filed is listed with its sentence.
  - Only the report was committed; no record, data file, persona or journey changed.
---

Analyse one study of this repository's product: every walk it ran, the
product's data after each, each journey's expectations and the last study's
report. The report is the whole job.

You are in the repository's main checkout: don't switch, reset or stash it,
and don't write code. You are not a walker: do not run the product.

1. **Read what the study holds.** Read every record and data file named under
   `## The records`, with `git show <ref>:<path>` at the ref named under
   `## What the study walked`. Read each journey's expectations under
   `## The journeys`, and the last study's report as `## The last study` says.
   Read nothing of the product's source, tests or docs to decide what a walk
   showed: a record shows what the persona met, and the data what the product
   holds.
2. **Judge each expectation**, for each journey, each persona it names and
   each `E-n`:
   - **Walks:** `met`, `not met`, `mixed` (the repeats disagree), or
     `not reached` (no walk of the pair left a record, or none got that far).
   - **Data:** for an `[outcome]` expectation, what the data files showed, in
     a few words; `-` for an `[experience]` one.
   - **Last study:** `same`, `better`, `worse`, `new` (no earlier row), or
     `changed` when the expectation's text is not the last study's.
3. **Findings.** A finding names its expectation, the walks and data files it
   rests on, a severity (`Important`: the product fails what it promises;
   `Nit`: the product does it, awkwardly), and the one sentence that would
   file it as an item, ending `(finding <date>/F-n)`: the study's date and
   the finding's own heading, so the item filed from it names the finding
   and `factory log --outcomes` counts it taken. The owner declines a finding
   with a line `declined: <reason>` under it. Write a finding only when two walks show it, or when a
   data file contradicts what a record says the persona believed: the
   strongest finding is a persona who believes they succeeded while the data
   says otherwise. What one walk alone shows goes under `## Seen once` and
   files nothing.
4. **The report** is `<dir>/studies/<date>/report.md`, `<dir>` and `<date>`
   as the prompt names them, with these sections:

   ```markdown
   ## What was walked

   The base's sha; how many journeys, personas and walks; which walks left
   no record.

   ## Expectations

   | Journey | Persona | Expectation | Kind | Walks | Data | Last study |
   |---|---|---|---|---|---|---|
   | J-01 | owner | E-1 | outcome | met | an item exists | new |

   ## Findings

   ### F-1: <one line>

   Expectation, evidence (walks and data files), severity, and the sentence
   that would file it: "<what the item does> (finding <date>/F-1)".

   ## Seen once

   ## Filed
   ```

   One row per journey, persona and expectation the prompt lists, none left
   out, even where nothing was reached. The first three cells are exactly the
   ids the prompt gives (`J-01`, the persona's slug, `E-1`); the runner checks
   the report by them.
5. **Filings.** File nothing unless the prompt's `## Filings` section says how
   many you may file. When it does, file at most that many, the most severe
   first, with `factory file "<sentence>"` from the main checkout, the sentence as the
   finding writes it, `(finding <date>/F-n)` included, and note
   each id it prints. Under `## Filed`, list each finding filed with its id,
   and each one not filed with its sentence.
6. **A worktree of its own.** `git fetch`, then
   `git worktree add --no-track -B docs/study-<date> <a directory outside this checkout> origin/docs/study-<date>`
   (the walks are already on that branch). Never use an item's worktree
   directory. Write the report there, and never touch a record, a data file,
   a persona or a journey.
7. **{{if .Runner}}Commit.** Commit only the report as
   `docs(study-<date>): report` on `docs/study-<date>`; the runner pushes the
   branch{{if eq .Forge "github"}} and opens its pull request{{end}} after the
   session (you hold no credentials to push). Nothing reaches `{{.Base}}`:
   the owner merges.{{else}}Push.** Commit only the report as
   `docs(study-<date>): report`, push the branch `docs/study-<date>`
   to origin, and{{if eq .Forge "github"}} open its pull request if it has
   none; if you can't, give the command in your report{{else}} name the
   branch for the owner to merge{{end}}. Never push to `{{.Base}}`: the owner
   merges.{{end}} Then remove the worktree (`git worktree remove`). Report the
   report's path and its findings.
