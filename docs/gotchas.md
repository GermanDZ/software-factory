# Gotchas

Traps found while working on this repository, so nobody steps in them twice. Add one whenever something costs more than a few minutes to figure out.

## The engine reads git, not your checkout

- **New or edited work items show up in `factory status` only once they are on `origin/main` or on a pushed branch named after the item.** The engine reads items with `git cat-file` at the base and overlays each branch's own item. Editing `docs/work-items/T-003.md` in a checkout changes nothing until it is committed and the branch is pushed (or the local branch is strictly ahead of its remote).
- **The adapter is read from `origin/main` first** (`loadAdapter` in `cmd/factory/main.go`), then from the checkout. A change to `.claude/factory.yml` on a branch takes effect for the engine when it merges, unless you pass `--config`.
- **`factory status` without `--all` shows only items with a branch or waiting on the owner.** Ready and blocked items are the roadmap's business: `make roadmap` runs `status --all`.
- **A criterion counts as named when `<ID> AC-n` appears in any file matching `test_globs`**, comment or not. The state is a cheap signal; the acceptance reviewer and `tools/process` check the declaration.

## Working in this checkout

- **Other sessions commit here too.** On 2026-11-07 a session committed its runner fix together with a `docs/vision.md` another session had just written in the same checkout. Work in your own worktree, take ids with `make next-id` right before writing, and stage only your files.

- **`-trimpath` drops `-ldflags` from the build info.** `cmd/go` records `-ldflags` only when `-trimpath` is off (`cmd/go/internal/load/pkg.go`), so `go version -m dist/factory_*` shows no `main.version`. The version is still there: run the binary, or look for the string in it (`cmd/factory/dist_test.go`).
- **Go embeds no VCS information when building in a git worktree.** `cmd/go` finds the git root only where `.git` is a directory (`cmd/go/internal/vcs/vcs.go`, `isDir: true`), and a worktree's `.git` is a file. So `make build` in `../software-factory-worktrees/<ID>` gives a binary whose module version is `(devel)` and whose `factory version` prints `dev`, while the same build in the main checkout or in CI prints a pseudo-version. A test that needs a stamped build makes its own repository (`verModule` in `cmd/factory/version_test.go`).

## Steps and skills

- **Never edit `skills/*/SKILL.md`.** They are generated; `go test ./steps` fails until you run `go test ./steps -update` after editing `steps/*.md`.
- **A step's body is a Go template.** Literal `{{` in a step must be escaped, and `missingkey=error` makes a typo in `{{.Field}}` fail every brief.
- **`judgment` must have 3 to 8 bullets**, and item-scope steps need `from` and `to`; `steps.parse` refuses the file otherwise, which surfaces as every command failing with `steps/<name>.md: …`.

## Running sessions

- **An adapter's `allowed_tools` can only name scoped `Bash(<cmd>:*)` rules for commands on the safe list** (`runner.SafeCommands`: make, go, gofmt, git, npm, cargo, mvn, gradle, ls, cat, grep, mkdir). Anything else, `Bash(gh:*)` included, is dropped with a log line unless the operator passes `--allow-cmd gh`. The adapter is a file any merged branch can change, so it cannot widen what sessions may do.

- **`factory step`, `run` and `inception` refuse to start without the plugin** (D-014). They look at `FACTORY_PLUGIN_DIR` (which must hold `.claude-plugin/plugin.json`), then the checkout above the binary's `bin/`, then Claude Code's `installed_plugins.json` under `CLAUDE_CODE_PLUGIN_CACHE_DIR`, `$CLAUDE_CONFIG_DIR/plugins` or `~/.claude/plugins`. The plugin used is printed as `factory: plugin <dir>`. So a test of these commands must clear those variables and set `HOME` to a temp directory, or it picks up the owner's real install (`plugEnv` in `cmd/factory/plugin_test.go`).
- **Don't look for the installed plugin in `cache/`.** An updated plugin's old version stays in `~/.claude/plugins/cache/<marketplace>/<plugin>/<version>/` for 14 days with an `.orphaned_at` marker; only `installed_plugins.json` says which copy is current.
- **The plugin's pinned `"version"` in `.claude-plugin/plugin.json` decides when an installed copy updates.** Claude Code keeps every user on the cached copy until that string changes, however many commits land, so an installed plugin can lag the binary's embedded steps until a release bumps it.
- **Worktrees go to `../software-factory-worktrees/<ID>`** by default (`session.worktrees` in the adapter). A worktree that already exists is reused as is, whatever branch it is on.
- **The run log and session transcripts live in `.git/factory/`**, so a fresh clone has none, and `git clean` does not touch them.
- **`gh` is called once per in-flight item.** Use `--offline` when GitHub is slow or you are not authenticated; the pull request column is then empty and `shipped` cannot be derived.
