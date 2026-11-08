# T-011 plan: the tool registry

## Owner questions

None.

## Answers taken

- **Tools exist, are called by name from steps, ship with a default in `internal/tools`, and are swapped from the adapter (`tools:`) or by a `factory-tool-<name>` executable on the path** (D-007, proposed from the owner's direction of 2026-11-07). This plan builds the plumbing D-007 §1 to §3 describe, minus the forge interface (T-013) and `before:`/`after:` (T-014).
- **Only `noop` ships as a built-in here**; `claim`, `next-id`, `new`, `done` are T-012, `gate`, `evidence`, `pr` are T-013 (the item's Scope).
- **The engine never grades**: a tool reports what it did; `factory <tool> <ID>` changes no state rule and adds no check (D-001, D-007 §1).
- **Which owner questions to raise**: only D-005 §3's cases. The one call that touches safety, whether an adapter's shell line may run outside a session's permission check, does not arise in this item (see Decisions to record, point 6) and is left to T-014, where the runner first runs tools by itself.
- **How to build is decided from the architecture views** (D-008): the extension points used are the development view's "A deterministic tool", "An adapter field", "A CLI command" and "A package"; the invariants kept are listed under Stages.

## Facts

Checked against `origin/main` at `b65beb9`.

The item's wording differs from the code in one place, so first: **the `commands:` map has placeholders by convention only; the engine expands none of them.** `brief.go:60-65` prints an adapter command verbatim, and `brief_test.go:82` expects `` `go test {packages}` `` with the braces left in. The placeholders in use are `{packages}` (`.claude/factory.yml:14`), `{prefix}` (`.claude/factory.yml:17`, `examples/kaze.factory.yml:11`), `{paths}`, `{id}` and `{branch}` (`examples/kaze.factory.yml:10,14`). D-007 §3 says tools take "the placeholders the `commands:` map already uses"; the item names four: `{id}`, `{branch}`, `{base}`, `{items_dir}`. Tool overrides are the first lines the engine expands, so this plan defines the expansion (Decisions to record, point 2). `commands:` stays unexpanded.

- `steps.Ctx` (`steps/steps.go:107-122`) carries `ID`, `Base`, `Items`, `Cmd func(string) string`, `Merge`, `Forge`, `BaseBranch`, `Input`; there is no tool function.
- `Step.Render` (`steps/steps.go:125-138`) registers only `cmd` and `merge` as template functions, with `missingkey=error`. Today a step containing `{{tool "x"}}` fails to parse: `function "tool" not defined`.
- `SkillCtx` (`steps/steps.go:142-153`) renders commands as prose ("the adapter's `gate` command") and the item as `$0`. `SkillFile` (`steps/steps.go:156-190`) renders the body with it.
- `steps` imports nothing from this module (`steps/steps.go:10-19`); the development view keeps it that way ("Dependencies point one way"). A tool function therefore goes into `Ctx` as a plain `func`, as `Cmd` does.
- No step names a tool yet: `grep -n 'tool' steps/*.md` finds none. AC-1's test has to render a step body of its own through the same context the brief uses.
- `brief.Build` builds the `steps.Ctx` inline (`internal/brief/brief.go:56-69`), from `e.Adapter`, after `steps.Get` (`brief.go:51`), so a test cannot hand it a step that is not embedded. The context needs to be a function of its own.
- `adapter.Adapter` (`internal/adapter/adapter.go:17-47`) has no `tools` field; `Commands map[string]string` (`adapter.go:29-31`) is the model to follow. `defaults()` (`adapter.go:90-115`) fills nothing for commands.
- `tools/process/architecture_test.go:108` requires every `yaml` field of `adapter.Adapter` to be named in the logical view, and `:37-70` every Go package in the development view's package map. A `tools` field and an `internal/tools` package fail `make check` until the views name them.
- `state.Engine.Ref` (`internal/state/state.go:231-237`) gives the ref and the name of the branch that claims an item, empty name when none. `Engine.Of` (`state.go:246-250`) errors with "no work item <ID>" for an unknown id.
- The item's worktree path is computed inside `runner.worktree` (`internal/runner/runner.go:404-411`: `session.worktrees`, default `../<repo>-worktrees`, joined with the id), and the id is checked against `idRe` (`runner.go:372`, `^[A-Z]+-\d+$`) before anything else (`runner.go:401`). `runner` will import `tools` in T-014, so `tools` cannot import `runner`.
- `cmd/factory` dispatches on `rest[0]` in one `switch` (`cmd/factory/main.go:100-192`) and ends with `unknown command` (`main.go:193`); every command but `inception` and `log` builds the engine first (`main.go:72-90`), so a broken item fails them all (BUG-002). The usage line is `main.go:51`. `cmd/factory` has no test file (`ls cmd/factory`; T-002 plans one).
- `runner.SafeCommands` (`internal/runner/runner.go:370`) does not hold `factory`, so an adapter cannot allow `Bash(factory:*)` to sessions without the operator's `--allow-cmd` (`TestTheAdapterCannotWidenPermissions`).
- The physical view's trust boundary (`docs/architecture/physical-view.md:53`) and the logical view's invariant 5 (`docs/architecture/logical-view.md:162`): the adapter is repository content and narrows, never widens, what sessions may do.
- The development view already reserves the extension point (`docs/architecture/development-view.md:135`), and the scenarios' planned table lists T-011 to T-014 (`docs/architecture/scenarios.md`, "Planned scenarios").

## Stages

Invariants kept, from the views' "For the next milestones": dependencies point one way (`steps` and `adapter` import nothing new; `tools` imports `adapter` and `state`; `brief` and `cmd/factory` import `tools`); steps are the only source and skills are generated; a state is a pure function of git and the forge (no tool output is read as state, and `Engine.Of` is untouched); the read-only commands stay free of side effects (`factory tools` writes nothing; `factory <tool>` is a new command that is allowed to); the adapter narrows, never widens (an override renders as its own command, so the session's permission check sees what runs); stateless processes; the engine's state function runs no repository command.

### Stage 1: `{{tool}}` renders, from the adapter or as `factory <name> <ID>` (AC-1)

Adds:

- `internal/tools/tools.go`: `Vars{ID, Branch, Base, ItemsDir}`; `Expand(line string, v Vars) string`, replacing `{id}`, `{branch}`, `{base}`, `{items_dir}` (superseded on quoting by D-012 §2: an empty or unsafe value is never quoted; it stays as its placeholder and running is refused, and overrides read `FACTORY_*` instead); `Render(a *adapter.Adapter, name string, v Vars) string`, giving `` `<expanded override>` `` when `a.Tools[name]` exists, else `` `factory <name> <ID>` ``.
- `internal/tools/tools_test.go`: expansion of each placeholder, quoting, the literal `{branch}` with no branch.
- `internal/adapter/adapter.go`: `Tools map[string]string \`yaml:"tools"\``, no default.
- `steps/steps.go`: `Ctx.Tool func(name string) string`; `Render` registers `tool`, falling back to `` `factory <name> <ID>` `` when `Tool` is nil (so contexts built in tests and elsewhere keep working); `SkillCtx.Tool` returns `` `factory <name> $0` ``.
- `internal/brief/brief.go`: `Ctx(e *state.Engine, id string) steps.Ctx` holds what `Build` built inline, with `Tool` from `tools.Render` and `Vars` from `e.Ref(id)`; `Build` calls it. No other change to the brief's text.
- Docs in the same commit: the logical view's adapter table gets `tools`, its steps paragraph gets `{{tool "name"}}`; the development view's package map gets `internal/tools` and its graph the new edges; `gotchas.md` gets the traps in "For the build session" below.

Test, reaching the system: `internal/brief/brief_test.go` `TestBrief` gains "T-011 AC-1: a step calling a tool renders factory <name> <ID> in the brief and factory <name> $0 in the skill": on the existing real-git fixture, a `steps.Step{Step: "x", Skill: "sf-x", Body: "Run {{tool \"claim\"}}."}` rendered with `brief.Ctx(e, "T-2")` contains `` `factory claim T-2` ``, and its `SkillFile()` contains `` `factory claim $0` ``. A second subtest (no AC) gives the fixture's adapter `tools: {claim: "bin/claim {id} {branch}"}` and expects `` `bin/claim T-2 feat/T-2-second` ``.

Leaves alone: running anything; every `steps/*.md` (no step calls a tool until T-012), so no skill changes; the brief's "Commands" section; `commands:` expansion.

### Stage 2: `factory <tool> <ID>` runs the built-in or the adapter's override (AC-2)

Adds:

- `internal/tools/tools.go`: `Tool` interface (`Name() string`, `Source() Source`, `Run(env Env, id string) error`); `Env{Engine *state.Engine, Root, Dir string, Stdout, Stderr io.Writer}`; `Source` is `built-in`, `adapter` or `path`; `Registry` with `New(a *adapter.Adapter, path string) *Registry`, `Get(name)` and `List()`. Precedence adapter, then path (stage 3), then built-in. `Run(reg, env, name, id)` checks the id against `^[A-Z]+-\d+$`, asks `Engine.Of(id)` so an unknown item fails before anything runs, fills `Vars` from `Engine.Ref`, and picks the directory.
- `internal/tools/noop.go`: the built-in `noop`, which prints `noop <ID>: nothing to do (<state>)` and touches nothing.
- `internal/tools/shell.go`: an adapter override runs as `sh -c <expanded line>` in `Env.Dir`, stdout and stderr passed through, with `FACTORY_ID`, `FACTORY_BRANCH`, `FACTORY_BASE`, `FACTORY_ITEMS_DIR` and `FACTORY_REPO` in its environment; an override using `{branch}` when no branch claims the item is refused before it runs; a non-zero exit is the tool's error.
- `internal/adapter/adapter.go`: `(*Adapter).WorktreePath(root, id string) string`, the path math moved out of `runner.worktree`; `runner.worktree` calls it (behaviour unchanged, covered by `TestStepResumesUntilTheStateIsReached` and `TestAWorktreeIsOnlyMadeForAnItemID`). `Env.Dir` is that path when it exists, else the repository root.
- `cmd/factory/main.go`: after the `switch`, a name the registry knows runs as `factory <name> <ID>` (exactly one argument); factory's own commands always win; the usage line names `<tool> <ID>`.
- `cmd/factory/tools_test.go` (not `main_test.go`, which T-002 will add): builds the binary into a temp dir with `go build`, makes a bare origin and a clone with one item and `.claude/factory.yml` on `origin/main`.
- Docs: the development view's command table (`factory <tool> <ID>` → `tools.Run`); the process view's runtime table and failure table (a tool that fails: `factory: tool <name>: …`, exit 1, nothing stored); the physical view's trust boundary (an override is repository content run by `factory <tool>`, which the operator or a session runs; a session's brief shows the override's own command, so its permission check sees it); scenario 12 below.

Test, reaching the system: `cmd/factory/tools_test.go` `TestTools` "T-011 AC-2: an adapter override renders in the brief and runs instead of the built-in": the fixture's adapter on `origin/main` has `tools: {claim: "bin/claim {id}", noop: "bin/claim {id}"}` with `bin/claim` a script that writes its arguments to a file; `brief.Ctx` on an engine of that clone renders `` `bin/claim T-1` `` for `{{tool "claim"}}`; the real binary run as `factory --offline claim T-1` leaves `T-1` in the file; `factory --offline noop T-1` runs the script too and prints nothing of the built-in's `nothing to do`. A subtest without an AC: `factory --offline noop T-1` with no override prints the built-in's line; `factory --offline noop 'T-1;x'` and `factory --offline noop T-99` exit 1 and run nothing.

Leaves alone: the runner's session loop (T-014); `SafeCommands`; any step file; `brief.Build`'s output.

### Stage 3: `factory-tool-<name>` on the path, and `factory tools` (AC-3, AC-4)

Adds:

- `internal/tools/path.go`: `New` scans each directory of `path` in order for regular, executable files named `factory-tool-<name>` with `<name>` matching `^[a-z][a-z0-9-]*$`; the first directory wins, as `exec.LookPath` does. Such a tool runs as `<file> <ID>` in `Env.Dir`, with the same `FACTORY_*` environment. Its `{{tool}}` rendering stays `` `factory <name> <ID>` ``: the brief is read from git, so it never depends on one machine's `PATH`.
- `Registry.List()` gives every name once, with its source, what it runs, and what it hides (`adapter, overrides built-in`, `path, overrides built-in`); a tool whose name is one of factory's commands is listed as `shadowed by factory <name>` and is never run.
- `cmd/factory/main.go`: `factory tools [--json]`, which needs only the adapter, not the engine (so it works while an item is broken, BUG-002) and writes nothing; a table `NAME  SOURCE  RUNS  NOTE`.
- Docs: the development view's command table (`factory tools` → `tools.Registry.List`); the physical view's pieces (`factory-tool-*` on the operator's `PATH`, an operator choice like `--allow-cmd`); scenario 12's tests; `docs/design.md`'s pluggable list is already right and stays.

Tests, reaching the system: `cmd/factory/tools_test.go` `TestTools` "T-011 AC-3: a factory-tool executable on the path is listed and runs for {{tool}} with the item id": a temp directory prepended to `PATH` holds `factory-tool-hello`, a script that writes `$@` and `$FACTORY_ID` to a file; `factory --offline tools` lists `hello` from `path`; `brief.Ctx` renders `{{tool "hello"}}` as `` `factory hello T-1` ``; the binary run with exactly those words leaves `T-1` in the file. "T-011 AC-4: factory tools lists every tool with where it comes from": with the adapter overriding `claim`, `hello` on the path and the built-in `noop`, `factory tools --json` gives `noop` → `built-in`, `claim` → `adapter`, `hello` → `path`; a `factory-tool-status` on the path is listed as shadowed and `factory status` still prints the status table.

Leaves alone: tools on the path being run by the runner (T-014); a check that every tool a step names exists (T-012 adds the first such step, and T-014 validates `before:`/`after:` against the registry).

### Scenario 12, added in stage 2 and completed in stage 3

"A step calls a tool, and a repository or the operator swaps it": `{{tool "claim"}}` renders through `brief.Ctx` and `tools.Render`; `factory claim T-7` resolves the adapter, then the path, then the built-in; the tool runs in the item's worktree (or the repository root) and reports; the next `factory state` reads whatever it committed. Guarantees: the brief depends only on git; the engine adds no rule; an id is checked before any line runs; a session sees the override's own command. Tests: the four `TestTools` and `TestBrief` subtests above. The planned-scenarios row for T-011 to T-014 narrows to T-012 to T-014.

## Decisions to record

One decision, written in stage 1 with the id `make next-id P=D` gives at that moment (D-009 today; T-007 may take it first). Written in stage 1 as D-012 (D-009 to D-011 were taken on other branches).

> **D-NNN — Tool overrides expand four placeholders, quoted, run in the item's worktree; tools resolve adapter, then path, then built-in; the brief shows an override's own command**
>
> **status**: proposed. **Accepted by**: nobody yet; every point is the agent's choice in planning T-011, under D-007.
>
> **Context**: D-007 says the adapter overrides a tool with "the placeholders the `commands:` map already uses", but the engine expands no placeholder in `commands:`; they are shown to sessions as written. A tool override is the first line the engine itself runs from the adapter, and `{{tool}}` the first template function whose answer depends on more than the adapter.
>
> **Decision**:
>
> 1. An override in `tools:` is one shell line run with `sh -c`, in the item's worktree (`session.worktrees/<ID>`) when it exists, else the repository root, since `claim` is what makes the worktree (agent's choice).
> 2. It expands `{id}`, `{branch}`, `{base}` and `{items_dir}` and nothing else; any other `{…}` is left as written. (Stale: values are refused, never quoted, and overrides get `FACTORY_*`; D-012 §2 is the record.) `{branch}` is the branch that claims the item; when none does, the brief shows `{branch}` as written and running the tool is refused (agent's choice). `commands:` stays unexpanded.
> 3. The same values go to every non-built-in tool's environment as `FACTORY_ID`, `FACTORY_BRANCH`, `FACTORY_BASE`, `FACTORY_ITEMS_DIR`, `FACTORY_REPO`; a path tool gets the id as its one argument (agent's choice).
> 4. A name resolves to the adapter's override, then a `factory-tool-<name>` on the path, then the built-in. The adapter is the repository's own choice and wins; `factory tools` says what each one hides. factory's own commands (`status`, `state`, `next`, `brief`, `step`, `run`, `inception`, `log`, `tools`) always win over a tool of the same name, which is listed as shadowed (agent's choice).
> 5. `{{tool "x"}}` renders the adapter's override, expanded, when there is one, else `factory x <ID>`, in the brief; in a skill always `factory x $0`. A path tool is never rendered by its file name, so the brief stays a function of git. Rendering does not check that `x` exists; running does (agent's choice).
> 6. Before running, the id must match `^[A-Z]+-\d+$` and be an item the engine knows. `factory` stays off `runner.SafeCommands`. Because a session's brief shows an override's own command, Claude Code's permission check sees the line that runs; the case where the runner runs an override with no session around it is T-014's to decide (agent's choice).
>
> **Consequences**: `factory <tool> <ID>` and `factory tools` exist with only `noop` built in; T-012 and T-013 add tools without touching the registry; T-012's `next-id <prefix>` and `new <kind> <ID>` take arguments beyond the id and widen `Tool.Run` then. The adapter's `tools:` is documented in the logical view; the inception step does not offer it, since a new repository starts on the built-ins.
>
> **Supersedes**: nothing; it fills in D-007 §2 and §3.

## For the build session

Traps found while planning, for stage 1 to write into `docs/gotchas.md` (the plan branch cannot: see the third):

- `{{tool}}` renders without checking that the tool exists; running it does.
- The placeholders in `commands:` (`{packages}`, `{prefix}`, `{paths}`, `{id}`) are never expanded by the engine; only those in `tools:` are (Facts, first paragraph).
- A plan session that commits anything outside `items_dir` (a gotcha, a doc fix) makes the item `building`, not `planned`: `state.hasWork` (`internal/state/state.go:401-404`) counts any commit beyond the base touching a path outside `items_dir`, a revert included. Traps found while planning go in this section.

## Verification

- Each stage: `make check` green (lint, every test including `tools/process`, build) and `go test -count=1 ./internal/tools ./internal/brief ./steps ./cmd/factory` for the touched packages.
- Stage 1: `go test -count=1 -run 'TestBrief' -v ./internal/brief` shows the "T-011 AC-1" subtest passing; `go test ./steps` passes with no skill regenerated (`git status skills/` clean).
- Stage 2: `go test -count=1 -run TestTools -v ./cmd/factory` shows "T-011 AC-2"; by hand, `make build && bin/factory noop T-011` prints the built-in's line and `bin/factory noop 'T-1;ls'` exits 1; `go test ./internal/runner` still passes after the worktree path moves.
- Stage 3: `-run TestTools -v` shows "T-011 AC-3" and "T-011 AC-4"; by hand, a `factory-tool-hello` script in a directory put first on `PATH` shows in `bin/factory tools` and `bin/factory hello T-011` passes it `T-011`; `bin/factory tools --json` parses.
- After the last stage: `bin/factory --fetch state T-011` reads `built`.
