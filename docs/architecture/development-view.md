# Development view

Where the code lives, what depends on what, how it is built, generated and tested. One Go module, `github.com/GermanDZ/software-factory`, the `factory` binary, a companion program beside it (`factory-bridge`, T-151), and a Claude Code plugin whose skills are generated from the same step files the binary embeds.

## Repository layout

```
cmd/factory/            main: reads the process (args, directory, environment, stdio) and exits with cli.Run's status
cmd/factory/internal/cli/  the CLI: flags, commands, output; wires the packages (T-064)
cmd/factory/*test/      tests only: the binary's tests, six packages go test runs side by side (T-061)
cmd/factory/internal/factorytest/  tests only: their TestMain and shared fixture helpers, which run cli.Run in-process
cmd/factory-bridge/     main of the bridge that shows the dashboards on a Kaneo board, and its tests (T-151)
internal/bridge/        the bridge: its configuration, the pass, the cards, what people do on them, and Kaneo's client; imports nothing of this module
internal/adapter/       reads .claude/factory.yml and fills defaults
internal/items/         reads work items from a directory or a git ref; sorts them
internal/gitcat/        one long-lived git cat-file --batch-command: blobs, trees, ref^{commit} (T-062)
internal/state/         the graph and the derivation of each item's state
internal/brief/         renders one step for one item
internal/tools/         the deterministic tools steps call by name, and the adapter's overrides
internal/runner/        starts claude -p sessions, judges them by state, retries, logs
internal/outcome/       what happened to each done item's pull request, and the fixes after its merge
internal/release/       the running factory's release: what factory version prints and a verdict records (T-039)
internal/environ/       the environment one command was given: Get, Command for its children (T-064), and Locked (D-096, D-202)
internal/gitfixture/    tests only: a bare origin and its clone, built once per process and copied (T-060)
internal/testgit/       tests only: the git config every test runs with, no automatic maintenance, none of the operator's (T-068)
steps/                  the step library (*.md, embedded) and the skill generator
skills/<skill>/SKILL.md generated from steps/; never edited by hand (D-002)
agents/                 hand-written agents (sf-ac-reviewer)
.claude-plugin/         plugin.json and marketplace.json: this checkout is the plugin
examples/               adapters for kaze-webapp and studiolo
tools/process/          this repository's own conformance tests (not part of the engine)
tools/mutants/          commands.mutants: the Go mutator factory evidence's Mutants column runs on this repository (T-120, D-214)
tools/gate/             commands.gate: make check, then the exit that leaves a branch changing a checks: path to the owner (T-111, D-254)
tools/stage/            make stage and make product-data: this repository staged for a study's walk, a built binary, the plugin it loads and a seeded bare origin and clone (T-082, D-147, T-094)
tools/fuzz/              make fuzz: every fuzz target under ./... fuzzed for T, one after another, a failing input's path printed (T-136, D-226)
tools/testtimes/        make test-times: each package's elapsed seconds from go test -json, slowest first, and the wall clock (T-085, D-152)
tools/bench/            make bench: runs a pinned benchmark into a directory outside the checkout (T-016)
tools/replay/           make bench B=replay: re-runs merged items from their parents and scores them by checks of their criteria (T-128, T-148)
tools/judgeeval/         make judge-eval: one judge, or the build's answer to a finding, over one set of eval cases, in clones outside the checkout; recall and false flags, or graded right and regressions; with arms beside the current step (T-056, T-071)
tools/judgeeval/evalcase/  the eval-case, build-case and arm formats under evals/judges/ and their check (T-056, T-071)
tools/internal/scratch/ the output directory make bench and make judge-eval refuse inside the checkout (T-056)
evals/judges/           eval cases a judge is measured against: <judge>/<tune|test>/<case>/case.md (T-056); build/<tune|test>/<case>/case.md and arms/<name>.md (T-071)
docs/                   vision, design, process, architecture, decisions, work items, gotchas
.claude/factory.yml     this repository's own adapter (D-004)
Makefile                build, test, test-fast, test-times, fuzz, lint, check, smoke, stage, product-data, skills, roadmap, next-id, dist, bench, judge-eval
                        (test, test-fast and test-times run go test under nice -n 10 with -p TEST_P and -parallel TEST_PARALLEL, low defaults a person overrides; T-109, D-183)
.github/workflows/      check.yml: make check on each push to main outside docs/, and by hand; a report, gating nothing (D-256; the gate of record is factory gate, D-022);
                        release.yml: make dist and a GitHub release on a v* tag (D-015)
```

## Package map

What each package is for and where to enter it. How its functions behave is in their doc comments (`go doc ./internal/tools`, `go doc -u` for an unexported name); what it imports is in the next section. A row is at most 600 bytes and a section of this view at most 12,000 (D-264).

