# Development view

Where the code lives, what depends on what, how it is built, generated and tested. One Go module, `github.com/GermanDZ/software-factory`, one binary, and a Claude Code plugin whose skills are generated from the same step files the binary embeds.

## Repository layout

```
cmd/factory/            the CLI: flags, commands, output; wires the packages
internal/adapter/       reads .claude/factory.yml and fills defaults
internal/items/         reads work items from a directory or a git ref; sorts them
internal/state/         the graph and the derivation of each item's state
internal/brief/         renders one step for one item
internal/tools/         the deterministic tools steps call by name, and the adapter's overrides
internal/runner/        starts claude -p sessions, judges them by state, retries, logs
internal/outcome/       what happened to each done item's pull request, and the fixes after its merge
steps/                  the step library (*.md, embedded) and the skill generator
skills/<skill>/SKILL.md generated from steps/; never edited by hand (D-002)
agents/                 hand-written agents (sf-ac-reviewer)
.claude-plugin/         plugin.json and marketplace.json: this checkout is the plugin
examples/               adapters for kaze-webapp and studiolo
tools/process/          this repository's own conformance tests (not part of the engine)
tools/bench/            make bench: runs a pinned benchmark into a directory outside the checkout (T-016)
docs/                   vision, design, process, architecture, decisions, work items, gotchas
.claude/factory.yml     this repository's own adapter (D-004)
Makefile                build, test, lint, check, skills, roadmap, next-id, dist, bench
.github/workflows/      check.yml: make check, on workflow_dispatch only (the gate of record is factory gate, D-022);
                        release.yml: make dist and a GitHub release on a v* tag (D-015)
```

## Package map

