# T-005 plan: install the binary beside the plugin

**Where the item and the code differ.** The code matches the item's description of today: `pluginDir()` checks `FACTORY_PLUGIN_DIR`, then the directory above the binary's `bin/` (`cmd/factory/main.go:216-232`), and returns `""` otherwise, and the runner then leaves `--plugin-dir` out without saying so (`internal/runner/runner.go:330-332`). Three things the item doesn't say:

1. The item says a `go install`ed binary "silently starts sessions without the `sf-*` skills". That is only true when the plugin is not installed and enabled in Claude Code. Claude Code loads installed, enabled plugins at every session start from `installed_plugins.json` and the cache ([plugin loading reference](https://code.claude.com/docs/en/plugins/loading.md), "Plugins and marketplaces that aren't on disk at session start"). So the real failures are a machine with no plugin installed, and a session that loads a different copy than the one the operator expects. Passing `--plugin-dir` explicitly fixes both: a `--plugin-dir` plugin replaces a same-named installed plugin without a warning ("Name conflicts", point 2), so pointing it at the installed copy does no harm.
2. `make build` already embeds a version. Go 1.26 stamps the main module's version from git, so `bin/factory` in this checkout reports `v0.0.0-20261107203039-b65beb936bd1` (`go version -m bin/factory`). The AC-1 case "dev when neither is set" therefore needs a build with no VCS information (`-buildvcs=false`, or a build outside a repository), not just a plain `go build`.
3. `plugin.json` pins `"version": "0.1.0"` (`.claude-plugin/plugin.json:4`). Per the docs, a pinned manifest version keeps every user on the cached copy until the string changes ("Versions and updates"). So releases of the binary and of the plugin only stay in step if a release bumps that field. Stage 3 handles this.

Invariants kept, from the views' "For the next milestones":

- Dependencies point one way: all new code stays in `cmd/factory`, and `runner` is untouched.
- The read-only commands have no side effect, and they never look for the plugin, so `status`, `state`, `next` and `brief` behave the same with or without one.
- The operator, not the repository, widens permissions: the plugin location comes only from the operator's environment and home directory, never from the adapter.
- Nothing is vendored.
- No server, no database.
- Works offline for reading.

Extension points used:

- "An installed binary beside the plugin (T-005): `pluginDir` in `cmd/factory`; the plugin's install location" (`docs/architecture/physical-view.md:79`).
- "A CLI command: a case in `cmd/factory`'s `run`; keep read-only commands free of side effects" (`docs/architecture/development-view.md:134`).

## Owner questions

None.

## Answers taken

- Homebrew and other package managers are out of scope (the item's Scope).
- The release workflow is checked by review, not by a test (the item's Scope).
- Where Claude Code keeps installed plugins was checked against the current docs and is recorded as a decision (the item's Notes; draft D-NNN-a below).
- Calls that are not the owner's are made by the session and written down as proposed decisions (D-005 point 3). Nothing in this item changes the vision's scope or a success measure, spends money, or touches safety or privacy. Building a release workflow publishes nothing: only an owner's push of a `v*` tag runs it.

## Facts

- `cmd/factory/main.go:53`: the `runner.Runner` is built with `PluginDir: pluginDir()` for every command, read-only ones included, before the command is known.
- `cmd/factory/main.go:54-59`: `inception` is dispatched before the adapter is loaded. `:60-71`: so is `log`. `:72`: `loadAdapter` comes after both. `factory version` goes in the same place as `log`, so it works in any directory, with or without an adapter or a repository.
- `cmd/factory/main.go:216-232`: `pluginDir` returns `FACTORY_PLUGIN_DIR` as given, without checking it. Otherwise it resolves the executable (`os.Executable`, `filepath.EvalSymlinks`) and returns its grandparent when that holds `.claude-plugin/plugin.json`, and returns `""` when it doesn't.
- `cmd/factory/main.go:3-11` (package comment) and `:51` (usage line) list the commands. `version` has to be added to both.
- `internal/runner/runner.go:36`: `Runner.PluginDir`. `:330-332`: `--plugin-dir` is passed only when it is non-empty. `:309-311`: `claude` is looked up on `PATH` when `Runner.Claude` is empty, so a test can put a fake `claude` first on `PATH` and run the real binary.
- `internal/runner/runner_test.go:63`: the runner tests build a `Runner` with no `PluginDir`. If the runner itself refused an empty `PluginDir`, those tests would break. That is one reason the check goes in `cmd/factory`, not in `runner`.
- `internal/runner/runner.go:142-147`: a step that doesn't reach its target returns `res, nil` (stuck). `cmd/factory/main.go:234-248`: `report` prints the result and returns nil. So `factory step` with a fake `claude` that does nothing exits 0 after one attempt when `session.retries: 0`.
- `internal/runner/runner.go:47-55`: the JSON the runner parses from `claude` (`session_id`, `total_cost_usd`, `num_turns`, `is_error`, `result`). The fake used in `runner_test.go:26-38` prints exactly that.
- `.claude-plugin/marketplace.json:2,5`: both the marketplace and its one plugin are named `software-factory`, with `"source": "./"`. `.claude-plugin/plugin.json:2,4`: the manifest name is `software-factory`, version `0.1.0`.
- Claude Code's plugins root is `~/.claude/plugins` unless `CLAUDE_CODE_PLUGIN_CACHE_DIR` is set. Under that root, `installed_plugins.json` "records each install with its `scope`, `installPath`, and `version`", and copied plugins live in `cache/<marketplace>/<plugin>/<version>/` (plugin loading reference, "Find plugins on disk"). When a plugin is updated, the old version's directory gets an `.orphaned_at` marker and stays on disk for 14 days ("Cleanup of previous versions"), so scanning `cache/` alone could pick a stale copy.
- On this machine `~/.claude/plugins/installed_plugins.json` is `{"version": 2, "plugins": {"<name>@<marketplace>": [{"scope": "user", "installPath": "/Users/…/.claude/plugins/cache/<marketplace>/<name>/<version>", "version", "installedAt", "lastUpdated", "gitCommitSha"}]}}`. Every entry here is `scope: user`, so a project-scope entry has not been seen.
- `go.mod:3`: `go 1.26.7`. `go version -m bin/factory` shows `mod github.com/GermanDZ/software-factory v0.0.0-20261107203039-b65beb936bd1`, which is VCS stamping from a plain `go build`. `git tag` is empty: no release exists yet.
- `Makefile:3`: `BIN := bin/factory`. `:6`: `.PHONY`. `:8-9`: `build`. `:42-43`: `clean` already removes `dist`. `.gitignore:1-2`: `/bin/` and `/dist/` are already ignored.
- `.github/workflows/check.yml:12,17`: CI checks out with `fetch-depth: 0` and runs `make check` on `ubuntu-latest`, so VCS stamping works in CI and the tests run on linux/amd64.
- `README.md:51`: "The engine must run as `bin/factory` from this checkout … T-005 lifts that." `README.md:53-58`: the plugin install lines. Neither explains how to install the binary.
- Docs that go stale with this item: `docs/gotchas.md:26`; `docs/architecture/physical-view.md:40-41,54,79`; `docs/architecture/development-view.md:81,141-142` and the commands table (`:70-79`); `docs/architecture/process-view.md:132`; `docs/architecture/scenarios.md:205`. `docs/decisions/D-004.md:19` says "until T-005" too, but decisions are append-only, so it stays as written.
- `cmd/factory/` has no test file on `origin/main`. `fix/BUG-002-malformed-item-reported` adds `cmd/factory/main_test.go`, which defines `TestMain` (it builds `bin` with a plain `go build`) and the helpers `clone`, `sh`, `write`, `item` and `factory`. `feat/T-011-tool-registry`'s plan adds `cmd/factory/tools_test.go`. T-002 plans a `main_test.go`.

## Stages

Stage 1 comes first. Stages 2 and 3 each depend only on stage 1, and each leaves `make check` green on its own.

### Stage 1: `factory version` (AC-1)

Changes:

- `cmd/factory/version.go` (new):
  - `var version string`, set by `-ldflags "-X main.version=…"`.
  - `func versionString() string`: returns `version` if it is non-empty. Otherwise it returns `debug.ReadBuildInfo()`'s `Main.Version` when that is neither empty nor `(devel)`. Otherwise it returns `dev`.
- `cmd/factory/main.go`:
  - `version` is dispatched next to `log`, before the adapter and the engine, and prints the bare string and a newline.
  - The package comment and the usage line gain `version`.
- `docs/architecture/development-view.md`: a row for `factory version` in the commands table.

Leaves alone: `runner`, the Makefile, and `make build`. `make build` keeps its VCS-stamped pseudo-version, which is more informative than `dev` (agent's choice).

Test, reaching the system: `cmd/factory/version_test.go` `TestVersion` "T-005 AC-1: factory version prints the ldflags version, else the module version, else dev". It builds the real binary three times into `t.TempDir()` and runs `<bin> version` each time:

- `go build -ldflags "-X main.version=v9.8.7-test"`: stdout is exactly `v9.8.7-test\n`. This build carries VCS stamping too, so the result also shows that the ldflags version wins.
- A plain `go build`: stdout equals `Main.Version` as `debug/buildinfo.ReadFile(bin)` reads it from the binary, and is not `dev`. If that version is `(devel)`, because the build had no VCS information, the subtest fails with that reason. CI and worktrees have git.
- `go build -buildvcs=false`: stdout is exactly `dev\n`.

The test also runs `<bin> version` from an empty temp directory, outside any repository, to show that `version` needs no adapter.

Built differently (build session): Go stamps no VCS information in a git worktree, whose `.git` is a file, so a plain `go build` in the item's worktree gives `(devel)`, not a pseudo-version (gotchas.md). The test therefore copies the module's working tree into a fresh repository tagged `v1.2.3` (`verModule`) and makes all three builds there: ldflags prints `v9.8.7-test` over the tag, the plain build prints `v1.2.3` (checked against `debug/buildinfo` too), and `-buildvcs=false` prints `dev`.

### Stage 2: the installed binary finds the installed plugin, or fails before any session (AC-2)

Changes:

- `cmd/factory/plugin.go` (new). `pluginDir` moves here and becomes `func pluginDir() (string, error)`, which tries these in order:
  1. `FACTORY_PLUGIN_DIR`, when set. It must hold `.claude-plugin/plugin.json`; if it doesn't, the error names the variable and the path. (agent's choice: today the variable is trusted blindly.)
  2. The checkout: the directory above the binary's `bin/`, with `plugin.json`, as today.
  3. The installed plugin. The plugins root is `CLAUDE_CODE_PLUGIN_CACHE_DIR`, else `$CLAUDE_CONFIG_DIR/plugins`, else `$HOME/.claude/plugins`. Under it, `installed_plugins.json` is read. The keys considered are `software-factory@<marketplace>`, preferring the marketplace `software-factory` and then any other. Within a key, `scope: user` entries come before the others. The first `installPath` that holds `.claude-plugin/plugin.json` wins. A missing or unreadable file means "not found", not a crash.
  4. Otherwise an error: `no software-factory plugin found: set FACTORY_PLUGIN_DIR to the plugin's directory, or install it in Claude Code (/plugin marketplace add GermanDZ/software-factory, then /plugin install software-factory@software-factory); looked in: <the places tried>`.
- `cmd/factory/main.go`: the `Runner` at `:53` is built without a `PluginDir`. Only the `inception`, `step` and `run` cases call `pluginDir()`, set `r.PluginDir`, and return its error before calling the runner. So no worktree is made and no `claude` is started when the plugin can't be found. The read-only commands never call it.
- Docs:
  - `docs/gotchas.md:26` is rewritten: the lookup order, the `.orphaned_at` trap, and the effect of the pinned `plugin.json` version.
  - `docs/architecture/physical-view.md`:
    - the binary and plugin rows (`:40-41`) give both the installed and the checkout locations;
    - the operator line (`:54`) adds `CLAUDE_CODE_PLUGIN_CACHE_DIR` and `CLAUDE_CONFIG_DIR`;
    - the extension-point row (`:79`) now describes how it is done, not what is planned.
  - `docs/architecture/development-view.md:81,141-142`.
  - `docs/architecture/process-view.md:132`.
  - `docs/architecture/scenarios.md`: a new scenario 14 (planned as 12; T-011 and T-004 took 12 and 13 first), "An installed `factory` finds the installed plugin", whose tests are the ones below; the planned-scenarios row at `:205` keeps only the M2 adoption part.
  - The decision file D-NNN-a.

Leaves alone: `internal/runner`. Its `PluginDir == ""` behaviour stays for library callers and for its own tests.

Test, reaching the system: `cmd/factory/plugin_test.go` `TestPluginDir`. It builds the real binary once into `<tmp>/bin/factory`; that directory has no `.claude-plugin`, so it is outside any checkout. The fixture is a temp repository with a bare origin, a `.claude/factory.yml` on `origin/main` (`forge: none`, `session: {retries: 0}`), and one ready feature item. A fake `claude` script on a temp directory placed first in `PATH` writes its `$@` to a file and prints `{"session_id":"s1","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}`. Every run sets `HOME` to a temp directory and clears `FACTORY_PLUGIN_DIR`, `CLAUDE_CONFIG_DIR` and `CLAUDE_CODE_PLUGIN_CACHE_DIR` in the child's environment.

- "T-005 AC-2: an installed binary passes the installed plugin, or fails before any session naming FACTORY_PLUGIN_DIR". Two cases:
  - Found: `$HOME/.claude/plugins/installed_plugins.json` holds `software-factory@software-factory`, whose `installPath` is a temp directory with `.claude-plugin/plugin.json`. Then `factory --repo <fixture> --offline step T-1` runs the fake, and its recorded arguments contain `--plugin-dir <installPath>`.
  - Not found: with an empty `$HOME`, the same command exits non-zero, its stderr contains `FACTORY_PLUGIN_DIR`, the fake's argument file does not exist, and `<fixture>-worktrees/T-1` was not created.
- Subtests without an AC:
  - `CLAUDE_CODE_PLUGIN_CACHE_DIR` pointing at a directory with its own `installed_plugins.json` wins over `$HOME`.
  - `FACTORY_PLUGIN_DIR` pointing at a directory with no `plugin.json` fails, and the error names the variable.
  - `FACTORY_PLUGIN_DIR` wins over an installed plugin.
  - A binary built into `<tmp>/checkout/bin/factory` next to `<tmp>/checkout/.claude-plugin/plugin.json` passes `<tmp>/checkout`, even when an installed plugin exists.
  - An entry whose `installPath` no longer exists is skipped in favour of the next one.
  - `factory --offline status` and `brief T-1` succeed with no plugin anywhere.
  - `factory inception <brief>` with no plugin fails before the fake runs.

Built differently (build session): the decision is D-014. The env-vars reference (read 2026-11-08) does document `CLAUDE_CONFIG_DIR`: "All settings, session history, and plugins are stored under this path", so the `$CLAUDE_CONFIG_DIR/plugins` step stays and is tested. `session.retries: 0` is replaced by the default 3 (`adapter.defaults`), so the fake `claude` reports an empty `session_id` instead of `s1`, and the runner stops after one attempt. The checkout case copies the built binary into `<tmp>/checkout/bin/` instead of building twice. Extra subtests: `CLAUDE_CONFIG_DIR`, an unreadable record, and `run` with no plugin. The commands print `factory: plugin <dir>` on stderr, so the operator sees which copy a session gets.

### Stage 3: `make dist`, the release workflow, the install instructions (AC-3)

Changes:

- `Makefile`:
  - `VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)`, `DIST ?= dist` and `PLATFORMS := darwin/arm64 linux/amd64`.
  - A target `dist` that runs, for each platform: `CGO_ENABLED=0 GOOS=… GOARCH=… $(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o $(DIST)/factory_<os>_<arch> ./cmd/factory`.
  - `dist` is added to `.PHONY`.
  - (agent's choice: the file names carry no version, so `releases/latest/download/factory_darwin_arm64` stays a stable URL.)
- `.github/workflows/release.yml` (new). It runs on `push: tags: ['v*']`, with `permissions: contents: write`. Its steps:
  1. Checkout with `fetch-depth: 0`, and `setup-go` from `go.mod`.
  2. Set the git identity, as `check.yml` does.
  3. Check that the tag equals `v` plus the `version` field of `.claude-plugin/plugin.json`, and fail with a message if not (D-NNN-b).
  4. `make check`.
  5. `make dist VERSION=$GITHUB_REF_NAME`.
  6. `gh release create "$GITHUB_REF_NAME" dist/* --generate-notes`, with `GH_TOKEN: ${{ github.token }}`.

  Review checks the workflow, as the item says.
- `README.md`: a new "Install" section replaces `:51` and absorbs `:53-58`:
  1. Add the marketplace and install the plugin.
  2. Get the binary: download `factory_<os>_<arch>` from the latest release onto `PATH`, or `go install github.com/GermanDZ/software-factory/cmd/factory@latest`.
  3. Run `factory version`.
  4. Use `FACTORY_PLUGIN_DIR` to point at a checkout instead.
  5. A three-line "Release" note: bump `plugin.json`, then tag `v<that version>`; only the owner tags.
- `docs/architecture/physical-view.md`: a "Release" row for the workflow and its artifacts, and the binary row updated to give the install paths. `docs/architecture/development-view.md`: a `make dist` row in the tooling table, and `release.yml` in the layout and the build rules. The decision file D-NNN-b.

Leaves alone: Homebrew and other package managers, signing, checksums, and Windows builds.

Test, reaching the system: `cmd/factory/dist_test.go` `TestDist` "T-005 AC-3: make dist builds darwin/arm64 and linux/amd64 into dist with the version embedded". It runs the real `make -C ../.. dist DIST=<t.TempDir()> VERSION=v0.0.0-dist-test`, then checks:

- `<tmp>/factory_darwin_arm64` and `<tmp>/factory_linux_amd64` exist.
- For each one, `debug/buildinfo.ReadFile` gives `GOOS` and `GOARCH` settings that match its name, and an `-ldflags` setting that contains `main.version=v0.0.0-dist-test`.
- The one that matches `runtime.GOOS`/`runtime.GOARCH` (darwin/arm64 on the owner's machine, linux/amd64 in CI) prints `v0.0.0-dist-test` when run as `version`.

Because `DIST` is overridable, the test never writes into the checkout's `dist/`.

Built differently (build session): the decision is D-015. Under `-trimpath` Go records no `-ldflags` in the build info (`cmd/go/internal/load/pkg.go`), so the test checks `GOOS`, `GOARCH`, `CGO_ENABLED=0` and `-trimpath=true` there, the file's Mach-O or ELF machine, the version string in the binary's bytes, and runs the binary for this machine. `VERSION` and `DIST` are plain `=` assignments, overridden on the command line but not from the environment, and the test strips `MAKEFLAGS`, `MAKELEVEL`, `GOOS`, `GOARCH` and the like from the inner `make`'s environment. An extra subtest checks the default version is `git describe`'s. The workflow's actions are pinned to commit SHAs (`actions/checkout` v4.3.1, `actions/setup-go` v5.6.0), and `gh release create` gets `--verify-tag`.

## Decisions to record

Take both ids with `make next-id P=D` when the files are written in the build. D-009 to D-013 are being taken on other branches.

### D-NNN-a: An installed factory finds the plugin Claude Code installed, and refuses to start a session without one

**status**: proposed. **Accepted by**: nobody yet (agent's choice, T-005).

**Context**: `factory step`, `run` and `inception` pass the plugin to every session with `--plugin-dir`. Until now the plugin was found only when the binary was `bin/factory` in this checkout, or through `FACTORY_PLUGIN_DIR`. Otherwise sessions started without `--plugin-dir`, and nothing said so. Adopting repositories (M2) install the plugin with `/plugin install software-factory@software-factory` and the binary from a release or `go install`.

**Decision**: the commands that start sessions resolve the plugin, in this order:

1. `FACTORY_PLUGIN_DIR`, which must hold `.claude-plugin/plugin.json`.
2. The checkout above the binary's `bin/`.
3. Claude Code's install record. The plugins root is `CLAUDE_CODE_PLUGIN_CACHE_DIR`, else `$CLAUDE_CONFIG_DIR/plugins`, else `~/.claude/plugins`. In its `installed_plugins.json`, the `installPath` of `software-factory@software-factory` is tried first, then any other `software-factory@<marketplace>`, with user scope first; the first path that holds `plugin.json` wins.

If none is found, the command fails before it makes a worktree or starts `claude`, and the message names `FACTORY_PLUGIN_DIR` and the install commands. The read-only commands never look for the plugin.

The layout comes from the plugin loading reference ("Find plugins on disk"), checked on 2026-11-08, and from the `version: 2` record seen on the owner's machine. The `CLAUDE_CONFIG_DIR` step is a guess, not documented on that page.

Rejected:

- Scanning `cache/*/software-factory/*/`, because updated versions linger there for 14 days with an `.orphaned_at` marker.
- Asking `claude plugin list --json`, which costs a process start and an authenticated CLI just to read a path.
- Leaving `--plugin-dir` out and relying on Claude Code loading the enabled plugin by itself. That hides which copy a session got, and it fails without a sound on a machine where the plugin is not enabled.

**Consequences**:

- A `go install`ed or downloaded binary works wherever the plugin is installed.
- A machine without the plugin gets an error instead of sessions without skills.
- If Claude Code changes the record's format, the lookup falls through to the error, and the operator sets `FACTORY_PLUGIN_DIR`.
- The skills a session loads come from the installed plugin's version, while the brief comes from the steps embedded in the binary. The two match only when the releases match (D-NNN-b).

**Supersedes**: nothing.

### D-NNN-b: The binary's version comes from ldflags, then the module; releases are built on owner-pushed `v*` tags that equal the plugin's version

**status**: proposed. **Accepted by**: nobody yet (agent's choice, T-005).

**Context**: an adopting repository needs one install path for the binary and a way to say which binary it runs. `plugin.json` pins `"version"`, and Claude Code keeps a pinned plugin on its cached copy until that string changes.

**Decision**:

- `factory version` prints the `-ldflags -X main.version` value, else the module version Go embedded (a tag for `go install …@vX`, a VCS pseudo-version for `make build`), else `dev`.
- `make dist` builds `dist/factory_<os>_<arch>` for darwin/arm64 and linux/amd64, with `CGO_ENABLED=0`, `-trimpath` and the version from `git describe`.
- `.github/workflows/release.yml` builds and uploads those binaries to a GitHub release when a `v*` tag is pushed. It refuses a tag that is not `v` plus `plugin.json`'s `version`.
- Only the owner pushes release tags; no session does.

**Consequences**:

- A release is: bump `plugin.json`, merge, then tag.
- Installed plugin and binary versions line up whenever a release is installed.
- Other platforms, checksums, signing and package managers are later items.

**Supersedes**: nothing.

## Verification

- Each stage: `make check` green (lint, all tests including `tools/process/architecture_test.go`, build), and `go test -count=1 ./cmd/factory -run 'TestVersion|TestPluginDir|TestDist' -v` for that stage's test.
- Stage 1, by hand:
  - `make build && bin/factory version` prints a `v0.0.0-…` pseudo-version.
  - `go build -buildvcs=false -o /tmp/f ./cmd/factory && /tmp/f version` prints `dev`.
  - `go build -ldflags "-X main.version=v1.0.0" -o /tmp/f ./cmd/factory && /tmp/f version` prints `v1.0.0`.
- Stage 2, by hand:
  - `go install ./cmd/factory`, then `env -u FACTORY_PLUGIN_DIR $(go env GOPATH)/bin/factory --repo . step T-005 --step plan` on a machine without the plugin installed fails at once, naming `FACTORY_PLUGIN_DIR`, and no worktree or session appears.
  - After `/plugin marketplace add GermanDZ/software-factory` and `/plugin install software-factory@software-factory`, the run log line, or the `--plugin-dir` in `ps` while the session runs, shows `~/.claude/plugins/cache/software-factory/software-factory/0.1.0`.
  - Do not let that session spend money: interrupt it, or point `PATH` at a fake `claude`.
- Stage 3, by hand:
  - `make dist && file dist/*` shows a Mach-O arm64 and an ELF x86-64 binary.
  - `dist/factory_darwin_arm64 version` prints the `git describe` version.
  - `actionlint .github/workflows/release.yml`, if it is installed; otherwise review reads it.
  - No tag is pushed by the session.

## For the build session

- **Don't define `TestMain`, or the helpers `clone`, `sh`, `write`, `item` and `factory`, in `cmd/factory`.** `fix/BUG-002-malformed-item-reported` adds them in `main_test.go`, and a second `TestMain` in the package will not compile once it merges. Give this item's helpers their own names (for example `buildFactory`, `installFixture`, `runFactory`), each test building its own binary. If BUG-002 has merged by the time you build, reuse its helpers and `bin` where they fit; stage 1 and stage 3 still need their own builds, with ldflags, `-buildvcs=false` and `make dist`.
- **A plain `go build` is not "dev".** Go 1.26 stamps the module version from git; only `-buildvcs=false` (or no repository) gives `(devel)`.
- **Clear the child's environment explicitly.** The owner's shell may have `FACTORY_PLUGIN_DIR` or `CLAUDE_CONFIG_DIR` set, and `$HOME/.claude/plugins` is real on a dev machine. Build `cmd.Env` from a filtered `os.Environ()`, with `HOME` set to a temp directory. `git` in the fixture needs a local `user.name`/`user.email`, because `HOME` no longer has a global config.
- **`-ldflags -X` on a variable that doesn't exist does nothing, silently.** Stage 3's test checks the printed version for that reason. Keep the variable named `main.version`.
- **`make dist` from a test:** run it with `-C` on the repository root (`../..` from `cmd/factory`) and override `DIST`. Never write the checkout's `dist/` from a test. `-s -w` strips symbols but keeps build info, so `debug/buildinfo.ReadFile` still works.
- **Verify the plugins-root variables against the docs again at build time.** `CLAUDE_CODE_PLUGIN_CACHE_DIR` is in the loading reference; `CLAUDE_CONFIG_DIR` was not confirmed (check https://code.claude.com/docs/en/env-vars). If it isn't real, drop that step and say so in D-NNN-a.
- **Plugins can ship executables in `bin/`**, which Claude Code puts on the Bash tool's `PATH` (manifest reference, "Standard layout"). This repository's `/bin/` is gitignored, so the installed plugin carries no binary. Keep it that way: committing `bin/factory` would put one platform's binary on every user's `PATH`, and claude.ai and Cowork refuse to install a plugin that has `bin/`. Shipping the binary inside the plugin is a later decision, not this item.
- **Decisions are append-only.** `D-004.md:19` says "until T-005"; leave it. Fix the views, `gotchas.md` and the README instead.
- **No session pushes a `v*` tag.** That would publish a release. The workflow is proven by review and by the owner's first tag.
