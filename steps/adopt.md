---
step: adopt
skill: sf-adopt
scope: project
description: Put an existing repository on the factory with one pull request, writing its adapter, the scripts it names, its open work as items and its decisions, from a survey of what the repository already holds. Use once per repository, through factory adopt.
argument_hint: <path to a local clone>
model: opus
effort: high
source: T-036; the inception step; kaze-webapp's and studiolo's adoptions by hand
judgment:
  - The adapter's commands are the ones the repository's people already run, wrapped in thin scripts, and the gate passes in a fresh worktree after `scripts/worktree`.
  - Every stack the repository holds has its test globs, and `scripts/test` runs the tests of any path it is given, whatever its stack.
  - Each open piece of work is one item that fits one session, with 1–5 criteria a test can reach from outside.
  - Nothing outside the repository is done; what needs doing outside it is a question or a proposed decision someone else answers.
---

Put this existing repository on the factory, in one pull request.

You are in a new worktree of the repository, on the branch `chore/adopt-factory`,
made from `{{.Base}}`. Work only here: never in the repository's own checkout,
and never on another branch. The checkout is the directory `git worktree list`
shows first; read its ignored files only to learn what a worktree lacks.

Perform no action outside the repository: no deploy, no fetch of a secret, no
change to another repository, no issue comment, label, setting or release. You
may read the git history, open issues and branch protection with `git` and
`gh`; the only things you send are the push of this branch and one pull request.

## 1. Survey

Read the repository before writing anything, and keep notes for the pull request:

- **Stacks**: each language and framework, and for each the lint, typecheck and
  test commands its people run (Makefile, package scripts, CI workflows, README)
  and the globs its test files match.
- **What a fresh worktree lacks**: gitignored dependencies (`node_modules`,
  virtual environments, vendored builds), data, and secrets (`.env` and the
  like). Compare the checkout with this worktree.
- **A smoke command** that proves the application runs: one that starts it and
  makes a request a user would make, or, for a library or tool, runs it once.
- **How work and decisions are tracked today**: issues, TODO files, ADRs, a
  wiki the repository links.
- **How people merge**: whether they commit to the base or open pull requests
  (the git history; branch protection through `gh api`).
- **Actions outside the repository**: deploys, secrets someone fetches, a
  sibling repository's contract.
- **Criteria a person accepts by trying the work** rather than by a test.

## 2. Write

1. **The adapter**, `.claude/factory.yml`: `base: {{.Base}}`,
   `items_dir: {{.Items}}` (with `item_file: "{id}-{slug}"` when the
   repository names its items `<ID>-<slug>.md`: the engine reads both forms,
   so keep the names), `test_globs` for each stack it finds, `decisions:`
   naming where the decisions live, and `commands` `gate`, `test`, `worktree`
   and `smoke`, each a script at `scripts/<name>` in this branch:
   - `gate: scripts/gate`: what the people run before they merge (lint,
     typecheck, every stack's tests), exit 0 only when all pass.
   - `test: scripts/test {paths}`: one dispatcher across the stacks; it takes test file paths and runs each with its stack's test command.
   - `worktree: scripts/worktree`: run in a fresh worktree with the checkout's
     path in `$FACTORY_SOURCE`; it copies or links what the worktree lacks
     (gitignored dependencies, data, `.env`) from that checkout only, never
     commits or prints them, never fetches from outside, and exits non-zero
     with a message when the worktree cannot be made ready.
   - `smoke: scripts/smoke`: the smoke command from the survey.

   Keep the scripts thin: they call the repository's own commands, and change
   none of its code. Make each executable, and run `scripts/worktree` then
   `scripts/gate` in a fresh worktree of this branch before you push.
2. **The open work** as items under `{{.Items}}`, one per piece of work that
   fits one session, each with `AC-n` criteria a test can reach from outside
   (1–5 each). Closed and done work stays where it is.
3. **The decisions** already taken (ADRs, settled threads), each a `D-NNN.md` where the adapter's `decisions:` reads them.
4. **A note for the people who work there**, `docs/factory.md`: what the
   factory does here, the commands, where items and decisions live, and how a
   person steers it.
5. **Adoption**: the repository's own adoption decision, a `proposed`
   decision that it runs on the factory, with what the survey found and what it
   left out.

## 3. What you cannot decide

Write each action outside the repository you find (a deploy, a secret to fetch, a sibling repository's contract) as one of these, never performed:

- an owner question in the item's `## Notes` (`- Owner question: …`), when an item cannot be done or accepted without it; a secret the checkout lacks is always such a question. The spec judge keeps it for the owner judge, which passes it to a person when it is irreversible or outside the repository.
- a `proposed` decision, when it is a call about how the repository works (who deploys, which contract holds); the owner judge accepts or supersedes it.

A criterion a person accepts by trying the work (as a repository accepts its
work "by driving" it) is written `AC-n [tried] <how to try it>` in the
item's acceptance list (D-085, D-087): no test names it, the item ships with
it open, and it waits in the person's queue after the merge until a person
accepts or rejects it. Never put it in `## Notes` with an owner question.

## 4. Push and open the pull request

Commit, push with `git push -u origin chore/adopt-factory`, and, when origin is
on GitHub, open one pull request from it with `gh pr create`. Its body says what
the survey found: the stacks, what a worktree lacks, the outside actions and
the questions left for the owner.

`factory adopt` then checks the branch's tip: its items read, its commands are
those four scripts, and `scripts/worktree` then `scripts/gate` pass in a fresh
worktree of the branch. A red check leaves the branch for you or a person to fix.
