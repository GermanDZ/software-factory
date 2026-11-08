# Gotchas

Traps found while working on this repository, so nobody steps in them twice. Add one whenever something costs more than a few minutes to figure out.

## The engine reads git, not your checkout

- **New or edited work items show up in `factory status` only once they are on `origin/main` or on a pushed branch named after the item.** The engine reads items with `git cat-file` at the base and overlays each branch's own item. Editing `docs/work-items/T-003.md` in a checkout changes nothing until it is committed and the branch is pushed (or the local branch is strictly ahead of its remote).
- **The adapter is read from `origin/main` first** (`loadAdapter` in `cmd/factory/main.go`), then from the checkout. A change to `.claude/factory.yml` on a branch takes effect for the engine when it merges, unless you pass `--config`.
- **`factory status` without `--all` shows only items with a branch or waiting on the owner.** Ready and blocked items are the roadmap's business: `make roadmap` runs `status --all`.
- **A criterion counts as named when `<ID> AC-n` appears in any file matching `test_globs`**, comment or not. The state is a cheap signal; the acceptance reviewer and `tools/process` check the declaration.

## Working in this checkout

- **Other sessions commit here too.** On 2026-11-07 a session committed its runner fix together with a `docs/vision.md` another session had just written in the same checkout. Work in your own worktree, take ids with `make next-id` right before writing, and stage only your files.
- **`git worktree add <dir> -b <branch> origin/main` makes the new branch track `origin/main`.** A bare `git push` then refuses, because the upstream's name differs. Push the first time with `git push -u origin <branch>`.
- **Before the build, commit only under `items_dir`.** `hasWork` (`internal/state/state.go`) counts any commit outside `docs/work-items/` as work. A plan session that also fixes `docs/gotchas.md` turns its item from `planned` into `building` and skips the plan's checks. Put the note in the plan, and have the build add it (T-007's plan did).
- **`make next-id` sees the checkout's own directories and branch names, not the files other branches hold.** On 2026-11-08 it said D-009 while `fix/BUG-001-adapter-base` and `fix/BUG-002-malformed-item-reported` each already held a `docs/decisions/D-009.md`. Before writing a decision, also run `for b in $(git branch -a --format='%(refname:short)'); do git ls-tree --name-only "$b" docs/decisions/; done | sort -u` and take the next number above all of them.

## Writing tests

- **An `adapter.Adapter{}` built in a test skips the defaults.** A nil `Judges` there means no judge runs, so open owner questions read `needs-owner`, not `questioned`. Set `Judges: []string{"questions"}`, or build the adapter with `adapter.Parse` to get what a repository gets (D-011 §8).

## Steps and skills

- **Never edit `skills/*/SKILL.md`.** They are generated; `go test ./steps` fails until you run `go test ./steps -update` after editing `steps/*.md`.
- **A step's body is a Go template.** Literal `{{` in a step must be escaped, and `missingkey=error` makes a typo in `{{.Field}}` fail every brief.
- **`judgment` must have 3 to 8 bullets**, and item-scope steps need `from` and `to`; `steps.parse` refuses the file otherwise, which surfaces as every command failing with `steps/<name>.md: …`.

## Running sessions

- **An adapter's `allowed_tools` can only name scoped `Bash(<cmd>:*)` rules for commands on the safe list** (`runner.SafeCommands`: make, go, gofmt, git, npm, cargo, mvn, gradle, ls, cat, grep, mkdir). Anything else, `Bash(gh:*)` included, is dropped with a log line unless the operator passes `--allow-cmd gh`. The adapter is a file any merged branch can change, so it cannot widen what sessions may do.

- **`factory step` and `factory run` find the plugin only when the binary is `bin/factory` inside this checkout**, or when `FACTORY_PLUGIN_DIR` is set. A `go install`ed binary starts sessions without the `sf-*` skills (T-005).
- **Worktrees go to `../software-factory-worktrees/<ID>`** by default (`session.worktrees` in the adapter). A worktree that already exists is reused as is, whatever branch it is on.
- **The run log and session transcripts live in `.git/factory/`**, so a fresh clone has none, and `git clean` does not touch them.
- **`gh` is called once per in-flight item.** Use `--offline` when GitHub is slow or you are not authenticated; the pull request column is then empty and `shipped` cannot be derived.