| Package | Holds | Main types and functions |
|---|---|---|
| `cmd/factory` | The binary's `main` alone: hands the process's arguments, environment and streams to `cli.Run` and exits with its status. | `main`, `version` |
| `cmd/factory/internal/cli` | The CLI: flags, adapter, dispatch, output. It reads no process-wide state, so tests run it in-process, many at once. | `Run`, `proc`, `Commands`, `Usages`, `Summaries`, `loadAdapter`, `withPlugin`, `pluginDir` |
| `cmd/factory/statustest`, `cmd/factory/gatetest`, `cmd/factory/prtest`, `cmd/factory/mergetest`, `cmd/factory/claimtest`, `cmd/factory/sessiontest` | Tests only: the factory's commands on fixture repositories, one package per command group so `go test` runs them side by side. | `TestMain`; `helpers_test.go` aliases the shared helpers |
| `cmd/factory/internal/factorytest` | Tests only: the `TestMain` and fixture helpers those six share, which run `cli.Run` in-process. | `Main`, `Run`, `Factory`, `ShipRun`, `ToolsRun`, `Parity`, `GitStarts` |
| `cmd/factory-bridge` | The bridge's `main` alone, and its tests against real dashboards and a fake Kaneo. Not part of the engine (D-272 §9). | `main` |
| `internal/adapter` | `.claude/factory.yml`: its schema, defaults and refusals, and where the trusted copy is read (D-010). | `Adapter`, `Session`, `Parse`, `Load`, `FromBase`, `FromBaseIn`, `ListRefs`, `CheckRef` |
| `internal/bridge` | What `factory-bridge` does: read each dashboard, map states to Kaneo's columns and Backlog, assign what waits on a person, write what differs; and take what listed accounts do there to the dashboard (`talk.go`, `act.go`). | `Run`, `KeyVar` |
| `internal/brief` | One brief: the step's body rendered for one item, with the item, its plan, what they cite and what the step's `reads` asks for. | `Build`, `Project`, `Brief`, `Part`, `Ctx`, `Heading`, `ParseRules`, `MatchGlob` |
| `internal/dashboard` | `factory dashboard`, a local server with its steering routes, and `factory board`, one self-contained page; both share one reading. | `Server`, `View`, `readView`, `Board`, `ReadBoard`, `Board.Write` |
| `internal/environ` | The environment one command was given: reading it, starting children with it, and the locked copy without credentials that sessions, the gate and the evidence run in. | `Get`, `Command`, `LookPath`, `Locked`, `CredentialVars`, `MkdirTemp`, `RemoveAll` |
| `internal/gitcat` | One long-lived `git cat-file --batch-command` per reader: blobs, trees and what a name resolves to, with no process per read. | `Reader`, `New`, `Reader.Read`, `Reader.Info`, `Reader.Tree` |
| `internal/gitfixture` | Tests only: the one place a test makes a repository, from a base or fixture built once per process and copied. | `Copy`, `Built`, `Shared`, `Init`, `Clone`, `Cleanup` |
| `internal/items` | Work-item frontmatter: parse, load from a directory or a ref, sort. A bad file lands in `Broken`, beside the good ones. | `Item`, `Item.Criteria`, `Parse`, `Load`, `LoadRef`, `LoadCat`, `Broken`, `IDOf`, `Slug`, `Sort` |
| `internal/outcome` | `factory log --outcomes`: each done item's pull request and later fixes, how each merge was verified, what became of study findings. Writes nothing. | `Rows`, `Sum`, `Merges`, `SumVerified`, `Studies`, `CountOrigins`, `Forge`, `GitHub` |
| `internal/product` | A product directory's personas and journeys at a ref, every fault reported at once, and what a study's report must cover. | `Load`, `Files`, `Product`, `Persona`, `Journey`, `Expectation`, `ReportMissing` |
| `internal/release` | The running factory's release: the stamped version, else the module's, else `dev`. | `Version`, `String` |
| `internal/runner` | Sessions: the `claude -p` command line, permissions, retries judged by state, the run log and its report, pacing, and the project commands. | `Runner`, `Runner.Step`, `Runner.Run`, `Entry`, `Result`, `ReadLog`, `Report`, `Totals`, `SafeCommands` |
| `internal/sandbox` | The OS sandbox a session may run in (`sandbox-exec` on macOS) and its CONNECT proxy. | `Find`, `Probe`, `Spec`, `Profile`, `Proxy`, `Allowed` |
| `internal/state` | The graph and the derivation of every state, from git and the forge. Writes nothing. | `Engine`, `Engine.Of`, `Engine.All`, `State`, `Names`, `Skills`, `NextReady`, `Queue`, `Verdict`, `PRLookup`, `GitHubPR`, `CleanMerge`, `CriterionPattern` |
| `internal/testbin` | Tests only: the programs tests run: the unstamped factory binary, built once per `make test` run, and `WriteFile`, which writes every executable a test makes with no fork under way (BUG-056). | `Path`, `InDir`, `Factory`, `Cleanup`, `CheckRemoved`, `WriteFile` |
| `internal/testgit` | Tests only: the git environment every test runs in, with nothing of the operator's, and the churn counter. | `Main`, `Setup`, `Env`, `Config`, `ChurnVar` |
| `internal/tools` | The deterministic tools a step calls by name: how a call renders, which of override, path tool and built-in it resolves to, and the built-ins, one file each. | `Registry`, `New`, `Run`, `Tool`, `Args`, `Env`, `Render`, `Expand`, `Worktree`, `Forge`, `Overrule`, `GatePass` |
| `steps` | The step library, embedded: parsing, validation, and rendering for a brief or a skill. | `Step`, `Step.Hash`, `All`, `Get`, `Ctx`, `SkillCtx`, `Step.Render`, `Step.SkillFile`, `CheckTools`, `CheckOrder` |
| `tools/bench` | `make bench`: a pinned benchmark, from brief to scored result, outside the checkout. This and every `tools/` package below is the repository's own, not the engine's. | `bench`, `Report`, `runHoldout`, `ownTests` |
| `tools/churn` | `make test-churn`: the files each package's tests leave under `TMPDIR`, against bounds. | `run`, `bound`, `packageBounds` |
| `tools/gate` | Tests only, beside `gate.sh`, `commands.gate`: `make check`, then exit 3 when the branch changes a `checks:` path (D-254). | `TestGateHandsOverCheckChanges`, `TestGateReadsTheBase` |
| `tools/internal/scratch` | Where these tools put the repositories their sessions run in: outside the checkout, new or empty. | `OutDir`, `Checkouts`, `Resolve` |
| `tools/judgeeval` | `make judge-eval`: a judge, or the build, measured on past cases, with one run per arm. | `judgeEval`, `eval`, `grade`, `regression`, `Report`, `Tally`, `ArmReport` |
| `tools/judgeeval/evalcase` | The eval cases, build cases and arms on disk, and the factory and adapter an arm runs with. | `Read`, `LoadSet`, `Problems`, `Case`, `BuildCase`, `Arm`, `PrepareText`, `PrepareJoin`, `WriteConfig` |
| `tools/mutants` | `commands.mutants`: one patch per mutant of the lines a branch added. Standard library only. | `run`, `addedLines`, `sitesIn`, `sample`, `patch` |
| `tools/process` | Tests only: items, decisions, docs and views conform to [process.md](../process.md). | One file per rule, `*_test.go` |
| `tools/replay` | `make bench B=replay`: merged items run again from their merges' parents and scored by checks of their items' criteria and later bugs' tests; `-try` tries the checks (T-148). | `replay`, `run`, `prepare`, `score`, `try`, `Report`, `Result` |
| `tools/replay/replaycase` | The replay's pinned cases, their checks and other builds, and the check that history still gives them and every criterion has a check or a reason. | `Load`, `Case.Checked`, `Resolve`, `Checker`, `Checker.Check`, `Checker.Bugs` |
| `tools/replay/realcases` | One test alone, `-try` over the ten real cases, in a package of its own for go test's time limit (D-274). | none |
| `tools/smoke` | Tests only, beside `smoke.sh`: the smoke passes under a session's push lock and pushes nothing past its own fixture. | `TestSmokeIgnoresGitConfigEnvironment` |
| `tools/stage` | Tests only, beside `stage.sh` and `data.sh`: `make stage`, whose `factory` is a wrapper that loads the staged copy of the plugin, and `make product-data`, run as a walk runs them. | `TestStageRoadmap`, `TestStageSeeds`, `TestStagePlugin`, `TestProductData` |
| `tools/testtimes` | `make test-times`: each package's elapsed seconds, slowest first, then the wall clock. | `run` |

