# Gotchas

Traps found while working on this repository, so nobody steps in them twice. Add one whenever something costs more than a few minutes to figure out.

## The engine reads git, not your checkout

- **New or edited work items show up in `factory status` only once they are on `origin/main` or on a pushed branch named after the item.** The engine reads items with `git cat-file` at the base and overlays each branch's own item. Editing `docs/work-items/T-003.md` in a checkout changes nothing until it is committed and the branch is pushed (or the local branch is strictly ahead of its remote).
- **The adapter is read from origin's default branch first** (`adapter.FromBase`, via `loadAdapter` in `cmd/factory/main.go`), then, only if none is there, from the checkout. If that adapter's `base` names another ref, the adapter is read from that ref once. A change to `.claude/factory.yml` on a branch, `base` included, takes effect for the engine when it merges, unless you pass `--config`. The checkout never picks the ref: it is untrusted, and letting it choose would let an unmerged branch widen what sessions may do (D-010). A base must be a remote-tracking branch: a tag or local branch named `origin/<branch>` shadows the short name in git, so the engine reads the adapter by full ref (`refs/remotes/origin/<branch>`) and refuses a base that resolves anywhere else. `state.New` stores the full ref in `Adapter.Base` (briefs show it short via `adapter.Short`), so every later git call uses it too; a base left as a short name that such a tag shadows is refused (delete the tag).
- **A `base` is checked as a ref before git sees it** (`adapter.CheckRef`): one starting with `-` would reach `git show` as an option (`--output=FILE` writes a file), so it is refused, and one that names no commit fails every command with `base "<ref>" names no commit`.
- **`factory status` without `--all` shows only items with a branch or whose next step is the owner's** (`needs-owner`, and `unready`, which includes an item whose file does not parse). Ready and blocked items are the roadmap's business: `make roadmap` runs `status --all`.
- **An item file that does not parse no longer stops the engine** (BUG-002). It reads `unready` with the parse error in its note, and `items.Load`/`LoadRef` return it in `Broken`, not as their error: a caller that wants a bad file to fail (as `tools/process` does) must check `Broken` itself.
- **A criterion counts as named when `<ID> AC-n` appears in any file matching `test_globs`**, comment or not. The state is a cheap signal; the acceptance reviewer and `tools/process` check the declaration.

## Working in this checkout

- **Other sessions commit here too.** On 2026-11-07 a session committed its runner fix together with a `docs/vision.md` another session had just written in the same checkout. Work in your own worktree, take ids with `make next-id` right before writing, and stage only your files.
- **`git worktree add <dir> -b <branch> origin/main` makes the new branch track `origin/main`.** A bare `git push` then refuses, because the upstream's name differs. Push the first time with `git push -u origin <branch>`.
- **Before the build, commit only under `items_dir`.** `hasWork` (`internal/state/state.go`) counts any commit outside `docs/work-items/` as work. A plan session that also fixes `docs/gotchas.md` turns its item from `planned` into `building` and skips the plan's checks. Put the note in the plan, and have the build add it (T-007's plan did).
- **`make next-id` sees the checkout's own directories and branch names, not the files other branches hold.** On 2026-11-08 it said D-009 while `fix/BUG-001-adapter-base` and `fix/BUG-002-malformed-item-reported` each already held a `docs/decisions/D-009.md`. Before writing a decision, also run `for b in $(git branch -a --format='%(refname:short)'); do git ls-tree --name-only "$b" docs/decisions/; done | sort -u` and take the next number above all of them.

## Writing tests

- **An `adapter.Adapter{}` built in a test skips the defaults.** A nil `Judges` there means no judge runs, so open owner questions read `needs-owner`, not `questioned`. Set `Judges: []string{"questions"}`, or build the adapter with `adapter.Parse` to get what a repository gets (D-011 §8).

- **A test that passes `--config` with the same adapter the fixture commits proves nothing about `--config`.** The engine reads the base's adapter when `--config` is absent, so every assertion passes either way. Make the `--config` adapter differ in a field the output shows (`cmd/factory/cli_test.go` sets `skip_plan_kinds: [feature]`, so a feature's next step reads `sf-build`).

- **`-trimpath` drops `-ldflags` from the build info.** `cmd/go` records `-ldflags` only when `-trimpath` is off (`cmd/go/internal/load/pkg.go`), so `go version -m dist/factory_*` shows no `main.version`. The version is still there: run the binary, or look for the string in it (`cmd/factory/dist_test.go`).
- **Go embeds no VCS information when building in a git worktree.** `cmd/go` finds the git root only where `.git` is a directory (`cmd/go/internal/vcs/vcs.go`, `isDir: true`), and a worktree's `.git` is a file. So `make build` in `../software-factory-worktrees/<ID>` gives a binary whose module version is `(devel)` and whose `factory version` prints `dev`, while the same build in the main checkout or in CI prints a pseudo-version. A test that needs a stamped build makes its own repository (`verModule` in `cmd/factory/version_test.go`).

## Steps and skills

