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
and never on another branch.

1. Write `.claude/factory.yml` with `base: {{.Base}}`, `items_dir: {{.Items}}`
   and `commands` `gate`, `test`, `worktree` and `smoke`, each a script at
   `scripts/<name>` in this branch: `gate: scripts/gate`,
   `test: scripts/test {paths}`, `worktree: scripts/worktree`,
   `smoke: scripts/smoke`. Make each script executable.
2. Write at least one work item under `{{.Items}}`.
3. Commit, push with `git push -u origin chore/adopt-factory`, and, when origin
   is on GitHub, open one pull request from it with `gh pr create`.

`factory adopt` then checks the branch's tip: its items read, its commands are
those four scripts, and `scripts/worktree` then `scripts/gate` pass in a fresh
worktree of the branch. A red check leaves the branch for you or a person to fix.