## Package dependencies

Each package of this module, and the packages of this module its non-test files may import. `TestPackageDependencies` (`tools/process/deps_test.go`, T-134, D-224) reads this table and compares it with `go list`'s `Imports` for every package: an import a row does not list fails, naming the package and the import, and so does a listed import no non-test file makes. A package with no row may import nothing of the module. A new import of this module is a new entry here in the same commit; one that turns the direction round is a decision first. Imports made only by test files, of the standard library and of `gopkg.in/yaml.v3` are not listed.

| Package | Imports of this module |
|---|---|
| `cmd/factory` | `cmd/factory/internal/cli`, `internal/release` |
| `cmd/factory-bridge` | `internal/bridge` |
| `cmd/factory/claimtest` | none |
| `cmd/factory/gatetest` | none |
| `cmd/factory/internal/cli` | `internal/adapter`, `internal/brief`, `internal/dashboard`, `internal/environ`, `internal/gitcat`, `internal/outcome`, `internal/product`, `internal/release`, `internal/runner`, `internal/state`, `internal/tools`, `steps` |
| `cmd/factory/internal/factorytest` | `cmd/factory/internal/cli`, `internal/adapter`, `internal/gitfixture`, `internal/state`, `internal/testbin`, `internal/testgit` |
| `cmd/factory/mergetest` | none |
| `cmd/factory/prtest` | none |
| `cmd/factory/sessiontest` | none |
| `cmd/factory/statustest` | none |
| `docs/work-items/T-063/bin` | none |
| `internal/adapter` | none |
| `internal/bridge` | none |
| `internal/brief` | `internal/adapter`, `internal/release`, `internal/state`, `internal/tools`, `steps` |
| `internal/dashboard` | `internal/adapter`, `internal/items`, `internal/runner`, `internal/state`, `internal/tools` |
| `internal/environ` | none |
| `internal/gitcat` | none |
| `internal/gitfixture` | `internal/testbin`, `internal/testgit` |
| `internal/items` | `internal/gitcat` |
| `internal/outcome` | `internal/adapter`, `internal/environ`, `internal/items`, `internal/product`, `internal/state`, `internal/tools` |
| `internal/product` | `internal/gitcat`, `internal/items` |
| `internal/release` | none |
| `internal/runner` | `internal/adapter`, `internal/brief`, `internal/environ`, `internal/gitcat`, `internal/items`, `internal/product`, `internal/release`, `internal/sandbox`, `internal/state`, `internal/tools`, `steps` |
| `internal/sandbox` | none |
| `internal/state` | `internal/adapter`, `internal/environ`, `internal/gitcat`, `internal/items` |
| `internal/testbin` | none |
| `internal/testgit` | none |
| `internal/tools` | `internal/adapter`, `internal/environ`, `internal/items`, `internal/release`, `internal/state` |
| `steps` | none |
| `tools/bench` | `internal/adapter`, `internal/environ`, `internal/runner`, `tools/internal/scratch` |
| `tools/gate` | none |
| `tools/internal/scratch` | none |
| `tools/judgeeval` | `internal/adapter`, `internal/environ`, `internal/items`, `internal/runner`, `internal/state`, `tools/internal/scratch`, `tools/judgeeval/evalcase` |
| `tools/judgeeval/evalcase` | `internal/adapter`, `internal/environ`, `internal/items`, `steps` |
| `tools/mutants` | none |
| `tools/process` | none |
| `tools/replay` | `internal/environ`, `internal/runner`, `steps`, `tools/internal/scratch`, `tools/judgeeval/evalcase`, `tools/replay/replaycase` |
| `tools/replay/replaycase` | none |
| `tools/replay/realcases` | none |
| `tools/smoke` | none |
| `tools/stage` | none |
| `tools/testtimes` | none |