- **Never edit `skills/*/SKILL.md`.** They are generated; `go test ./steps` fails until you run `go test ./steps -update` after editing `steps/*.md`.
- **A step's body is a Go template.** Literal `{{` in a step must be escaped, and `missingkey=error` makes a typo in `{{.Field}}` fail every brief.
- **`{{tool "name"}}` renders without checking that the tool exists**; only running it does. A typo in a step's tool name shows up as `factory <typo> <ID>` in every brief, not as a test failure.
- **The placeholders in `commands:` are never expanded by the engine.** `{packages}`, `{prefix}`, `{paths}`, `{id}` in a command are shown to the session as written, for it to fill. Only an override in `tools:` is expanded, and only `{id}`, `{branch}`, `{base}`, `{items_dir}` (D-012).
- **A tool override's placeholder is refused, not quoted, when its value is unsafe.** `{branch}` with no branch, or with any character outside `[A-Za-z0-9._/-]` (or a leading `-`), stays as written in the brief, and `factory <tool> <ID>` exits 1 without running anything. Quoting would not help: in `bin/x "{branch}"` a quoted value is still shell, and a branch named `feat/T-1-$(touch${IFS}x)` is a valid git ref. In an override, prefer `"$FACTORY_BRANCH"` (and `$FACTORY_ID`, `$FACTORY_BASE`, `$FACTORY_ITEMS_DIR`, `$FACTORY_REPO`) over `{branch}`: through the environment the value is data.
- **A tool's `{base}` is the full ref, not what the brief's text says.** `{base}` and `$FACTORY_BASE` are `refs/remotes/origin/main`, the name git cannot confuse with a tag or local branch called `origin/main` (D-010, D-012); the brief's prose shows `origin/main`. A tool that wants the branch name strips `refs/remotes/origin/` itself.
- **`factory <tool> <ID>` runs in the item's worktree only when it already exists** (`Adapter.WorktreePath`), else in the repository root, so a relative path in an override resolves against the item's checkout or the main one, whichever is there.
- **A `factory-tool-<name>` is picked up only from an absolute `PATH` directory**, and only when it is a regular executable file whose `<name>` is lowercase (`^[a-z][a-z0-9-]*$`). `.`, an empty entry or `bin` in `PATH` finds nothing; a tool named like a factory command (`factory-tool-status`) is listed as shadowed and never runs. The brief always shows `factory <name> <ID>` for it, never the file, so a session needs `factory` itself allowed to run one (D-012).
- **`judgment` must have 3 to 8 bullets**, and item-scope steps need `from` and `to`; `steps.parse` refuses the file otherwise, which surfaces as every command failing with `steps/<name>.md: …`.

## Planning

- **A plan session that commits anything outside `items_dir` makes the item `building`, not `planned`.** `state.hasWork` counts any commit beyond the base touching a path outside `items_dir`, a revert included. A gotcha or doc fix found while planning goes in the plan's "For the build session" section, for the build to write.

## Running sessions

- **An adapter's `allowed_tools` can only name scoped `Bash(<cmd>:*)` rules for commands on the safe list** (`runner.SafeCommands`: make, go, gofmt, git, npm, cargo, mvn, gradle, ls, cat, grep, mkdir). Anything else, `Bash(gh:*)` included, is dropped with a log line unless the operator passes `--allow-cmd gh`. The adapter is a file any merged branch can change, so it cannot widen what sessions may do.

- **`factory inception` takes the base from `refs/remotes/origin/HEAD`, which a clone of an empty remote does not have.** `git clone` of an empty `trunk` repository puts you on `trunk` but records no `origin/HEAD`, so inception falls back to `main` and tells the session to push there, and `loadAdapter` reads `origin/main`. Push one commit to the default branch and clone again (or `git remote set-head origin -a`) before running inception on a repository whose default branch is not `main`.
- **`factory step`, `run` and `inception` refuse to start without the plugin** (D-014). They look at `FACTORY_PLUGIN_DIR` (which must hold `.claude-plugin/plugin.json`), then the checkout above the binary's `bin/`, then Claude Code's `installed_plugins.json` under `CLAUDE_CODE_PLUGIN_CACHE_DIR`, `$CLAUDE_CONFIG_DIR/plugins` or `~/.claude/plugins`. The plugin used is printed as `factory: plugin <dir>`. So a test of these commands must clear those variables and set `HOME` to a temp directory, or it picks up the owner's real install (`plugEnv` in `cmd/factory/plugin_test.go`).
- **Don't look for the installed plugin in `cache/`.** An updated plugin's old version stays in `~/.claude/plugins/cache/<marketplace>/<plugin>/<version>/` for 14 days with an `.orphaned_at` marker; only `installed_plugins.json` says which copy is current.
- **The plugin's pinned `"version"` in `.claude-plugin/plugin.json` decides when an installed copy updates.** Claude Code keeps every user on the cached copy until that string changes, however many commits land, so an installed plugin can lag the binary's embedded steps until a release bumps it.
- **Worktrees go to `../software-factory-worktrees/<ID>`** by default (`session.worktrees` in the adapter). A worktree that already exists is reused as is, whatever branch it is on.
- **The run log and session transcripts live in `.git/factory/`**, so a fresh clone has none, and `git clean` does not touch them; `factory log` then prints an empty report.
- **`gh` is called once per in-flight item.** Use `--offline` when GitHub is slow or you are not authenticated; the pull request column is then empty and `shipped` cannot be derived.
