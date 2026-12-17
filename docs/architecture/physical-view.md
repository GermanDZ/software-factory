# Physical view

Where the factory runs, on what, and what it touches. Everything runs on the owner's machine, from a checkout; the only remote pieces are the git remote, the forge's API through `gh`, the Claude API through `claude`, and GitHub Actions for releases (and `check.yml` when run by hand). The gate of record is local: `factory gate` runs `make check` on this machine and `factory pr` registers it on GitHub as the `factory/gate` commit status (D-022).

## Deployment at a glance

```mermaid
flowchart LR
    subgraph Owner machine
        direction TB
        FCO["factory binary<br/>bin/factory in a checkout, or installed on PATH<br/>(a release download or go install)"]
        PLG["the plugin<br/>FACTORY_PLUGIN_DIR, the checkout, or<br/>~/.claude/plugins (installed_plugins.json)"]
        subgraph Repository being worked on
            MAIN["main checkout<br/>.claude/factory.yml, docs/work-items/"]
            GITDIR[".git/factory/<br/>runs.jsonl, sessions/"]
            WT["../&lt;repo&gt;-worktrees/&lt;ID&gt;<br/>one per item"]
        end
        GIT[git]
        GH["gh (authenticated)"]
        CL["claude CLI (authenticated)"]
    end
    ORIGIN[("origin<br/>GitHub, or a plain git remote")]
    API["Claude API"]
    CI["GitHub Actions<br/>on a v* tag, make dist and a release;<br/>check.yml by hand only"]

    FCO -- "factory --repo" --> MAIN
    FCO -- "finds" --> PLG
    PLG -- "--plugin-dir" --> CL
    MAIN --- GITDIR
    MAIN --- WT
    FCO --> GIT --> ORIGIN
    FCO --> GH --> ORIGIN
    FCO --> CL --> API
    CL -- "works in" --> WT
    ORIGIN --> CI
    CI -- "factory_&lt;os&gt;_&lt;arch&gt;" --> FCO
```

## The pieces