Dependencies point one way: `adapter`, `gitcat`, `environ`, `release`, `sandbox` and `steps` know nothing of the rest, and `items` only `gitcat`; `state` uses `adapter`, `items`, `gitcat` and `environ`; `tools` adds `release` to `state`'s (its tests import `steps`, to hold the plan template to the plan step's sections); `brief` adds `steps` and `tools`; `runner` uses all of them, `tools` for the item's worktree, `product` for the study sessions, and `sandbox` for a sandboxed session; `outcome` uses `state`, `items`, `tools` and `product` (the study reports, T-081); `product` uses `items` and `gitcat`; `dashboard` uses `runner`, `state` and `tools`; `cmd/factory/internal/cli` wires them. `internal/bridge` stands apart: it imports none of them and none imports it (D-272 §9), and only its test reads `state.Names`. `steps` depends only on `yaml` and `text/template`; its tests import `state` to check the graph (`TestStepsMatchTheGraph`), and `tools/process`'s tests import `adapter`, `items`, `state` and `steps`. No engine package imports `internal/testgit` or `internal/gitfixture`: only the test helpers (`factorytest`, `gitfixture`) do. External modules: `gopkg.in/yaml.v3` only.

## Commands

What each command does and the code to open. Its arguments, refusals and output are in the doc comments of the function named, and in `factory <command> --help`. A command not marked otherwise runs after `loadAdapter` and on one `state.Engine`; every session it starts first finds the plugin (`withPlugin`, D-014).

| Command | What it does | Code |
|---|---|---|
| `factory status [--all] [--base <ref>]` | Lists what is in flight or waits on a judge or a person, and counts by state what it left out; `--all` lists every item, `--base` reads another ref. | `state.Engine.All`, `leftOutLine` |
| `factory state <ID> [--json]` | One item's or decision's row, then what an owner's wait is for. | `state.Engine.Of`, `Engine.Explain` |
| `factory next` | The id of the next ready item on stdout; its state, step and title on stderr. | `state.Engine.NextReady` |
| `factory brief <ID> [--step S]` | Prints the brief; a stderr note when the checkout's adapter is not the one read, and one, with how to get there, when the checkout is not on the item's branch. | `brief.Build`, `adapterNote`, `tools.WorktreeNote` |
| `factory step <ID> [--step S]` | One step, one item. | `runner.Runner.Step` |
| `factory run [--max N] [--budget USD]` | Steps items until none needs a session or a limit is reached. | `runner.Runner.Run` |
| `factory inception <brief.md>` | Starts a project; reads no adapter. | `runner.Runner.Inception` |
| `factory adopt [--brief] <repo>` | Puts an existing repository on the factory with one pull request; reads no adapter. `--brief` prints the prompt alone. | `adoptCmd`, `runner.Runner.Adopt` |
| `factory file "<sentence>"` | Files one item; prints its id. | `runner.Runner.File` |
| `factory inbox [--max N]` | Files the forge's open issues the adapter's `inbox:` admits. | `runner.Runner.Inbox` |
| `factory retro` | A retrospective of the run log and the outcomes, both rendered into its prompt. | `retroReports`, `runner.Runner.Retro` |
| `factory study-design` | Writes personas and journeys on `docs/study-design-<date>`; needs `product:`. | `runner.Runner.StudyDesign` |
| `factory walk <journey> <persona>` | One walk of the staged product, its record on `docs/study-<date>`; needs `product:`. | `runner.Runner.Walk` |
| `factory study [--journey J-NN \| --analyze YYYY-MM-DD]` | Every walk, then the report, or the report alone; needs `product:`. | `runner.Runner.Study` |
| `factory journeys [--json]` | The journeys at the base and the walks a study would run; how to declare a product when none is. No engine. | `journeysCmd`, `product.Load` |
| `factory log [--raw] [--json]` | The run log, a row per item. No engine. | `runner.ReadLog`, `runner.Report` |
| `factory log --outcomes [--json]` | Each done item's pull request and later fixes, how each merge was verified, the studies' findings, the items' origins. A failing forge is dashes, exit 0. | `outcomesCmd`, `internal/outcome` |
| `factory decisions [--since YYYY-MM-DD] [--json]` | The decisions the owner judge judged, newest first; with none, those still proposed. | `decisionsCmd`, `state.Engine.OwnerCalls` |
| `factory decisions --audit <n> [--seed <k>] [--out <path>]`, `--audit-read <sheet>` | A blind sample of those decisions and its sheet, the one file it writes; then how often the owner's labels agree. | `auditCmd`, `auditReadCmd` |
| `factory overrule <D-n> "<the owner's call>"` | A new decision superseding the old one, pushed on its own branch with a pull request. | `proc.overrule`, `tools.Overrule` |
| `factory dashboard [--port N]` | The local page and its steering routes, a fetch before each request. | `dashboard.Server.Serve` |
| `factory board [--out <file>]` | One static page, always offline. | `dashboard.ReadBoard`, `Board.Write` |
| `factory tools [--json]` | Every tool, where it comes from and what it hides. No engine. | `tools.Registry.List` |
| `factory version` | The release; works in any directory. | `release.String` |
| `factory <command> --help` | The usage and one sentence, before the adapter is read; a wrong call prints the usage alone on stderr, exit 1. | `helpText`, `parseFlags`, `tools.Help` |
| `factory <tool> <args>` | Any other name: the adapter's override, else `factory-tool-<name>` on `PATH`, else the built-in. The rows below are built-ins. | `tools.Run`, `tools.ArgsOf` |
| `factory next-id <PREFIX>` | The next id free on every ref and worktree the clone knows. | `internal/tools/nextid.go` |
| `factory new item\|plan\|decision <ID> [<title>]` | One file from its template into this checkout, never over another. | `internal/tools/new.go` |
| `factory claim <ID>` | The item's branch and worktree, `status: in-progress` committed and pushed; a claimed item is reported, not changed, and one whose agreed change is not merged is refused. | `internal/tools/claim.go` |
| `factory done <ID>` | Commits `status: done` in the item's worktree; no push. | `internal/tools/done.go` |
| `factory gate <ID>` | Merges the base, runs `commands.gate` then `commands.smoke` in the item's worktree, commits `gate.md` and the logs; no push. Exit 1 on a red gate. | `internal/tools/gate.go` |
| `factory gate --base` | The same commands at the base's tip in a scratch worktree, `factory/gate` posted there; commits nothing. | `internal/tools/basegate.go` |
| `factory evidence <ID> [--read-only]` | A row per criterion: its tests and their result at the head, on the base's code, and against mutants. `--read-only` reads the pushed branch. Exit 1 when a row does not pass at the head. | `internal/tools/evidence.go`, `internal/tools/onbase.go`, `internal/tools/mutants.go` |
| `factory verdict <ID> [tests] [--answer <file>]` | The tests judge's answer, checked for form and committed as `judgments/tests.md`. | `internal/tools/verdict.go` |
| `factory pr <ID>` | Builds the body, pushes, opens or updates the pull request (a draft while anything is not green) and posts `factory/gate`. | `internal/tools/pr.go`, `internal/tools/forge.go` |
| `factory merge <ID>` | Merges a green pull request under `merge: self`, an agreed change's first, none while the discussion is open; one it does not merge is said why, exit 0. | `internal/tools/merge.go` |
| `factory discuss <ID>` | Posts the reply a discussion's session wrote on the id's own open issue, once per comment read; an applied one's edit is committed first. | `internal/tools/discuss.go`, `apply.go` |
| `factory sweep` | Removes done items' merged branches and worktrees, each item whole or not at all, never forced. | `internal/tools/sweep.go` |

