# Gotchas

Traps found while working on this repository, so nobody steps in them twice. Add one whenever something costs more than a few minutes to figure out.

## The engine reads git, not your checkout

- **New or edited work items show up in `factory status` only once they are on `origin/main` or on a pushed branch named after the item.** The engine reads items with `git cat-file` at the base and overlays each branch's own item. Editing `docs/work-items/T-003.md` in a checkout changes nothing until it is committed and the branch is pushed (or the local branch is strictly ahead of its remote).
- **The adapter is read from `origin/main` first** (`loadAdapter` in `cmd/factory/main.go`), then from the checkout. A change to `.claude/factory.yml` on a branch takes effect for the engine when it merges, unless you pass `--config`.
- **`factory status` without `--all` shows only items with a branch or waiting on the owner.** Ready and blocked items are the roadmap's business: `make roadmap` runs `status --all`.
- **A criterion counts as named when `<ID> AC-n` appears in any file matching `test_globs`**, comment or not. The state is a cheap signal; the acceptance reviewer and `tools/process` check the declaration.

## Working in this checkout

- **Other sessions commit here too.** On 2026-11-07 a session committed its runner fix together with a `docs/vision.md` another session had just written in the same checkout. Work in your own worktree, take ids with `make next-id` right before writing, and stage only your files.

## Steps and skills

- **Never edit `skills/*/SKILL.md`.** They are generated; `go test ./steps` fails until you run `go test ./steps -update` after editing `steps/*.md`.
- **A step's body is a Go template.** Literal `{{` in a step must be escaped, and `missingkey=error` makes a typo in `{{.Field}}` fail every brief.
- **`{{tool "name"}}` renders without checking that the tool exists**; only running it does. A typo in a step's tool name shows up as `factory <typo> <ID>` in every brief, not as a test failure.
- **The placeholders in `commands:` are never expanded by the engine.** `{packages}`, `{prefix}`, `{paths}`, `{id}` in a command are shown to the session as written, for it to fill. Only an override in `tools:` is expanded, and only `{id}`, `{branch}`, `{base}`, `{items_dir}` (D-012).
- **A tool override's placeholder is refused, not quoted, when its value is unsafe.** `{branch}` with no branch, or with any character outside `[A-Za-z0-9._/-]` (or a leading `-`), stays as written in the brief, and `factory <tool> <ID>` exits 1 without running anything. Quoting would not help: in `bin/x "{branch}"` a quoted value is still shell, and a branch named `feat/T-1-$(touch${IFS}x)` is a valid git ref. In an override, prefer `"$FACTORY_BRANCH"` (and `$FACTORY_ID`, `$FACTORY_BASE`, `$FACTORY_ITEMS_DIR`, `$FACTORY_REPO`) over `{branch}`: through the environment the value is data.
- **`factory <tool> <ID>` runs in the item's worktree only when it already exists** (`Adapter.WorktreePath`), else in the repository root, so a relative path in an override resolves against the item's checkout or the main one, whichever is there.
- **A `factory-tool-<name>` is picked up only from an absolute `PATH` directory**, and only when it is a regular executable file whose `<name>` is lowercase (`^[a-z][a-z0-9-]*$`). `.`, an empty entry or `bin` in `PATH` finds nothing; a tool named like a factory command (`factory-tool-status`) is listed as shadowed and never runs. The brief always shows `factory <name> <ID>` for it, never the file, so a session needs `factory` itself allowed to run one (D-012).
- **`judgment` must have 3 to 8 bullets**, and item-scope steps need `from` and `to`; `steps.parse` refuses the file otherwise, which surfaces as every command failing with `steps/<name>.md: …`.

## Planning

- **A plan session that commits anything outside `items_dir` makes the item `building`, not `planned`.** `state.hasWork` counts any commit beyond the base touching a path outside `items_dir`, a revert included. A gotcha or doc fix found while planning goes in the plan's "For the build session" section, for the build to write.

## Running sessions

- **An adapter's `allowed_tools` can only name scoped `Bash(<cmd>:*)` rules for commands on the safe list** (`runner.SafeCommands`: make, go, gofmt, git, npm, cargo, mvn, gradle, ls, cat, grep, mkdir). Anything else, `Bash(gh:*)` included, is dropped with a log line unless the operator passes `--allow-cmd gh`. The adapter is a file any merged branch can change, so it cannot widen what sessions may do.

- **`factory step` and `factory run` find the plugin only when the binary is `bin/factory` inside this checkout**, or when `FACTORY_PLUGIN_DIR` is set. A `go install`ed binary starts sessions without the `sf-*` skills (T-005).
- **Worktrees go to `../software-factory-worktrees/<ID>`** by default (`session.worktrees` in the adapter). A worktree that already exists is reused as is, whatever branch it is on.
- **The run log and session transcripts live in `.git/factory/`**, so a fresh clone has none, and `git clean` does not touch them.
- **`gh` is called once per in-flight item.** Use `--offline` when GitHub is slow or you are not authenticated; the pull request column is then empty and `shipped` cannot be derived.
