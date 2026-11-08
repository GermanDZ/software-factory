# Physical view

Where the factory runs, on what, and what it touches. Everything runs on the owner's machine, from a checkout; the only remote pieces are the git remote, the forge's API through `gh`, the Claude API through `claude`, and CI.

## Deployment at a glance

```mermaid
flowchart LR
    subgraph Owner machine
        direction TB
        FCO["software-factory checkout<br/>bin/factory, skills/, agents/, .claude-plugin/"]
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
    CI["GitHub Actions<br/>make check"]

    FCO -- "factory --repo" --> MAIN
    FCO -- "--plugin-dir" --> CL
    MAIN --- GITDIR
    MAIN --- WT
    FCO --> GIT --> ORIGIN
    FCO --> GH --> ORIGIN
    FCO --> CL --> API
    CL -- "works in" --> WT
    ORIGIN --> CI
```

## The pieces

| Piece | Where | Notes |
|---|---|---|
| The binary | `bin/factory` in the factory checkout, built with `make build` | Runs against any repository with `--repo`. A `go install`ed binary has no plugin directory unless `FACTORY_PLUGIN_DIR` is set (T-005). |
| The plugin | The factory checkout itself (`.claude-plugin/plugin.json`, `skills/`, `agents/`) | Passed to every session as `--plugin-dir`; installed in Claude Code for sessions run by hand. One copy serves every repository: no adopting repository holds the skills. |
| The repository's main checkout | Wherever the owner cloned it | The engine reads only its git objects and refs (the base, `origin/main` here, and branches). Its working tree matters only to `inception`, which runs there. |
| Item worktrees | `../<repo>-worktrees/<ID>` (`session.worktrees`) | Created by the runner or by a session; reused as found. One item, one worktree. |
| The run log and transcripts | `<git common dir>/factory/` | Shared by all worktrees of the repository; never committed; lost with the clone. |
| `git` | `PATH` | Every read and every claim. Needs `user.name` and `user.email` for sessions that commit. |
| `gh` | `PATH`, logged in | Pull-request lookups for `shipped`, `filing` and merged or closed branches; sessions use it to open pull requests. Optional with `--offline` or `forge: none`. |
| Path tools | `factory-tool-<name>` executables in an absolute `PATH` directory | The operator's choice, like `--allow-cmd`: picked up by `factory tools` and `factory <name> <ID>` with no adapter change; run as `<file> <ID>`, no shell. The adapter's override of the same name wins; factory's own commands win over both (D-012). |
| `claude` | `PATH` (`Runner.Claude`) | Headless sessions, `--output-format json`. Cost is charged to the owner's account; `session.max_budget_usd` and `run --budget` bound it. |
| The remote | `origin`, GitHub here | Branches are claims; the adapter's `base` (`origin/main` here) is the ref the engine and the adapter are read from. |
| CI | `.github/workflows/check.yml`, `ubuntu-latest`, Go from `go.mod` | `make check` on pushes to `main` and on pull requests; full history fetched, git identity set for the tests' temp repositories. |

## Trust boundaries

- **The adapter is repository content.** Any merged branch can change `.claude/factory.yml`, so it cannot widen what a session may do: the permission mode must be one Claude Code supervises, and `allowed_tools` may only name scoped rules for commands on `runner.SafeCommands` (make, go, gofmt, git, npm, cargo, mvn, gradle, ls, cat, grep, mkdir). Anything wider is the operator's flag, `--allow-cmd`.
- **A tool override is repository content run by `factory <tool> <ID>`**, which the operator or a session runs; the engine never runs one on its own (that is T-014's to decide). A session's brief shows the override's own command, so Claude Code's permission check sees what runs. Values the repository does not control line by line (a pushed branch's name) reach the line only through a safe character set, else the run is refused; through `FACTORY_*` they are data (D-012).
- **The operator is whoever runs `factory`.** Flags and environment (`--allow-cmd`, `FACTORY_PLUGIN_DIR`, the `factory-tool-*` on `PATH`) are theirs and never read from the repository. A brief never names a path tool's file, only `factory <name> <ID>`, so it stays the same on every machine.
- **The owner merges.** With `merge: owner` (this repository, D-004) no session merges; with `merge: self` a session merges only green work, and Claude Code's permission check still applies.
- **Sessions spend money.** Every session is bounded by its budget, every step by its retries, every run by `--max` and `--budget`.

## Repositories on the factory

| Repository | Adapter | Status |
|---|---|---|
| software-factory (this one) | `.claude/factory.yml` | Develops itself through the factory (D-004), M1 |
| kaze-webapp | `examples/kaze.factory.yml` | Adoption is M2, decided in that repository |
| studiolo | `examples/studiolo.factory.yml` | Adoption is M2, decided in that repository |

## For the next milestones

### Deployment invariants a change must not break

- **Nothing is vendored.** An adopting repository holds only its adapter; the process ships as the plugin.
- **No server, no database.** The factory is a CLI and files in git; the run log lives in the git directory.
- **The operator, not the repository, widens permissions.**
- **Works offline for reading.** `status --offline` and `forge: none` must keep working without the forge.

### Where new deployment pieces plug in

| To add | Plug in at |
|---|---|
| An installed binary beside the plugin (T-005) | `pluginDir` in `cmd/factory`; the plugin's install location |
| Another forge | A `state.PRLookup`, chosen from `forge` (see the [development view](development-view.md#extension-points)) |
| A command on the safe list | `runner.SafeCommands`, with a reason: it must not be a shell, an interpreter or a wrapper |
| CI for an adopting repository | That repository's own workflow; the factory adds no CI of its own to it |

### Known limits

- Single machine: two machines running `factory run` on one repository are coordinated only by pushed branches.
- The run log is per clone; cost and cycle time across machines need the logs gathered by hand (T-004 reports one clone).
- macOS and Linux are what is used; Windows is untested.