`push`, `open-pr`, `replies` and `noop` are built-ins too, for a step's `before:` and `after:` lists. Global flags: `--repo`, `--config`, `--offline`, `--fetch`, `--json`, `--allow-cmd` (repeatable, operator only).

## Build rules

- `make build` writes `bin/factory`. `step`, `run`, `inception` and `file` find the plugin in `FACTORY_PLUGIN_DIR`, else the directory above `bin/` when it holds `.claude-plugin/plugin.json`, else Claude Code's install record, and fail before any session otherwise (D-014); a `go install`ed binary uses the installed plugin. A rebuild while a `factory run` uses `bin/factory` elsewhere changes what the next run starts with.
- The version `factory version` prints is set with `-ldflags "-X main.version=…"`; without it, Go's embedded module version is used: the tag for `go install …@vX`, a pseudo-version for a build in a plain clone. A build in a git worktree embeds none (Go stamps VCS information only where `.git` is a directory) and prints `dev`, as `-buildvcs=false` does.
- `make dist` writes `$(DIST)/factory_darwin_arm64` and `$(DIST)/factory_linux_amd64` (`DIST` defaults to `dist`, gitignored) with `CGO_ENABLED=0 -trimpath -ldflags "-s -w -X main.version=$(VERSION)"`; `VERSION` defaults to `git describe --tags --always --dirty`. It then writes `$(DIST)/SHA256SUMS`, `shasum -a 256` of this build's binaries by bare name, so `shasum -a 256 -c SHA256SUMS` in `$(DIST)` checks them (D-200). The release workflow runs it with the tag (D-015). Under `-trimpath` Go records no `-ldflags` in the build info, so the version is seen only by running the binary or in its data.
- Steps are embedded at build time: a changed step needs a rebuild to reach `factory brief`, and `make skills` to reach the plugin.
- `skills/*/SKILL.md` are generated by `go test ./steps -update`; `TestSkillsInSync` fails on drift. Never edit them by hand.
- `gofmt`, `go vet`, staticcheck and deadcode, each pinned in `go.mod` as a tool and run with `go tool`, are the lint (`make lint`, D-210, D-225); `make check` is lint, test, the race detector on `internal/runner` and `internal/state` (`make test-race`) and build, and is what `factory gate` runs, through `tools/gate/gate.sh` (D-022, D-254); `check.yml` runs it on GitHub's runner on each push to `main` that changes a file outside `docs/`, and on `workflow_dispatch`, never on a pull request, and gates nothing (D-256; `tools/process/checkworkflow_test.go` holds its triggers and time limit).

## Test layers

Where each layer lives and what it proves. A test's own name and comments hold its cases; a scenario quotes the ones that prove it. Unless a row says otherwise, a test runs on a temp repository with a bare `origin`, from `internal/gitfixture`, so refs are read exactly as in a clone, and a session is a fake `claude`, the forge a fake `gh`, each first on `PATH`.

