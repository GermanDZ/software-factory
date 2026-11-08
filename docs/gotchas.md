# Gotchas

Traps found while working on this repository, so nobody steps in them twice. Add one whenever something costs more than a few minutes to figure out.

## The engine reads git, not your checkout

- **New or edited work items show up in `factory status` only once they are on `origin/main` or on a pushed branch named after the item.** The engine reads items with `git cat-file` at the base and overlays each branch's own item. Editing `docs/work-items/T-003.md` in a checkout changes nothing until it is committed and the branch is pushed (or the local branch is strictly ahead of its remote).
- **The adapter is read from its base first** (`loadAdapter` in `cmd/factory/main.go`), then from the checkout. The base is the `base` the checkout's adapter names (default `origin/main`). A change to `.claude/factory.yml` on a branch takes effect for the engine when it merges, unless you pass `--config`; a change to `base` itself takes effect at once, since it says where to read the rest.
- **`factory status` without `--all` shows only items with a branch or waiting on the owner.** Ready and blocked items are the roadmap's business: `make roadmap` runs `status --all`.
- **A criterion counts as named when `<ID> AC-n` appears in any file matching `test_globs`**, comment or not. The state is a cheap signal; the acceptance reviewer and `tools/process` check the declaration.

## Working in this checkout

- **Other sessions commit here too.** On 2026-11-07 a session committed its runner fix together with a `docs/vision.md` another session had just written in the same checkout. Work in your own worktree, take ids with `make next-id` right before writing, and stage only your files.

## Steps and skills

- **Never edit `skills/*/SKILL.md`.** They are generated; `go test ./steps` fails until you run `go test ./steps -update` after editing `steps/*.md`.
- **A step's body is a Go template.** Literal `{{` in a step must be escaped, and `missingkey=error` makes a typo in `{{.Field}}` fail every brief.
- **`judgment` must have 3 to 8 bullets**, and item-scope steps need `from` and `to`; `steps.parse` refuses the file otherwise, which surfaces as every command failing with `steps/<name>.md: …`.

## Running sessions

- **An adapter's `allowed_tools` can only name scoped `Bash(<cmd>:*)` rules for commands on the safe list** (`runner.SafeCommands`: make, go, gofmt, git, npm, cargo, mvn, gradle, ls, cat, grep, mkdir). Anything else, `Bash(gh:*)` included, is dropped with a log line unless the operator passes `--allow-cmd gh`. The adapter is a file any merged branch can change, so it cannot widen what sessions may do.

- **`factory inception` takes the base from `refs/remotes/origin/HEAD`, which a clone of an empty remote does not have.** `git clone` of an empty `trunk` repository puts you on `trunk` but records no `origin/HEAD`, so inception falls back to `main` and tells the session to push there. Push one commit to the default branch and clone again (or `git remote set-head origin trunk`) before running inception on a repository whose default branch is not `main`.
- **`factory step` and `factory run` find the plugin only when the binary is `bin/factory` inside this checkout**, or when `FACTORY_PLUGIN_DIR` is set. A `go install`ed binary starts sessions without the `sf-*` skills (T-005).
- **Worktrees go to `../software-factory-worktrees/<ID>`** by default (`session.worktrees` in the adapter). A worktree that already exists is reused as is, whatever branch it is on.
- **The run log and session transcripts live in `.git/factory/`**, so a fresh clone has none, and `git clean` does not touch them.
- **`gh` is called once per in-flight item.** Use `--offline` when GitHub is slow or you are not authenticated; the pull request column is then empty and `shipped` cannot be derived.