| Package | Holds | Main types and functions |
|---|---|---|
| `cmd/factory` | The CLI. Parses flags, loads the adapter (`loadAdapter`: `--config`, else `adapter.FromBase`, else the checkout), builds the engine, dispatches the command (a name that is none of its own `commands` and a tool's runs that tool), prints tables or JSON. Finds the plugin for the commands that start sessions (`pluginDir`, `cmd/factory/plugin.go`, D-014). Prints its own version (`versionString`). | `run`, `commands`, `loadAdapter`, `withPlugin`, `pluginDir`, `pluginsRoot`, `installedPlugin`, `versionString`, `report`, `print`, `printTools` |
| `internal/adapter` | The adapter's schema and defaults, and where the trusted copy is: origin's default branch, then once the base it names; a base is checked as a ref before git reads it (D-010). Uses git, no other package. | `Adapter`, `Session`, `Load`, `Parse`, `Resolve`, `DefaultPath`, `FromBase`, `DefaultBranch`, `CheckRef`, `ErrNone`, `Adapter.WorktreePath` |
| `internal/items` | Work-item frontmatter: parse, load from a directory or a ref, sort. A file that does not parse is returned in `Broken` beside the good items, never as the load's error. | `Item`, `Item.Criteria`, `Broken`, `Load`, `LoadRef`, `Parse`, `Sort`, `Priorities`, `MilestoneRank` |
| `internal/state` | The graph and the derivation. Reads git and the forge; writes nothing. | `Name`, `Names`, `Skills`, `State`, `Engine`, `New`, `Engine.Of`, `All`, `NextReady`, `Ref`, `Show`, `FileSize`, `OnlyItemsChangedSince`, `CriterionPattern`, `PRLookup`, `GitHubPR` |
| `internal/brief` | One brief: the step's body rendered with the adapter, the item's standing, the item, plan, cited items and decisions. | `Brief`, `Part`, `File`, `Build`, `Ctx`, `Heading`, `MaxDecisions` |
| `internal/tools` | The deterministic tools (D-007, D-012): how `{{tool "name" args…}}` renders (`factory <name> …`, or an override's own line only when it takes no arguments and reads no `$FACTORY_*` or `$1`); the registry (the adapter's override, else a `factory-tool-<name>` on the path, else the built-in; factory's own commands shadow any of them) and its listing; running one with its arguments (`Args`: one known item by default, or the built-in's own check, which an override or path tool of that name takes too), in the item's worktree or the main worktree. An override's placeholders expand only to safe values, else it is refused; its arguments reach it as `$1…`. Item values come from the engine it is handed; it asks git only where the main worktree is, and built-ins run git through `git.go`, each value its own argument. | `Vars`, `Expand`, `Render`, `Tool`, `Source`, `Env`, `Args`, `ItemArgs`, `ArgsOf`, `Environ`, `Registry`, `New`, `Listed`, `List`, `Run`, `IDRe`, `PathPrefix`; `Worktree` (`worktree.go`, the one way an item's worktree is made, for the runner and `claim`); `ClaimBranch`; the built-ins `noop` (`noop.go`), `next-id` (`nextid.go`), `new` (`new.go`, `templates/`), `claim` (`claim.go`, with `setStatus` in `frontmatter.go`), `done` (`done.go`, with `itemWorktree`, the check every committing tool makes), `gate` (`gate.go`, `GateRecord`), `evidence` (`evidence.go`, `Evidence`, `EvidenceRow`) and `pr` (`pr.go`, with the write side of the forge, `Forge`, `Shipment`, `GateStatus`, `github` and `none`, in `forge.go`); overrides (`shell.go`), path tools (`path.go`, `scanPath`); `git`, `remoteOf`, `worktrees`, `mainWorktree`, `commitFile`, `commitFiles`, `signedCommit`, `dirtyTracked` (`git.go`) |
| `internal/runner` | Sessions: the item's worktree (through `tools.Worktree`), the `claude -p` command line, the permission check, retries, the run log and its report, `run` and `inception`. | `Runner`, `Runner.Step`, `Run`, `Inception`, `Entry`, `Tokens`, `Result`, `SafeCommands`, `checkSession`, `ReadLog`, `Report`, `Totals`, `Row` |
| `internal/outcome` | `factory log --outcomes` (T-019, D-025): a row per item the base holds as done, its merge (the first first-parent commit of the base at which its file reads `status: done`), the merged pull request whose merge commit is that one (or the next first-parent one that is), hours from opening to merge, commits after opening, the `fix` commits after the merge that name the item, and whether its tests verdict at the merge reads pass; `Sum` gives merged as opened and reworked, each split by that verdict. Reads git and, through `Forge`, one paginated `gh api graphql` call; writes nothing. | `Row`, `Fix`, `PR`, `Forge`, `GitHub`, `Rows`, `Reworks`, `Sum`, `Totals`, `Split`, `Count`, `Note` |
| `steps` | The step library, embedded (`//go:embed *.md`); parsing and validation; rendering for a brief (`Ctx`) or a skill (`SkillCtx`), with `{{tool "name" args…}}` through `Ctx.Tool`. | `Step`, `All`, `Get`, `Ctx`, `SkillCtx`, `Step.Render`, `Step.SkillFile` |
| `tools/bench` | `make bench`'s tool (T-016, D-030), a `package main` of this repository, not of the engine: refuses an output directory inside the checkout or not empty (`outDir`, `checkouts`), makes a bare origin seeded on `main` and its clone (`newRepo`), copies only the benchmark's `brief.md`, runs the `factory` binary's `inception` and then `--offline run` with the budget inception left (`inceptionCost`, read through `runner.ReadLog`); then clones the result, runs the holdout from outside it and parses its TAP (`runHoldout`, `parseTAP`), runs the result's gate and counts a Go module's tests (`ownTests`, D-031), and writes `report.json` and the table from `runner.Report` and `runner.Totals` (`report.go`: `Report.fold`, `write`, `print`), exiting 0 once the report is written (D-032). Imports `runner` and `adapter`. | `bench`, `outDir`, `checkouts`, `resolve`, `newRepo`, `inceptionCost`, `readLog`; `Report`, `OwnTests`, `Holdout`, `Check`, `parseTAP`, `runHoldout`, `ownTests` (`report.go`) |
| `tools/process` | Test-only package: work items, decisions and the architecture views conform to [process.md](../process.md). | `TestWorkItemsAreWellFormed`, `TestDoneItemsCriteriaAreNamedByTests`, `TestDecisionsAreWellFormed`, `TestProcessDoc`, `TestReadFirstSets`, `architecture_test.go` |

## Package dependencies

```mermaid
flowchart TD
    CLI[cmd/factory] --> ADP[internal/adapter]
    CLI --> STATE[internal/state]
    CLI --> BRIEF[internal/brief]
    CLI --> RUN[internal/runner]
    CLI --> TOOLS
    CLI --> OUT[internal/outcome]
    OUT --> STATE
    OUT --> ITEMS
    STATE --> ADP
    STATE --> ITEMS[internal/items]
    BRIEF --> STATE
    BRIEF --> STEPS[steps]
    BRIEF --> TOOLS[internal/tools]
    TOOLS --> ADP
    TOOLS --> STATE
    TOOLS --> ITEMS
    TOOLSTEST[tools tests] -.-> STEPS
    RUN --> ADP
    RUN --> STATE
    RUN --> BRIEF
    RUN --> STEPS
    RUN --> TOOLS
    STEPSTEST[steps tests] -.-> STATE
    PROC[tools/process tests] -.-> ITEMS
    PROC -.-> STATE
    PROC -.-> ADP
    PROC -.-> STEPS
```

Dependencies point one way: `adapter`, `items` and `steps` know nothing of the rest; `state` uses the first two; `tools` uses `adapter`, `items` and `state` (its tests import `steps`, to hold the plan template to the plan step's sections); `brief` adds `steps` and `tools`; `runner` uses all of them, `tools` for the item's worktree; `outcome` uses `state` and `items`; `cmd/factory` wires them. `steps` depends only on `yaml` and `text/template`; its tests import `state` to check the graph (`TestStepsMatchTheGraph`). External modules: `gopkg.in/yaml.v3` only.

### Commands and the code behind them

| Command | Code |
|---|---|
| `factory status [--all]` | `state.Engine.All`; without `--all` only items with a branch or waiting on the owner |
| `factory state <ID>` | `state.Engine.Of` |
| `factory next` | `state.Engine.NextReady` |
| `factory brief <ID> [--step S]` | `brief.Build` |
| `factory step <ID> [--step S]` | `withPlugin`, then `runner.Runner.Step` |
| `factory run [--max N] [--budget USD]` | `withPlugin`, then `runner.Runner.Run` |
| `factory inception <brief.md>` | `withPlugin`, then `runner.Runner.Inception` |
| `factory log --outcomes` | after `loadAdapter` and `state.New` like the other read commands (plain `log` returns before them): `outcome.Rows` over the engine's base, with `outcome.GitHub` as the forge only when online and `forge: github`; prints `ITEM PR HOURS AFTER TESTS REWORKED`, the totals of `outcome.Sum` (`splitLine`) and the floor note (`outcome.Note`); `--json` (or the global `--json`) prints `{rows, totals, note}`; a forge that fails is `factory: pull requests not read: …` on stderr and dashes, exit 0; `--raw` with it is a usage error (T-019, D-025) |
| `factory log [--raw] [--json]` | `runner.ReadLog`, `runner.Report`, `runner.Totals` over `runner.Runner.LogPath`, one row per item (D-013); `--json` (or the global `--json`) prints the rows as a JSON array; `--raw` prints the file as is; no log yet is an empty report |
| `factory tools [--json]` | `tools.New`, `tools.Registry.List`; the adapter only, no engine |
| `factory <tool> <args>` | `tools.New`, `tools.Run`: any name that is none of the above and a tool the registry knows; the arguments `tools.ArgsOf` gives it, one known item unless a built-in of that name says otherwise; a wrong count prints `usage: factory <tool> …` |
| `factory next-id <PREFIX>` | the built-in `next-id` (`internal/tools/nextid.go`): fetches the base's remote (a failure is a warning), then prints the next free id over every local and remote ref's items and decisions, every branch name and every worktree on disk (T-012, D-018) |
| `factory new item\|plan\|decision <ID> [<title>]` | the built-in `new` (`internal/tools/new.go`, templates embedded from `internal/tools/templates/`): writes `<items_dir>/<ID>.md` (from `<items_dir>/_TEMPLATE.md` as the base holds it, else the built-in copy; the template's id replaced, `status: pending`, the title), `<items_dir>/<ID>/plan.md` (the plan step's sections) or `<decisions>/<ID>.md` (`proposed`, today's date) into the checkout `factory` runs in; refuses a known item, an unknown plan's item, a decisions file, and any file already there; never commits; prints the path (T-012, D-018 §5) |
| `factory claim <ID>` | the built-in `claim` (`internal/tools/claim.go`): fetches the base's remote and reads the item again; a branch that claims it is reported (`claimed: <branch> (<state>), worktree <path\|none>`) and left as it is, but pushed with `-u` when only this clone has it; otherwise it refuses a `done` or `parked` item and a kind outside feature, bug, chore, makes `ClaimBranch` from the base with no upstream in `tools.Worktree` (or switches the runner's detached worktree onto it; one on another branch is refused), sets `status: in-progress`, commits `docs(<ID>): claim` (empty when the status already says so, and limited to the item file either way, so the claim always holds a commit the base lacks and nothing else staged, D-020) and pushes with `-u`; never switches, resets or commits in the main worktree (T-012, D-018 §4) |
| `factory done <ID>` | the built-in `done` (`internal/tools/done.go`): in the item's worktree only (`itemWorktree`: a branch claims the item, `WorktreePath` exists, git registers it, and its `HEAD` is that branch), and only when the item's file has no uncommitted change, sets `status: done` and commits `docs(<ID>): done`; already `done` is reported with no commit; never pushes (T-012, D-018 §6) |
| `factory gate <ID>` | the built-in `gate` (`internal/tools/gate.go`): in the item's worktree only (`itemWorktree`) with no modified tracked file, and only with `commands.gate`; fetches the base's remote, merges the base (a conflict is aborted and recorded nowhere), runs the gate with `/bin/sh -c` there and commits `<items_dir>/<ID>/gate.md` with the full output beside it as `gate.log` in one commit (`chore(<ID>): gate <result> at <sha7>`, a plain `git commit`, so it signs when the operator's git does); gate.md records the tree, the host, the log's sha256 and whether its commit is signed (`signedCommit`); then `commands.smoke`, when set, runs the same way whatever the gate's result, recorded in gate.md's `smoke_*` fields and `## Smoke` section with its full output as `smoke.log` in the same commit (`, smoke <result>` in the subject), or `smoke_result: none` and a sentence saying none is declared; both commands run with `WaitDelay` so a child left holding the output pipe does not hang the gate; exit 1 on a red gate command, record committed, whatever the smoke did; a record commit that fails (signing) is git's error and records nothing; never pushes (T-013, D-021, T-022, D-022 §5 to §7, T-018, D-033) |
| `factory evidence <ID>` | the built-in `evidence` (`internal/tools/evidence.go`): in the item's worktree with no modified tracked file; one row per `AC-n` of the item at `HEAD`, its tests by `git grep` of `state.CriterionPattern` over `test_globs`, and the result of `commands.test` with `{paths}`/`{packages}` filled (each distinct line once; an unsafe path is not run); and an `On base` column (`internal/tools/onbase.go`): the same lines run in a detached scratch worktree (`os.MkdirTemp`) at `git merge-base HEAD <base>` with every file at `HEAD` matching `test_globs` checked out over it, `green`, `red (fails)`, `red (does not build)` (split by `commands.test_build` when set) or `red (fails or does not build)`, removed with `git worktree remove --force` and `prune` on every path out; prints the table, the criteria green on the base and the column's limits; exit 1 when a row's head result is not `pass`, never by the base column (T-013, D-021 §3; T-017, D-023) |
| `factory pr <ID>` | the built-in `pr` (`internal/tools/pr.go`, `forge.go`): in the item's worktree with no modified tracked file; the body from the template, `ship-notes.md`, the evidence, `gate.md`, the smoke result (`## Smoke`, `smokeSection`, from gate.md's `smoke_*` fields: a current pass of `commands.smoke` is green, none declared is noted under Not checked, anything else is a draft with a Not checked line; T-018, D-033 §4), the tests verdict (`## Tests judge`, current by `OnlyItemsChangedSince`, BUG-008, D-024) and Not checked; `github`: pushes with `-u`, then `gh pr create` or `gh pr edit` (draft while anything is not green), then posts the `factory/gate` commit status on the pushed sha with `gh api` (`success`, `failure` or `pending` with the reason, from `gate.md`; `target_url` to gate.md at that sha; a refused post exits 1 with the pull request in place, T-022, D-022 §8); `none`: commits `shipped.md` when it changed, then pushes; an unknown `forge` is refused before the push (T-013, D-021 §4 to §6) |
| `factory version` | `versionString` (`cmd/factory/version.go`): `-ldflags -X main.version`, else the module version Go embedded, else `dev`; dispatched before the adapter is read, so it works in any directory |

Global flags: `--repo`, `--config`, `--offline`, `--fetch`, `--json`, `--allow-cmd` (repeatable, operator only).

## Build rules

- `make build` writes `bin/factory`. `step`, `run` and `inception` find the plugin in `FACTORY_PLUGIN_DIR`, else the directory above `bin/` when it holds `.claude-plugin/plugin.json`, else Claude Code's install record, and fail before any session otherwise (D-014); a `go install`ed binary uses the installed plugin. A rebuild while a `factory run` uses `bin/factory` elsewhere changes what the next run starts with.
- The version `factory version` prints is set with `-ldflags "-X main.version=…"`; without it, Go's embedded module version is used: the tag for `go install …@vX`, a pseudo-version for a build in a plain clone. A build in a git worktree embeds none (Go stamps VCS information only where `.git` is a directory) and prints `dev`, as `-buildvcs=false` does.
- `make dist` writes `$(DIST)/factory_darwin_arm64` and `$(DIST)/factory_linux_amd64` (`DIST` defaults to `dist`, gitignored) with `CGO_ENABLED=0 -trimpath -ldflags "-s -w -X main.version=$(VERSION)"`; `VERSION` defaults to `git describe --tags --always --dirty`. The release workflow runs it with the tag (D-015). Under `-trimpath` Go records no `-ldflags` in the build info, so the version is seen only by running the binary or in its data.
- Steps are embedded at build time: a changed step needs a rebuild to reach `factory brief`, and `make skills` to reach the plugin.
- `skills/*/SKILL.md` are generated by `go test ./steps -update`; `TestSkillsInSync` fails on drift. Never edit them by hand.
- `gofmt` and `go vet` are the lint (`make lint`); `make check` is lint, test and build, and is the gate `factory gate` runs (D-022); `check.yml` runs it only on `workflow_dispatch`.

## Test layers

| Layer | Where | What it proves |
|---|---|---|
| The adapter on its own | `internal/adapter/adapter_test.go`, `internal/adapter/worktree_test.go` | `adapter.Parse` on real YAML: an adapter naming only `commands` gets every default the [logical view](logical-view.md#the-adapter) lists, `none` included (T-001); `order: []` and `retries: 0` still get theirs; a stated value is kept (`[]` included for `skip_plan_kinds` and `judges`); one adapter's defaults are not shared with another's, and bad YAML or an unreadable file is an error naming it; where an item's worktree goes |
| Work items on their own | `internal/items/items_test.go` | `items.Parse`, `Load` and `LoadRef` on real files and a temp clone of a bare `origin`: a file with no frontmatter, or with frontmatter not closed, lands in `Broken` with an error naming it; `Criteria` ignores a line without `AC-n`; `Sort` by milestone, priority and id (T-9 before T-10, BUG before T); `LoadRef` reads the ref's copy whatever the working tree or an unpushed commit holds (T-001) |
| Engine against real git | `internal/state/state_test.go`, `internal/brief/brief_test.go` | A temp repository with a bare `origin`, so refs are read exactly as in a clone; states, branch choice, overlays, briefs |
| The real binary against real git | `cmd/factory/main_test.go` | `TestMain` builds `factory` (`cli_test.go`, `log_test.go` and `tools_test.go` run the same binary; `version_test.go`, `dist_test.go` and `plugin_test.go` build their own, where the build or the binary's location is what they test); each test runs it with `--offline` on a temp repository: an item that does not parse (BUG-002); and, on repositories whose base is not `main`, where the adapter is read from, that a checkout cannot choose it, and that a base git would read as an option is refused (BUG-001) |
| The read-only commands end to end | `cmd/factory/cli_test.go` | `TestReadOnlyCommands` runs the binary `TestMain` built, with `--repo`, `--config` (an adapter whose `skip_plan_kinds` differs from the base's, so its effect shows) and `--offline` from outside temp repositories with a bare `origin`: one with a claimed and a ready item, one adding a done item, one with nothing ready. `status` keeps the claimed one and `--all` adds the ready one, `next` prints the bare id (and fails with nothing on stdout when none is ready), `brief` on a done item fails with "no step is owed" on stderr, `state --json` prints one object with `id`, `state`, `next` and `branch`, and an unknown id or a missing one fails with the reason (T-002) |
| The real binary, built three ways | `cmd/factory/version_test.go` | `TestVersion` builds `factory` from a tagged copy of the module with ldflags, plainly and with `-buildvcs=false`, and runs `version` outside any repository |
| The release binaries | `cmd/factory/dist_test.go` | `TestDist` runs the real `make dist` with `DIST` in a temp directory, checks each binary's platform from its build info and its file header, finds the version in it, and runs the one for this machine |
| The real binary finding the plugin | `cmd/factory/plugin_test.go` | `TestPluginDir` runs `factory step`, `run`, `inception` and the read-only commands with a temp `HOME`, a cleaned environment and a fake `claude` first on `PATH`, and reads the `--plugin-dir` the fake got |
| Runner with a fake `claude` | `internal/runner/runner_test.go`, `internal/runner/tokens_test.go`, `internal/runner/cost_test.go` | A shell script stands in for `claude`; it moves the repository on the second attempt, proving the runner judges by state, resumes and logs, and that the report reads the log the runner wrote; for inception it pushes where the prompt says, on a remote whose default branch is not `main`; one that prints cumulative `modelUsage` over two models across a resume, read back from the run log as each attempt's own tokens beside the brief's bytes, and one that prints none logged with no `tokens` key (T-020); the same fakes' cumulative `total_cost_usd` logged and reported as each attempt's own cost, counted once by `Report` (BUG-009) |
| The outcomes report | `internal/outcome/outcome_test.go`, `cmd/factory/outcomes_test.go` | The `fix` subject matcher on whole-segment ids; `Sum` on hand-built rows; the real binary's `log --outcomes` over a temp clone whose base holds a filing merge and two `--no-ff` item merges, with a fake `gh` first on `PATH` answering `api graphql` with pull requests keyed by the fixture's merge commits; offline, `forge: none` (the fake's log empty) and a failing `gh` reading dashes with rework still read, exit 0; a `Pass` verdict on one branch and a `fail` on the other giving the split totals, offline merged as opened a dash; `--json` decoded and compared, the same under the global `--json`, and `"rows": []` for a base with no done item |
| A brief's sizes | `cmd/factory/brief_test.go` | The real binary's `--json brief --step build` on a temp clone whose adapter's `read_first` names a committed file, a directory and a missing path, and whose item has a plan and cites an item, a committed decision and a missing one: the parts tile `brief` and each holds its block, the file's bytes equal its size on disk, the others are `null` with a note, and the text output is the JSON's `brief`; a step with no `read_first` or commands has no such parts (T-020). `cmd/factory/readfirst_test.go`: a `read_first` map with `all`, a step's own and an unknown key gives `--step build`, `ship` and `plan` each its own set and a list gives every step all of it (T-021 AC-1); `path#heading` entries by text and by slug copy that section in as its own part, a fenced `#` line not ending it, and a missing file or heading is shown as missing with exit 0 (T-021 AC-2); a bug's and a chore's `reads` reach build, ship and judge-tests and a feature's reach plan, after the adapter's entries and each once, with no adapter `read_first` too (T-021 AC-4); a plan's `## Read first` reaches build, both judges and ship, not plan, and other sections' bullets are not read, and the plan brief's step tells the session to write it (T-021 AC-3); `brief.Heading`'s fences and levels in `internal/brief/brief_test.go` |
| What every session is told | `cmd/factory/turn_test.go`, `internal/runner/runner_test.go` | The real binary's `--json brief` on a temp clone with a three-stage plan: the build step asks for every stage the plan has left, a named stage alone, and keeps a refuted item's findings the whole job, and sf-build's description follows (BUG-010 AC-1); every item step's head says the turn ends the session and checks run in the foreground, `--step inception` exits non-zero as a project step, and `runner.Inception`'s prompt says the same (`TestInceptionTurnEndsTheSession`, BUG-010 AC-2) |
| The run log report | `internal/runner/report_test.go`, `cmd/factory/log_test.go`, `cmd/factory/logtokens_test.go` | The fold over `Entry` values, tokens included, in any line order; the real binary's `factory log`, `--raw` and `--json` over a log marshalled from `runner.Entry` in a temp clone's git common dir, and over a fresh clone with none; over a log mixing entries with tokens and lines in the format before T-020, the dashes, the `*` and its footnote, and `null` tokens in `--json` |
| Step library | `steps/steps_test.go` | Skills match steps; steps match the graph; rendering fills the adapter's commands; the tests judge runs the smoke command and the inception step asks for one (T-018) |
| Tools | `internal/tools/tools_test.go`, `internal/tools/new_test.go`, `cmd/factory/tools_test.go`, `cmd/factory/nextid_test.go`, `cmd/factory/new_test.go`, `cmd/factory/claim_test.go`, `cmd/factory/ship_test.go`, `internal/tools/claim_test.go`, `internal/tools/worktree_test.go` | An override's placeholders expand only to safe values, else stay as written with an error; `{{tool}}` renders the override or `factory <name> <ID>`; the real binary, built into a temp directory, runs the override, a `factory-tool-*` from a temp directory on its `PATH` or the built-in against a temp repository, refuses bad ids and unsafe values before anything runs, and lists each tool with its source, what it hides and what shadows it; `next-id` on two clones of one bare origin, with branches, a second worktree and a push between them; arguments reaching an override as `$1` and a path tool as argv; a tool run from inside an item's worktree resolving the main worktree; `new` writing an item, a plan and a decision into a clone and a second worktree, refusing to overwrite, and its plan and item templates checked against `steps/plan.md` and `_TEMPLATE.md`; `claim` on two clones of one bare origin: the branch, the commit, the push, the worktree and the state, run again from either clone, from the runner's detached worktree, against a worktree on another branch, an unpushed branch, a done item and an unknown kind, with the main checkout's `HEAD` and status unchanged; `FACTORY_CLAIM_BRANCH`; the slug and the status line; `done` committing on the item's branch after `claim`, run again, and refusing an edited item file, a worktree on another branch, a removed worktree, an unregistered directory and an unclaimed item with no branch moving; `evidence` printing one row per criterion with `file:line` and the test command's result, `{packages}`, a command run once on each side, an unsafe test path never run; the `On base` column red when the test fails or does not build on the merge base with the branch's tests over it and green when it passes, the criteria green there listed with exit 0, and the scratch worktree removed with the item's worktree, refs, index and status as they were and `TMPDIR` empty; `pr` with a fake `gh` first on `PATH` creating then editing one pull request with the template, the notes, the evidence, the gate and Not checked, a draft for a stale gate, a Smoke section between Gate and Tests judge (a passing smoke ready, a failing one still opened as a draft, none declared said, another command's record a draft), the `factory/gate` status on the pushed head for a current pass, a current fail, no record and a stale record and again on a new head, a refused post exiting 1, a description cut to 140 bytes, `forge: none` committing `shipped.md` once and running no `gh`, and an unknown forge refused before the push; `gate` merging the base into a claimed item's worktree, running the gate there and committing `gate.md` with the merged sha and the last 30 lines and `gate.log` with the full output, its sha256, the tree and the host recorded, an empty output recorded as an empty log, a commit signed with a throwaway SSH key passing `git verify-commit` with `signed: yes` and an unsigned one reading `signed: no`, a symlinked `gate.log` refused, a red gate recorded and exiting 1, `commands.smoke` run in the worktree after the gate and recorded (pass, fail, after a red gate, `none` with no smoke declared, a backgrounded child not holding the gate), and no worktree, another branch, a dirty tree, no gate command and a merge conflict refused with no commit; `Render` with arguments and with an override reading `$FACTORY_` or `$1`; a clone losing the claim race left with no branch or worktree, and a diverged local branch refused; `claim` and `done` refusing a symlink to the main checkout; `Worktree` placing from the main worktree when handed a linked one (`internal/tools/worktree_test.go`); the plan, build and ship briefs and skills calling `claim`, `new plan`, `next-id D` and `done`, and the kaze example's override shown beside `factory claim` (`internal/brief/brief_test.go`) |
| The benchmark tool | `tools/bench/bench_test.go` | `TestMain` builds `factory` stamped `v0.0.0-bench`; `TestBench` runs `bench` with a fake `claude` first on `PATH`, a temp `HOME`, `FACTORY_PLUGIN_DIR` at the module root and the operator's git config kept out, over the fixture `tools/bench/testdata/tiny/`: inception pushes an adapter (`forge: none`, `merge: self`, `judges: []`) and a chore that build and ship take to `done` through the real graph; the holdout's marker is in no file and no git object under the output; a budget inception leaves short stops the run before ship, one it spends runs no step; an output inside the checkout or not empty is refused and left alone (T-016 AC-1); `TestBenchReport` reads `report.json` and the table: the fake's costs per item and in total, `v0.0.0-bench`, each step's model as its step file names it, the tiny holdout's 2 of 3 run against the result with its scratch directory, own tests 2/2 beside it on one line with exit 0 (T-016 AC-2, AC-3), an unreported check counted as failed with the holdout's exit 3, TAP with no plan line, and a failed inception writing the report with its error and exiting non-zero |
| This repository's process | `tools/process/*_test.go` | Items and decisions are well formed; done items' criteria are named by test declarations; the architecture views name every package, state, step and field, quote real tests, and link to real files; this adapter's `read_first` keys are `all` or a step, every entry resolves in the tree (`brief.Heading`), and the build's set is under half the bytes of the four whole files every step read before T-021 (`TestReadFirstSets`, T-021 AC-5) |

Not covered yet: the rest of `cmd/factory`'s flags and output, among them `--fetch`, `--allow-cmd`, the result table `step` and `run` print, the bare usage and an unknown command; `runner.Run`'s pick order.

## Tooling

| Target | Does |
|---|---|
| `make build` | `go build -o bin/factory ./cmd/factory` |
| `make test` | `go test -count=1 ./...` |
| `make lint` | `gofmt -l` must be empty; `go vet ./...` |
| `make check` | lint, test, build; `factory gate` runs it as the gate of record, posted by `factory pr` as `factory/gate` (`.github/workflows/check.yml` runs it on `workflow_dispatch` only, D-022) |
| `make smoke` | `tools/smoke/smoke.sh`: builds `bin/factory` into a temporary directory, makes a bare origin and a clone holding an adapter and one item, and checks that `status --all`, `next` and `brief T-1` name it with its state and step; removes everything on exit and writes nothing into the checkout. It is `commands.smoke`, which `factory gate` runs after `make check` (T-018, D-033 §7) |
| `make skills` | regenerate `skills/` from `steps/`, then check |
| `make roadmap` | `bin/factory --fetch --offline status --all` |
| `make status` | `bin/factory --fetch status` |
| `make next-id P=T\|BUG\|D` | builds `bin/factory` and runs `factory next-id P` with this repository's adapter (`--config` beside the Makefile, so `make -f` works from any checkout); silent but for the id |
| `make bench B=<name> [O=dir] [BUDGET=usd] [MAX=steps]` | builds `bin/factory` stamped with `VERSION`, then `go run ./tools/bench` on `benchmarks/<name>` (`BENCH_DIR` to point elsewhere) into `O`, by default `../software-factory-bench/<name>-<UTC stamp>` (D-030) |
| `make dist [VERSION=v…] [DIST=dir]` | the release binaries for darwin/arm64 and linux/amd64; `.github/workflows/release.yml` runs it on a `v*` tag (D-015) |

## For the next milestones

### Invariants a change must not break

| Invariant | Enforced by |
|---|---|
| Dependencies point one way; `adapter`, `items` and `steps` import no other package of this module | Review; this view's graph |
| Steps are the only source; skills are generated | `TestSkillsInSync` (D-002) |
| Every state a step names is derived; every skill the graph names has a step | `TestStepsMatchTheGraph` |
| The read-only commands have no side effect on the repository they read | Review; `cmd/factory` dispatch |
| Every package is in this view | `tools/process/architecture_test.go` |
| Every criterion of a done item is named by a test declaration | `TestDoneItemsCriteriaAreNamedByTests` |
| Format, vet, tests and build pass | `make check`, CI |

### Extension points

| To add | Plug in at |
|---|---|
| A step | `steps/<name>.md` with valid frontmatter; if it is a node of the graph, its skill in `nextStep` and its `from` and `to`; `go test ./steps -update`, then `make check` |
| A project-scope step (like inception) | Its own command in `cmd/factory` and a `runner` method |
| A state | The constant, `state.Names()`, `nextStep`, `Engine.Of`, the [logical view](logical-view.md), design.md's graph, `state_test.go` |
| A forge | The read side: implement `state.PRLookup` and choose it in `cmd/factory` from `forge`. The write side: implement `tools.Forge` (`Prepare`, `Publish`) and add it to `forgeFor` in `internal/tools/forge.go`. Teach `brief.mergeRule` and the ship step's template what changes |
| An adapter field | `adapter.Adapter` with a default in `defaults()`, the [logical view](logical-view.md#the-adapter), `examples/*.yml`, the inception step |
| A part of the brief | A key for the step's `reads` list and a block in `brief.Build` guarded by `wants(st, key)` |
| A CLI command | A case in `cmd/factory`'s `run`; keep read-only commands free of side effects |
| A deterministic tool (D-007, D-012) | `internal/tools`; called from a step as `{{tool "name"}}` or `{{tool "name" args…}}`, which `brief.Ctx` renders through `tools.Render`; a repository swaps it with `tools:` in its adapter. A built-in implements `tools.Tool` and joins `builtIns` in `registry.go`; one that takes other arguments than one item also has `Args() tools.Args`; `factory <name> <args>` runs it through `tools.Run`; it runs git through `git.go`, never a shell; `factory tools` lists it. An operator adds one with no repository change as a `factory-tool-<name>` executable on `PATH`. Still to come in T-014: `before:`/`after:` |
| A package | Anywhere under `internal/`, named in the package map above (the architecture test fails until it is) |

### Known limits

- `examples/*.factory.yml` declare no `smoke`: each repository writes its own (T-018); until it does, its gate records say none is declared.
- `cmd/factory`'s tests cover the read-only commands' output, filter and exit status (`cli_test.go`), its tools (`tools_test.go`), `log` (`log_test.go`), `log --outcomes` (`outcomes_test.go`), `version` (`version_test.go`), `make dist` (`dist_test.go`), finding the plugin (`plugin_test.go`), where the adapter comes from and an unparsable item; the rest (`--fetch`, `--allow-cmd`, `brief --json` and `--step`, `step` and `run`'s result table, the bare usage, an unknown command) is checked by hand. Its test files share package `main`: each names its helpers for itself (`cli*` in `cli_test.go`, `log*` in `log_test.go`, `tools*` in `tools_test.go`, `nextid*` in `nextid_test.go`, `new*` in `new_test.go`, `ship*` in `ship_test.go`, `readFirst*` in `readfirst_test.go`, `out*` in `outcomes_test.go`, `plug*`, `ver*`, `dist*` in theirs) so files from parallel branches compile together.
- An attempt whose engine re-read fails after the session returns before `record`, so the run log and `factory log` miss its cost (BUG-003).
- One module holds the engine and the plugin; the installed plugin and the binary's embedded steps match only when they come from the same release.
- The install record's JSON is read as seen (`"version": 2`); Claude Code documents its fields, not its shape (D-014).