| Layer | Where | What it proves |
|---|---|---|
| The adapter on its own | `internal/adapter/` | `adapter.Parse` on real YAML: each default the [logical view](logical-view.md#the-adapter) lists, each stated value kept, each refusal naming its field; where the trusted copy is read. |
| Work items on their own | `internal/items/items_test.go` | A bad file lands in `Broken`, never as the load's error; the sort order; a ref is read whatever the checkout holds. |
| Personas and journeys | `internal/product/`, `cmd/factory/statustest/journeys_test.go`, `cmd/factory/statustest/journeys_faults_test.go` | What is read at the base, the walks counted, and every fault reported at once, each naming its file. |
| Engine against real git | `internal/state/` | Every state, its next step and its notes; which branch claims an item; the currency of each verdict and record; the order of rows. |
| Briefs | `internal/brief/`, `cmd/factory/statustest/brief_test.go`, `cmd/factory/statustest/readfirst_test.go`, `cmd/factory/statustest/emptyparts_test.go` | Each part a step reads, its size, the `path#heading` sections copied in, what is a note rather than an error, and that an empty `read_first` or `decisions` says so, the first falling back on cited files. |
| Step library | `steps/` | Skills match steps, steps match the graph, and each conditional paragraph is said only when it applies. |
| Review rules and the verify skill | `internal/brief/review_test.go`, `cmd/factory/statustest/rules_test.go`, `cmd/factory/statustest/verify_test.go`, `cmd/factory/prtest/verify_test.go` | Both are read at the base, never the branch; a brief carries only the rules its diff triggers; `pr` reports the verify result. |
| The CLI in-process | the six packages under `cmd/factory/`: `cmd/factory/statustest`, `cmd/factory/gatetest`, `cmd/factory/prtest`, `cmd/factory/mergetest`, `cmd/factory/claimtest`, `cmd/factory/sessiontest` | Each command's output, exit status and effect, through `cli.Run`. Each package's `inprocess_test.go` holds that this prints what the binary prints; `cmd/factory/statustest/concurrent_test.go` that commands run side by side. |
| What only the binary does | `cmd/factory/binary_test.go`, `cmd/factory/claimtest/version_test.go`, `cmd/factory/claimtest/dist_test.go` | The stamp, `main`'s exit status, a child's environment, signals, and the release binaries with their checksums. |
| The read-only commands | `cmd/factory/statustest/` | What each prints and leaves out, from outside the repository, writing nothing. |
| What waits on a person | `cmd/factory/statustest/waiting_test.go`, `cmd/factory/mergetest/tried_test.go`, `cmd/factory/mergetest/tryalso_test.go`, `internal/runner/personqueue_test.go` | A row's age and order, a `[tried]` criterion from build to recorded try, and `factory run` holding back tried items at the limit. |
| Tools | `internal/tools/`, `cmd/factory/claimtest/`, `cmd/factory/gatetest/`, `cmd/factory/prtest/`, `cmd/factory/mergetest/` | Resolution and arguments; each built-in's commit, push, record and output; and each refusal, with nothing changed. |
| The merge judge | `cmd/factory/mergetest/mergejudge_test.go`, `cmd/factory/prtest/mergejudge_test.go`, `internal/runner/mergejudge_test.go` | The route under a `merge_rubric` for no verdict, a hold, a merge and a stale one, and what the ship then does. |
| What a verdict was judged by | `internal/state/verdictfields_test.go`, `internal/runner/verdictfields_test.go`, `cmd/factory/statustest/verdictfields_test.go` | The four fields equal the brief's and the run log's, and route nothing. |
| The runner | `internal/runner/` | It judges by state, resumes, counts and logs; runs before and after tools; holds the environment locked; tells a refused session from a failed one; paces and caps. |
| Sessions from the CLI | `cmd/factory/sessiontest/` | The plugin found, the arguments and environment a session gets, the adapter's models, the inbox, filing and adopting. |
| Project steps | `internal/runner/file_test.go`, `internal/runner/retro_test.go`, `internal/runner/studydesign_test.go`, `internal/runner/walk_test.go`, `cmd/factory/mergetest/retro_test.go`, `cmd/factory/mergetest/studydesign_test.go`, `cmd/factory/mergetest/walkstage_test.go` | Each succeeds only on its own file, on its own pushed branch, and logs one line; what its prompt holds. |
| The run log report | `internal/runner/report_test.go`, `cmd/factory/statustest/log_test.go` | The fold in any line order, over every format the log has had. |
| The outcomes report | `internal/outcome/`, `cmd/factory/mergetest/outcomes_test.go` | Rows, verification, studies and origins over a base with real merges, with the forge up, failing and absent. |
| The dashboard and the board | `internal/dashboard/` | What the page and `/api/state` show, and each steering route's guard, commit and refusal. |
| The bridge | `cmd/factory-bridge/`, `internal/bridge/` | The built binary against real dashboards and a fake Kaneo: cards, passes cut short, dragged cards, no answer, comments and actions both ways; and the column of every state the engine has, the pacing and the configuration on their own. |
| The sandbox | `internal/sandbox/`, `internal/runner/` | What the profile lets a session write, read and reach. |
| This repository's tools | `tools/bench/`, `tools/judgeeval/`, `tools/replay/`, `tools/mutants/`, `tools/testtimes/`, `tools/churn/`, `tools/gate/`, `tools/smoke/`, `tools/stage/` | Each run as its `make` target or adapter command runs it, on a fixture, no real session started. |
| This repository's process | `tools/process/` | Items, decisions, scenarios and views are well formed and name the code; done criteria are named by tests; the budgets of `docs/gotchas.md` and of these views; the pinned benchmarks and reports; `v0.3.0`'s two reports and the retrospective after it (`TestJudgeEvalReportV030`, `TestShareShedReportV030`, `TestRetroAfterV030`, T-116). |

Not covered yet: the rest of `cmd/factory`'s flags and output, among them `--fetch`, `--allow-cmd`, the result table `step` and `run` print, the bare usage and an unknown command; `runner.Run`'s pick order.

## Tooling

| Target | Does |
|---|---|
| `make build` | `go build -o bin/factory ./cmd/factory` |
| `make test` | `go test -count=1 ./...`, with `FACTORY_TEST_BIN_DIR` a `mktemp -d` under `TMPDIR` removed after, so the factory binary is built once for the run (`internal/testbin`, T-144, D-243; `test-fast`, `test-times` and `test-churn` do the same) |
| `make test-fast` | `go test -count=1` over every package `go list ./...` returns but `cmd/factory`'s six command-test packages (`claimtest`, `gatetest`, `mergetest`, `prtest`, `sessiontest`, `statustest`), filtered by name at run time; the loop while working (T-069, D-105), and with `make lint` the adapter's `commands.fast`, the build's last check (T-147, D-251) |
| `make test-times` | `go test -count=1 -json ./...`, the same packages and flags as `make test`, piped into `go run ./tools/testtimes`: each package's elapsed seconds, slowest first, then the wall clock; exits non-zero naming each failed package. A person's and a try's command: `make check` and the gate do not run it, and no test fails on elapsed time (T-085, D-152) |
| `make test-churn` | `go test -count=1 -json ./...`, the same packages and flags as `make test`, with `TMPDIR` a fresh `mktemp -d` under the caller's `TMPDIR` removed after and `FACTORY_TEST_CHURN=1`, piped into `go run ./tools/churn`: the files each package's tests left under their own `TMPDIR` for longer than one 25 ms walk (`internal/testgit`'s counter), per package and in total, failing above the bound written in the tool. A person's and a try's command, like `test-times`: `make check` and the gate do not run it (T-143) |
| `make fuzz` | `tools/fuzz/fuzz.sh` with `T=<duration>` (T-136, D-226): lists every target `go test -list '^Fuzz' ./...` finds and runs `go test -run '^$' -fuzz '^<Target>$' -fuzztime T` on each (`T` a duration, or a count as `1000x`; `FUZZ_PARALLEL`, when set, is its `-parallel`), one after another; a failing target's output is printed, then `fuzz: <Target> in <package> failed: <path>`, the input go test kept under the package's `testdata/fuzz/<Target>/`, and the run goes on and exits 1 at the end; no `T` prints the usage and exits 2. The targets are those of the parsers of text a session or a person writes (`items.Parse`, `adapter.Parse`, `Verdict.Findings`, `brief.ParseRules`, `brief.MatchGlob`), each seeded from this repository's files of its kind; their seeds and kept inputs run in `make test`. A person's and a retrospective's command: `make check` and the gate do not run it, since a timed random run is not deterministic (`tools/process/fuzz_test.go`) |
| `make lint` | `gofmt -l` must be empty; `go vet ./...`; `go tool staticcheck ./...` at the version `go.mod` pins, from the module cache, with no network once a first run has downloaded it (T-113, D-210); a finding kept on purpose is silenced on its line with `//lint:ignore <check> <reason>`; `go tool deadcode -test ./...`, pinned the same way, whose list of functions no `main` package and no test reaches fails the target when it is not empty, with no silencing (T-135, D-225) |
| `make test-race` | `go test -race` with `make test`'s flags over `RACE_PKGS`, `internal/runner` and `internal/state` (T-113, D-210); needs cgo (a C compiler, `CGO_ENABLED` not `0`) |
| `make check` | lint, test, test-race, build; `factory gate` runs it, through `origin/main`'s `tools/gate/gate.sh` (T-111, D-254), as the gate of record, posted by `factory pr` as `factory/gate` (D-022); `.github/workflows/check.yml` runs it on `main` after a merge that changes a file outside `docs/`, and on `workflow_dispatch`, as a report (D-256) |
| `make smoke` | `tools/smoke/smoke.sh`: builds `bin/factory` into a temporary directory, makes a bare origin and a clone holding an adapter and one item, and checks that `status --all`, `next` and `brief T-1` name it with its state and step; removes everything on exit and writes nothing into the checkout; it unsets `GIT_CONFIG_COUNT`, its `KEY_n`/`VALUE_n` pairs and `GIT_CONFIG_PARAMETERS` first, so a session's push lock does not redirect its push (T-050), which `tools/smoke/smoke_test.go` pins (T-073). It is `commands.smoke`, which `factory gate` runs after `make check` (T-018, D-033 §7) |
| `make stage` | `tools/stage/stage.sh` (T-082, D-147): with `FACTORY_STAGE` an empty directory, refuses a `FACTORY_SEED` not in process.md's `## Seeds` (unset or empty is `roadmap`) before writing anything, then copies the plugin into the stage's `plugin/`, builds `factory` with `-buildvcs=false` there behind a wrapper that loads that copy (T-094, D-261) and seeds a bare `origin.git` and its clone `repo` with plain git, the git config environment scrubbed as `make smoke` does; prints how to run the binary in the clone. It is `commands.stage`, which `factory walk` runs in an export of the base (D-144) |
| `make product-data` | `tools/stage/data.sh` (T-082, D-147): prints the staged clone's `factory --json status --all`, the origin's branches and last commits and the clone's run log, each under a heading; refuses a `FACTORY_STAGE` with no staged clone. It is `commands.product_data` (D-144) |
| `make skills` | regenerate `skills/` from `steps/`, then check |
| `make roadmap` | `bin/factory --fetch --offline status --all` |
| `make status` | `bin/factory --fetch status` |
| `make next-id P=T\|BUG\|D` | builds `bin/factory` and runs `factory next-id P` with this repository's adapter (`--config` beside the Makefile, so `make -f` works from any checkout); silent but for the id |
| `make bench B=<name> [O=dir] [BUDGET=usd] [MAX=steps] [ARM=arm,…]` | refuses no `B`, and `ARM=` with a `B` other than `replay`, with a usage line (exit 2); else builds `bin/factory` stamped with `VERSION`, then `go run ./tools/bench` on `benchmarks/<name>` (`BENCH_DIR` to point elsewhere) into `O`, by default `../software-factory-bench/<name>-<UTC stamp>` (D-030); `B=replay` runs `go run ./tools/replay -cases $(BENCH_DIR)/replay/cases.yml -arms $(ARM)` instead, `BUDGET` for the run and `MAX` steps a case (T-128, D-223) |
| `make judge-eval J=<judge\|build> SET=<tune\|test> [A=arm,…] [O=dir] [BUDGET=usd]` | refuses an unknown `J` or `SET`, or `A=` with a `J` other than `tests` or `build`, with a usage line (exit 2); else builds `bin/factory` stamped with `VERSION`, then `go run ./tools/judgeeval` over `evals/judges/<J>/<SET>/` into `O`, each case once with the current step and once per arm (T-071), by default `../software-factory-judge-eval/<J>-<SET>-<UTC stamp>`, `BUDGET` 20 USD (T-056, D-113) |
| `make dist [VERSION=v…] [DIST=dir]` | the release binaries for darwin/arm64 and linux/amd64 and their `SHA256SUMS`; `.github/workflows/release.yml` runs it on a `v*` tag (D-015) |

## For the next milestones

### Invariants a change must not break

| Invariant | Enforced by |
|---|---|
| Dependencies point one way; `adapter` and `steps` import no other package of this module, `items` only `gitcat`; every import of this module is listed under Package dependencies | `TestPackageDependencies` (T-134, D-224) |
| Steps are the only source; skills are generated | `TestSkillsInSync` (D-002) |
| Every state a step names is derived; every skill the graph names has a step | `TestStepsMatchTheGraph` |
| The read-only commands have no side effect on the repository they read; `factory decisions --audit` writes only its sheet, a new file the owner names, outside git's view unless they commit it (D-229) | Review; `cmd/factory` dispatch; `TestDecisionsAudit` |
| Every package is in this view | `tools/process/architecture_test.go` |
| A section of the development, logical or process view is at most 12,000 bytes, a package map row at most 600 | `TestAcceptanceT137ViewsBudget` (D-264) |
| A scenario is a file named by an item's id or a frozen number; every reference to one names one that exists | `TestScenarios` (D-052) |
| Every criterion of a done item is named by a test declaration | `TestDoneItemsCriteriaAreNamedByTests` |
| Format, vet, tests and build pass | `make check`, CI |

### Extension points

| To add | Plug in at |
|---|---|
| A step | `steps/<name>.md` with valid frontmatter; if it is a node of the graph, its skill in `nextStep` and its `from` and `to`; `go test ./steps -update`, then `make check` |
| A project-scope step (like inception or item) | Its own command in `cmd/factory` and a `runner` method; one that runs where an adapter exists renders with `brief.Project` and names its command in `brief.ProjectCommand` |
| A state | The constant, `state.Names()`, `nextStep`, `Engine.Of`, the [logical view](logical-view.md), design.md's graph, `state_test.go` |
| A forge | The read side: implement `state.PRLookup` and choose it in `cmd/factory` from `forge`. The write side: implement `tools.Forge` (`Prepare`, `Publish`) and add it to `forgeFor` in `internal/tools/forge.go`. Teach `brief.mergeRule` and the ship step's template what changes |
| An adapter field | `adapter.Adapter` with a default in `defaults()`, the [logical view](logical-view.md#the-adapter), `examples/*.yml`, the inception step |
| A part of the brief | A key for the step's `reads` list and a block in `brief.Build` guarded by `wants(st, key)` |
| A CLI command | A case in `cmd/factory/internal/cli`'s `run`; print on `p.stdout` and `p.stderr`, read the environment with `p.getenv` and start a child with `environ.Command(p.env, …)`, never `os.Stdout`, `os.Getenv` or a bare `exec.Command`; keep read-only commands free of side effects |
| A deterministic tool (D-007, D-012) | `internal/tools`; called from a step as `{{tool "name"}}` or `{{tool "name" args…}}`, which `brief.Ctx` renders through `tools.Render`; a repository swaps it with `tools:` in its adapter. A built-in implements `tools.Tool` and joins `builtIns` in `registry.go`; one that takes other arguments than one item also has `Args() tools.Args` (with `Known` when an id its `Check` returns must be an item the engine knows, as `gate`'s); `factory <name> <args>` runs it through `tools.Run`; it runs git through `git.go`, never a shell; `factory tools` lists it. An operator adds one with no repository change as a `factory-tool-<name>` executable on `PATH`. A step lists one in `before:`/`after:` for the runner to run around its session (T-014, D-047); `steps.CheckTools` with `tools.ItemTool` checks the names in `go test ./steps` |
| A package | Anywhere under `internal/`, named in the package map above (the architecture test fails until it is) |

### Known limits

- `examples/*.factory.yml` declare no `smoke`: each repository writes its own (T-018); until it does, its gate records say none is declared.
- `cmd/factory`'s tests cover the read-only commands' output, filter and exit status (`cli_test.go`), its tools (`tools_test.go`), `log` (`log_test.go`), `log --outcomes` (`outcomes_test.go`), `version` (`version_test.go`), `make dist` (`dist_test.go`), finding the plugin (`plugin_test.go`), `file` (`file_test.go`), help flags (`help_test.go`), `inbox` (`inbox_test.go`), `retro` (`retro_test.go`), where the adapter comes from and an unparsable item; the rest (`--fetch`, `--allow-cmd`, `brief --json` and `--step`, `step` and `run`'s result table, the bare usage, an unknown command) is checked by hand. Its tests live in six test packages under `cmd/factory/` (T-061); each file names its helpers for itself (`cli*` in `cli_test.go`, `log*` in `log_test.go`, `tools*` in `tools_test.go`, `nextid*` in `nextid_test.go`, `new*` in `new_test.go`, `ship*` in `gate_test.go`, `pr_test.go` and `evidence_test.go`, `readFirst*` in `readfirst_test.go`, `file*` in `file_test.go`, `help*` in `help_test.go`, `inbox*` in `inbox_test.go`, `retro*` in `retro_test.go`, `review*` in `review_test.go`, `out*` in `outcomes_test.go`, `plug*`, `ver*`, `dist*` in theirs) so files from parallel branches compile together. A helper a second package needs moves to `cmd/factory/internal/factorytest`, exported, and each package that calls it aliases it in its `helpers_test.go` under the old name.
- An attempt whose engine re-read fails after the session returns before `record`, so the run log and `factory log` miss its cost (BUG-003).
- One module holds the engine and the plugin; the installed plugin and the binary's embedded steps match only when they come from the same release.
- The install record's JSON is read as seen (`"version": 2`); Claude Code documents its fields, not its shape (D-014).