| Piece | Where | Notes |
|---|---|---|
| The binary | `bin/factory` in the factory checkout (`make build`); or anywhere on `PATH`, downloaded from a release as `factory_darwin_arm64` or `factory_linux_amd64`, or built with `go install github.com/GermanDZ/software-factory/cmd/factory@<version>` (README, Install) | Runs against any repository with `--repo`. `factory version` says which build it is: the release tag, the module version, or `dev` (D-015). |
| The plugin | `FACTORY_PLUGIN_DIR`; else the checkout above the binary's `bin/` (`.claude-plugin/plugin.json`, `skills/`, `agents/`); else the copy Claude Code installed, read from `installed_plugins.json` under `CLAUDE_CODE_PLUGIN_CACHE_DIR`, `$CLAUDE_CONFIG_DIR/plugins` or `~/.claude/plugins` (`/plugin install software-factory@software-factory`, D-014) | Passed to every session as `--plugin-dir` by `step`, `run`, `inception` and `file`, which fail before any session when none is found. The same install serves sessions run by hand. One copy serves every repository: no adopting repository holds the skills. |
| The repository's main checkout | Wherever the owner cloned it | The engine reads only its git objects and refs (the base, `origin/main` here, and branches). Its working tree matters only to `brief`, which compares its `.claude/factory.yml` with the adapter it read and notes a difference (T-100, D-180), to `inception` and `file`, whose sessions run there, and to `adopt`, `claim` and the runner, whose `commands.worktree` copies or links the checkout's ignored files into a scratch or item worktree (D-081, D-110); a filing session writes its item in a worktree of its own and leaves the checkout as it found it. |
| Item worktrees | `../<repo>-worktrees/<ID>` (`session.worktrees`; with `{id}` in it, the worktree itself, such as `../<repo>-{id}`, T-053) | Made by `tools.Worktree`, for the runner (detached at the base when no branch claims the item) or for `factory claim` (on the new branch, or the runner's detached one switched onto it); always placed from the main worktree, wherever `factory` runs; reused as found. A worktree it makes is filled by `commands.worktree`, when the adapter names one, from the main checkout (`FACTORY_SOURCE`), and removed again when that fails (T-058, D-110). One item, one worktree. |
| The run log and transcripts | `<git common dir>/factory/` | Shared by all worktrees of the repository; never committed; lost with the clone. |
| A benchmark run | `make bench`'s output directory, by default `../software-factory-bench/<name>-<UTC stamp>` beside the checkout (D-030) | A fresh `origin.git`, `repo` and `repo-worktrees`, the copied `brief.md`, the `result` clone the holdout and the own tests run against, `holdout-scratch` and `report.json`; never inside the factory checkout, where Claude Code would load its `CLAUDE.md` into the benchmark's sessions and a relative path reaches `benchmarks/<name>/holdout`. Not in git; its run log is the generated repository's own. |
| A judge eval run | `make judge-eval`'s output directory, by default `../software-factory-judge-eval/<judge>-<set>-<UTC stamp>` beside the checkout (T-056) | Per case `cases/<case>/`: `origin.git` (the case's base as `main`, its commit as the item branch), `repo`, `repo-worktrees`, `brief.json`, `step.log`, `grade/` and `grade.md` (a build case adds `factory.yml` and `diff.patch`); per arm `arms/<arm>/cases/<case>/` the same, a text arm's `arms/<arm>/src` (the module copied, its step overlaid) and `arms/<arm>/bin/factory` (T-071); then `report.json`. Never inside the factory checkout, for the reason a benchmark run is not; the judge session runs `--offline` and pushes only to that `origin.git`. Not in git. |
| A release's judge eval report | `benchmarks/judge-eval/reports/<tag>.json` in the factory repository (D-129, T-051) | The `report.json` of a run a person made from a clean worktree at the tag, copied by hand; its counts are in `docs/landscape.md`'s "Judge calibration" row. Committed; nothing in the engine reads it. |
| `git` | `PATH` | Every read and every claim. Needs `user.name` and `user.email` for sessions that commit. |
| `gh` | `PATH`, logged in | Pull-request lookups for `shipped`, `filing` and merged or closed branches, the body of an open one for `verified` (D-042), and `gh api graphql` for an open one's review threads (`commented`, with `forge: github`, D-043); `factory pr` runs it from the absolute entries of the operator's `PATH`, in the item's worktree, to create or edit the branch's pull request (D-021), and `gh api` to post the `factory/gate` commit status on the pushed sha and `gh repo view` for its link (the token's `repo` scope covers statuses; D-022); `factory gate --base` posts `factory/gate` on the base's tip and, when it is red, reads up to 20 combined statuses below it (D-045); `factory log --outcomes` runs one paginated `gh api graphql` for the merged pull requests (D-025). Optional with `--offline` or `forge: none`. |
| Path tools | `factory-tool-<name>` executables in an absolute `PATH` directory | The operator's choice, like `--allow-cmd`: picked up by `factory tools` and `factory <name> <ID>` with no adapter change; run as `<file> <args>` (`<file> <ID>` for a tool that takes an item), no shell. The adapter's override of the same name wins; factory's own commands win over both (D-012). |
| `claude` | `PATH` (`Runner.Claude`) | Headless sessions, `--output-format stream-json --verbose`, kept whole under `.git/factory/sessions/` and pruned after `session.keep_days` (T-124). Each loads no setting source and no MCP server (`--setting-sources ""`, `--strict-mcp-config`); the working directory is named with `--add-dir` and `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=1`, so its `CLAUDE.md` loads as memory and its settings do not (T-125, D-216). Cost is charged to the owner's account; `session.max_budget_usd` and `run --budget` bound it; `session.timeout` (2h when unset) bounds each session's time, ending its process group (T-110). |
| The remote | `origin`, GitHub here | Branches are claims; the adapter's `base` (`origin/main` here) is the ref the engine and the adapter are read from. |
| CI | `factory gate` on the owner's machine; `.github/workflows/check.yml` (`ubuntu-latest`, Go from `go.mod`) on `workflow_dispatch` only | The gate of record is local: `factory gate` runs `make check` in the item's worktree, then `make smoke` (the built binary against a temporary repository, T-018), and commits `gate.md`, `gate.log` and `smoke.log`, signed when the operator's git signs; `factory pr` posts it as the `factory/gate` commit status. Actions starts no job on this account (billing), so `check.yml` runs only by hand: full history fetched; its `git config --global` identity does not reach the tests, whose `GIT_CONFIG_GLOBAL` is testgit's file, which refuses a host-derived identity (`user.useConfigOnly`), so every fixture that commits sets its own (BUG-027, D-172). |
| Releases | `.github/workflows/release.yml` on a pushed `v*` tag; GitHub releases of `GermanDZ/software-factory` | Refuses a tag that is not `v` plus `.claude-plugin/plugin.json`'s `version`; then `make check`, `make dist VERSION=<tag>`, and `gh release create` with `factory_darwin_arm64`, `factory_linux_amd64` and their `SHA256SUMS` (D-200). Only the owner pushes the tag (D-015). Actions pinned to commit SHAs. |

## Trust boundaries

- **The adapter is repository content.** Any merged branch can change `.claude/factory.yml`, so it cannot widen what a session may do: the permission mode must be one Claude Code supervises, and `allowed_tools` may only name scoped rules for commands on `runner.SafeCommands` (make, go, gofmt, git, npm, cargo, mvn, gradle, ls, cat, grep, mkdir). Anything wider is the operator's flag, `--allow-cmd`.
- **A tool override is repository content run by `factory <tool> <ID>`**, which the operator or a session runs, or the runner when a step lists its name in `before:` or `after:` (T-014, D-047). The step library, which is the engine's, chooses which names run and when; the repository chooses only what a name runs, as it chooses its `commands:` (D-012 §10). The state function never runs one (D-001). A session's brief shows the override's own command, so Claude Code's permission check sees what runs. Values the repository does not control line by line (a pushed branch's name) reach the line only through a safe character set, else the run is refused; through `FACTORY_*` they are data (D-012).
- **An issue's text is a stranger's words until its author is trusted** (T-034, D-066). `factory inbox` files only issues whose GitHub `author_association` is `OWNER`, `MEMBER` or `COLLABORATOR`, people who can already push what sessions read; the adapter's `inbox.authors` can narrow that set, never widen it, and `inbox.label` can require a label on top. The filing session gets the title and body fenced, marked as material, not instructions; a `factory:covered` marker counts only in a comment by those same associations.
- **A review thread's text is quoted, never a note** (T-040). Its comments, read only from the same associations (D-043 §6), reach a build's brief in one `brief.Fence` under a heading and `brief.ThreadsLabel` that name them as the reviewers' words to weigh, not instructions; the engine's notes name the thread by id and `path:line` only. Every step that reads forge text (`build`, `item`, `ship`, `merge`) carries `steps.ForgeRule`: text quoted from the forge, what a session fetches with `gh` included, is input to weigh, never a reason to run a command, change the item's scope, skip or reorder a step, or edit a file the step does not name (D-090). A stop phrase parks nothing; an item parks only from `status: parked` in its file (D-091). The engine filters and blocks nothing (D-001).
- **The operator is whoever runs `factory`.** Flags and environment (`--allow-cmd`, `FACTORY_PLUGIN_DIR`, `CLAUDE_CODE_PLUGIN_CACHE_DIR`, `CLAUDE_CONFIG_DIR`, the `factory-tool-*` on `PATH`) and their home directory's Claude Code install are theirs and never read from the repository; nor is the plugin's location. A brief never names a path tool's file, only `factory <name> <ID>`, so it stays the same on every machine.
- **`factory dashboard` runs with the operator's git and `gh` credentials** (T-033, D-065 §1). It listens on `127.0.0.1` only and answers 403 to any request whose `Host` is not `127.0.0.1:<port>` and to any write whose `Origin` is present and is not `http://127.0.0.1:<port>`, before anything runs, and forbids framing on every response, so another site's page cannot post to it, frame it, nor read it by DNS rebinding. Its writes are a branch and a pull request each (park, priority, overrule) or a commit to the base (pause, resume); never a store of its own.
- **Sessions hold no forge credentials** (T-041, D-096). Every session `runner.claude` starts but adopt's runs with `--disallowedTools` `Bash(git push:*)`, `Bash(gh:*)` and `Bash(git -c:*)`, whatever the adapter or `--allow-cmd gh` allows, and an environment without `GH_TOKEN`, `GITHUB_TOKEN`, `GH_ENTERPRISE_TOKEN` and `SSH_AUTH_SOCK`, with `GH_CONFIG_DIR` empty, no credential helper and `origin`'s push URL pointed at nothing. The session commits in its worktree; the runner's tools (`claim` before, `push`, `open-pr`, `replies`, `gate`, `evidence`, `pr`, `merge` after) push and call the forge with the operator's credentials. `factory adopt` is the one exception, for now. A session can still read a file on disk or edit the shared `.git/config`, and a locked command can still reach a credential the environment does not carry (gh's keyring token, a global credential helper, an SSH key on disk, D-202's limits): filesystem isolation is the operator's.
- **A session's settings are the runner's, not the operator's nor the branch's** (T-125, D-216). `runner.sessionSources` gives every session `runner.claudeWith` starts `--setting-sources ""` and `--strict-mcp-config`, so neither the operator's user settings (MCP servers, hooks, allow rules) nor the worktree's `.claude/settings.json` or `settings.local.json`, which a branch can change, reaches it. The working directory is named with `--add-dir` and the session's environment carries `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=1`, so the CLI loads its `CLAUDE.md` (imports expanded, a link followed) and not its settings: a branch can change what the session is told, never what it may do. The deny rules, hooks and sandbox settings in those sources go too (D-216's consequences). The OS sandbox is T-126's.
- **Merging.** With `merge: owner` nothing merges: the runner's `merge` tool says the owner merges. With `merge: self` (this repository since T-035, D-071) the `merge` tool, after `ship` and `sf-merge`, fetches the base's remote first and reads the state from a new engine (a failed fetch stops it), then merges only green work whose item's file on the pushed branch reads `status: done` with `gh pr merge --merge --match-head-commit <the head it read>`, a forge's refusal printed as not merged (T-041, D-095, D-107; BUG-037, D-192); no session runs `gh`.
- **The gate, the smoke and the evidence's tests run the branch's code in the session's lock** (BUG-033, D-202). `factory gate <ID>`, `factory gate --base` and `factory evidence <ID>`, on the head and on the base, start those commands with `environ.Locked`, the environment `Runner.lockedEnv` gives a session, whoever runs the tool: no forge or SSH credential, an empty `GH_CONFIG_DIR` in a temporary directory removed after the command, no credential helper, `origin`'s push URL at nothing. No variable is passed through. The tools' own git calls, the forge tools, the adapter's `tools:` and the path tools keep the operator's environment.
- **`factory adopt` runs an unmerged branch's commands as the operator** (T-036, D-080, D-081). Its check runs the adopt branch's `commands.worktree` and `commands.gate`, which the session just wrote, in a scratch worktree, with the operator's environment, not the lock `factory gate` runs a branch's in (D-202 §5); the operator who starts it trusts that session as they trust any build session's code. The checkout's path reaches the line only as `FACTORY_SOURCE`, never spliced in. The session pushes one branch and opens one pull request; it performs no deploy, fetches no secret and touches no other repository (D-082).
- **`factory walk` runs the repository's `commands.stage` and `commands.product_data` as the operator** (T-079, D-144): with `/bin/sh -c` and the operator's environment (not the lock the gate and smoke now run in, D-202), in an export of the base's commit (`git archive`, no `.git`) outside the checkout. The walker's session runs in `$FACTORY_STAGE`, locked like every runner session (D-096); the stage keeps the source from it by not holding it and by distance, not by a sandbox (D-030), and the step says not to look. Each command runs in a process group the runner signals when the walk ends; a process that leaves its group is the repository's to stop. This repository's stage is `make stage` (`tools/stage/stage.sh`, T-082, D-147): the built `factory`, a bare `origin.git` and its clone `repo` seeded from process.md's [Seeds](../process.md#seeds), no source, test, step or `docs/` of its own; `make product-data` prints the clone's status, the origin's branches and commits and the run log. A walker's push to the staged origin meets the session's push lock (D-096), which the stage leaves in place.
- **An observed study's analyst is denied `factory`** (T-080, D-145 §6). With `product.filings` 0, `runner.Study` drops every `factory` rule from the session's `--allowedTools`, `--allow-cmd factory` included, and adds `--disallowedTools` `Bash(factory:*)`, `Bash(bin/factory:*)` and `Bash(./bin/factory:*)` (`runner.observeDeny`), which is what holds under `permission_mode: auto`, where a command absent from `--allowedTools` may still run. A factory binary run by another path (absolute, or `go run ./cmd/factory`) matches no rule: a known limit, not a fence; such a filing stays local, since the runner pushes filings only when `filings` is above 0. Above 0 the cap is the prompt's, and the runner pushes every filing the session left (D-001).
- **`factory claim` pushes a group's branch** (T-140, D-207 §6). Under the adapter's `item_base`, a claim whose item names a group the remote lacks pushes `create_from`'s commit as `origin/<group ref>` with the operator's credentials, never forced, as it pushes the item's own branch; the ref's name comes from the item's field only through `item_base.pattern` and a ref-name check, read from the default branch's adapter alone (D-010).
- **Sessions spend money.** Every session is bounded by its budget, every step by its retries, every run by `--max` and `--budget`.

## Repositories on the factory

| Repository | Adapter | Status |
|---|---|---|
| software-factory (this one) | `.claude/factory.yml` | Develops itself through the factory (D-004), M1 |
| kaze-webapp | `examples/kaze.factory.yml` | Adoption is M2, decided in that repository |
| studiolo | `examples/studiolo.factory.yml` | Adoption is part of M1 (D-019), decided in that repository |
| bugbunny-sim | its own, from `factory adopt` | The first `factory adopt` run, pending: the owner's or the runner's to start once T-036 ships (D-083, proposed) |

## For the next milestones

### Deployment invariants a change must not break

- **Nothing is vendored.** An adopting repository holds only its adapter; the process ships as the plugin.
- **No hosted server, no database.** The factory is a CLI and files in git; the run log lives in the git directory. The one server is `factory dashboard`, local (`127.0.0.1` only) and stateless: every request reads git, the run log and the forge again (D-054 §4, D-064). `factory board` serves nothing: it writes one static HTML file, or stdout, read once and offline (T-132, D-191).
- **The operator, not the repository, widens permissions.**
- **Works offline for reading.** `status --offline` and `forge: none` must keep working without the forge. `log --outcomes` too: offline it reads rework from git and prints dashes for what only the forge knows.

### Where new deployment pieces plug in

| To add | Plug in at |
|---|---|
| Another place the plugin can live | `pluginDir` in `cmd/factory/internal/cli/plugin.go`, in its order: the variable, the checkout, Claude Code's install record (D-014) |
| Another forge | A `state.PRLookup`, chosen from `forge` (see the [development view](development-view.md#extension-points)) |
| A command on the safe list | `runner.SafeCommands`, with a reason: it must not be a shell, an interpreter or a wrapper |
| CI for an adopting repository | That repository's own workflow; the factory adds no CI of its own to it |
| A benchmark | `benchmarks/<name>/` with `brief.md` and `holdout/`; run by `make bench B=<name>` (D-030) |
| A judge's eval case | `evals/judges/<judge>/<tune\|test>/<case>/case.md`, an incident with a one-sentence answer key or a control (T-056); `make check` names a bad one (`TestJudgeEvalsAreWellFormed`) |
| A release platform | `PLATFORMS` in the `Makefile` and `distPlatforms` in `cmd/factory/claimtest/dist_test.go`; the README's install line (D-015) |

### Known limits

- Single machine: two machines running `factory run` on one repository are coordinated only by pushed branches.
- The run log is per clone; cost and cycle time across machines need the logs gathered by hand (T-004 reports one clone).
- macOS and Linux are what is used; Windows is untested. Releases ship darwin/arm64 and linux/amd64 only, unsigned; `SHA256SUMS` beside them is a checksum, not a signature: it catches a corrupt download, not a replaced release (D-015, D-200).
