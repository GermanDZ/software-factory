# T-014 plan: The runner runs a step's before and after tools itself, so a session is only the part that needs a model

## Owner questions

None.

## Answers taken

- **The runner runs tools itself, with no model, around the session, and the state still decides** (D-007 §2, accepted). So the runner running a tool, an adapter override included, is already the owner's call; it is not a new trust question.
- **An adapter `tools:` line has the same trust as `commands:`** (D-012 §10, accepted): repository content read from the base (D-010). The runner runs exactly what `factory <tool> <ID>` would run, picked by name from engine-owned step frontmatter; the repository chooses only the implementation, never which tools run or when.
- **A failing tool stops its list, and is reported with its error; it never marks the item stuck by itself** (D-007 §5).
- **After tools are `gate`, `evidence`, `pr` in that order; a red gate exits 1 and stops the list before `pr`** (D-021, Consequences).
- **Before-tool failure, after-tool failure, the retry prompt, the log shape and which steps change** are the item's Notes; the spec judge passed them (`judgments/spec.md`). This plan records them as D-047 (below).

## Facts

The code today (checked on this branch, at `7e69b28`):

- `steps.Step` has no `before`/`after` fields: `steps/steps.go:27-53`. `parse` validates required fields only (`steps/steps.go:94-117`); unknown YAML keys are ignored, so `before:` in a step file today is silently dropped.
- `steps_test.go` is package `steps` and already imports `internal/state` (`steps/steps_test.go:1-13`). `internal/tools` imports `adapter`, `state`, `items`, never `steps` outside tests (`internal/tools/new_test.go:9` is the only one), so the steps test may import `internal/tools` with no cycle.
- The built-in tools are the unexported `builtIns` slice: `noop`, `next-id`, `new`, `claim`, `done`, `gate`, `evidence`, `pr` (`internal/tools/registry.go:91`). There is no exported list of names. `next-id` and `new` take other arguments than one item (`internal/tools/nextid.go:23`, `internal/tools/new.go:35`; `tools.ArgsOf`, `internal/tools/registry.go:65-72`).
- `tools.New(a, path, commands)` builds a registry; `commands` (factory's own subcommands, which shadow tools) lives only in `cmd/factory/main.go:50`. `tools.Run` prefixes every error with `tool <name>:` (`internal/tools/registry.go:171-176`) and resolves `Dir` to the item's worktree when it exists, else the main worktree (`internal/tools/registry.go:228-233`).
- `runner.Runner` has no registry (`internal/runner/runner.go:34-45`); `cmd/factory` makes it at `cmd/factory/main.go:74` and runs tools only through the dispatch at `cmd/factory/main.go:253-257`.
- `runner.Step` builds the brief (`internal/runner/runner.go:177`) before it makes the worktree (`internal/runner/runner.go:182`), then loops attempts (`internal/runner/runner.go:192-252`). The brief records `b.State` and the step; `From` and the `Back` check use `b.State.State` (`internal/runner/runner.go:186`, `:235`).
- With no branch, `runner.worktree` makes the worktree detached at the base (`internal/runner/runner.go:628-635`); `claim` adds the worktree or switches the runner's detached one onto the branch (`internal/tools/claim.go` doc on `Run`, lines 52-62). So running claim before `r.worktree` lets `r.worktree` reuse claim's worktree.
- The brief's "Where the item stands" prints `- Branch: \`<branch>\`` when a branch claims the item, else `- Branch: none yet; branch from …` (`internal/brief/brief.go:123`, `:125`). That line is what AC-1's "the brief says the branch exists" reads.
- `retryPrompt(id, st, now, runErr)` names the state, branch, missing criteria, notes and the session's error (`internal/runner/runner.go:268-289`); it has no place for a tool's error.
- `runner.Entry` has no `tools` field (`internal/runner/runner.go:122-147`); `turns` and `cost_usd` come only from the session (`internal/runner/runner.go:200`).
- `factory log` counts a step per entry with `attempt == 1` and a retry per entry with `attempt > 1` (`internal/runner/report.go:83-89`). So a before-tool failure logged as one attempt-1 entry counts one step, and tool runs inside an entry add nothing.
- `factory step` returns `r.Step`'s error before `report` runs (`cmd/factory/main.go:151-155`); `main` prints `factory: <err>` on stderr and exits 1 (`cmd/factory/main.go:41-46`). A stuck step with no error exits 0 today.
- `runner.Run` returns on any `Step` error (`internal/runner/runner.go:320-326`), so a before-tool failure returned as an error would end a whole `factory run` (the BUG-009 shape, gotchas "the engine reads git").
- The plan step starts from `ready` or `claimed` (`steps/plan.md:8`) and its body claims with `{{tool "claim"}}` (`steps/plan.md:23`), rendered in the skill as `factory claim $0` (`steps/steps.go:177`).
- Runner tests fake `claude` with a shell script on a temp clone of a bare origin (`internal/runner/runner_test.go:27-61`); the real binary is driven with a fake `claude` through `plugRun`/`plugEnv` (`cmd/factory/plugin_test.go:82`, `:96`).
- Docs that say T-014 is still to come: `docs/architecture/logical-view.md:7` ("Planned: tools the runner runs around a session"), `docs/architecture/process-view.md:159`, `docs/architecture/development-view.md:183` ("Still to come in T-014"), `docs/architecture/physical-view.md:60` ("the engine never runs one on its own (that is T-014's to decide)"), `docs/architecture/scenarios.md:676` (planned scenario row).

## Stages

The invariants kept (process view, "Invariants a change must not break"): judge after, by state (the state still decides every outcome); the engine runs no repository command in the state function (tools run in the runner, never in `Engine.Of`); the run log is append-only, one line per attempt, written before `Step` returns by any path once anything ran; bounded (tools run once per attempt, before tools once per step); optional (the plan skill run by hand still shows `factory claim`). Extension point used: process view "Where new runtime pieces plug in", row "Tools the runner runs before or after a session": `runner.Step`, around the `claude` call; and the logical view's "A step or judge" row for the new step fields.

### Stage 1: `before:` and `after:` in a step, checked against the built-ins (AC-7)

- `steps/steps.go`: `Step` gains `Before []string \`yaml:"before"\`` and `After []string \`yaml:"after"\``. New `CheckTools(all []Step, known func(name string) error) error`: for every name in a step's `Before` and `After`, `known` returning an error gives `steps/<step>.md: before: <tool>: <why>` (or `after:`), all of them joined. Kept out of `parse` so `steps` stays free of `internal/tools`.
- `internal/tools/registry.go`: exported `BuiltIn(name string) error`: nil for a built-in that takes one item; `no such tool` for a name not in `builtIns`; `takes <usage>, not an item id` for `next-id` and `new` (the runner hands a listed tool the item's id only, agent's choice, D-047 §1).
- `steps/steps_test.go`: `TestStepToolsAreKnown` (`T-014 AC-7`): `CheckTools(All(), tools.BuiltIn)` is nil; and `CheckTools` over a synthetic step with `before: [nope]` and `after: [next-id]` fails, the message naming the step and each tool.
- How the test reaches the system: `go test ./steps`, part of `make check`, over the real step files.
- Docs: logical view's step table gains `before`, `after`; development view's tool row.
- Leaves alone: the runner, every step file's frontmatter (nothing lists tools yet).

### Stage 2: before tools run, then the brief, then the session (AC-1, AC-2)

- `internal/runner/runner.go`:
  - `Runner` gains `Tools func(a *adapter.Adapter) *tools.Registry`; nil means `tools.New(a, os.Getenv("PATH"), nil)`. `cmd/factory/main.go:74` sets it to `tools.New(a, os.Getenv("PATH"), commands)`, so shadowing matches `factory <tool>`.
  - New `ToolRun{Name string; Seconds float64; Result string /* ok | failed */; Error string}` and `Entry.Tools []ToolRun \`json:"tools,omitempty"\``.
  - `runTools(id string, names []string) ([]ToolRun, error)`: for each name, a fresh `r.Engine()`, `tools.Run(reg, tools.Env{Engine: e, Stdout: out, Stderr: out}, name, []string{id})` with `out` `r.Out` (or `io.Discard`), so `factory step`'s stdout stays the report; stops at the first error and returns it (already `tool <name>: …`). Logs `factory: <id>: tool <name> ok|failed: <err>`.
  - `Step`: after `checkModels`, `brief.Build(e, id, stepName)` once to resolve the step; when `st.Before` is non-empty, run the before tools. On failure: record one entry (attempt 1, outcome `stuck`, zero turns and cost, `from` the state read before the tools, `reached` from a fresh engine's read if it succeeds, `error` the tool error, `tools` the runs so far including the failing one), and return `res` (not advanced, `Attempts` 0) with a `*ToolError` wrapping it. On success: a fresh engine and `brief.Build(e, id, st.Step)` again, pinned to the step resolved first so the brief can't drift to another step, then the worktree and the attempts as today. The before runs go on attempt 1's entry. `res.From` stays the state before the tools (agent's choice, D-047 §4).
  - `Run`: a `*ToolError` from `Step` is treated as stuck: the item is skipped for the rest of the run, the run goes on (agent's choice, D-047 §2).
- `cmd/factory/main.go:151-155`: print the report when `res` is non-nil, then return the error, so `factory step` shows the row and `factory: tool claim: …` and exits 1.
- Tests (`internal/runner/runner_test.go`), with a package-level `var stepOverride func(*steps.Step)` in `runner` (test hook, set only in tests, applied right after the step is resolved) so a test lists tools on a real step without editing its file:
  - `T-014 AC-1`: a ready feature item, no branch; `before: [claim]` on `plan`; the fake `claude` records `git branch --show-current`, `git ls-remote origin` and its stdin; the branch is the session's current branch and on origin before the session started, and the prompt holds `- Branch: \`feat/T-1-…\``.
  - `T-014 AC-2`: the adapter's `tools: {claim: "echo nope >&2; exit 3"}`; `r.Step` returns an error naming `tool claim`; the fake `claude` never ran (no marker file); the run log has one entry: `outcome` stuck, `turns` 0, `error` naming `claim` and the exit, `tools` `[{name: claim, result: failed}]`. And through the binary (`cmd/factory`, `plugRun`, the same override with `--config`): stderr names `tool claim` and its error, exit non-zero.
- How the tests reach the system: `runner.Step` on a temp clone of a bare origin with a fake `claude`; the real `factory step` binary for AC-2's exit and output.
- Docs: process view's "One step" diagram and text (before tools, then the brief, then the worktree); scenario 3 or a new scenario 25 naming the tests; physical view's trust line at `:60`.
- Leaves alone: after tools, `retryPrompt`, every step file.

### Stage 3: after tools after each attempt, in the log and the retry prompt (AC-3, AC-4, AC-5, AC-6)

- `internal/runner/runner.go`: after each attempt's `claude` call and before `r.reread`, `runTools(id, st.After)`; their runs are appended to the attempt's entry's `Tools`. A failure stops the list; its error joins `entry.Error` (`"; "`-joined after the session's, as at `:219`), and is logged on `r.Out` (`factory: T-1: tool gate failed: …`). The outcome is still what the fresh engine reads. `retryPrompt` gains a `toolErr error` argument: when non-nil, `The factory ran tool <name> after your turn and it failed: <err>. Fix what it names, commit, and end your turn.` before the closing line.
- No change to `report.go`: counts stay per entry.
- Tests (`internal/runner/runner_test.go`, `stepOverride` again, the tools as adapter overrides `gate`/`evidence`/`pr` that append their name to a file outside the repository and exit 0 or 1 as the test sets):
  - `T-014 AC-3`: `after: [gate, evidence, pr]`; the file reads `gate evidence pr` and its mtime/content shows they ran after the fake session wrote its marker; the entry's `tools` names are `gate, evidence, pr` in that order, each `ok`.
  - `T-014 AC-4`: `evidence` exits 1; `pr` never ran; the entry's `error` names `tool evidence` and its stderr; `r.Out` (the `factory step` progress output) names it too; through the binary, stderr names it.
  - `T-014 AC-5`: two cases. The session leaves the item short and `gate` fails: attempt 1 is `retry`, the resumed prompt (the fake keeps its stdin per call) carries `tool gate` and the error. The session reaches the state and `gate` fails: the entry is `advanced` with `error` holding the gate's error.
  - `T-014 AC-6`: a step with `before: [noop]` and `after: [noop]` over a retry then advance: `turns` and `cost_usd` equal the fake's numbers; attempt 1's `tools` lists the before and after runs, attempt 2's only the after run, each with name, seconds > 0 or = 0 and result; `runner.Report` over the log gives the same steps and retries as the same run with no tools.
- How the tests reach the system: `runner.Step` with a fake `claude` in a temp clone; `runner.ReadLog`/`Report` over the written log; the binary for AC-4's output.
- Docs: logical view's run-log paragraph (`tools`: `name`, `seconds`, `result`, `error`); process view diagram (after tools before the re-read; the retry prompt names a failed tool); the scenario's tests.
- Leaves alone: every step file; ship's gate loop.

### Stage 4: the plan step claims through the runner (AC-8)

- `steps/plan.md`: `before: [claim]`; the body keeps `Claim it: {{tool "claim"}}`. `make skills` regenerates `skills/sf-plan/SKILL.md` (the frontmatter is not copied into the skill, so its text is unchanged; regenerate anyway and let `TestSkillsInSync` say so).
- Test (`cmd/factory`, new `cmd/factory/around_test.go`, `T-014 AC-8`): the real binary, `factory step T-1` on a ready feature item with no branch and a fake `claude` that records `git ls-remote origin` and its stdin: the claim branch exists on origin before the session, the prompt says `- Branch: \`feat/T-1-…\``; and `skills/sf-plan/SKILL.md` holds `factory claim $0`.
- How the test reaches the system: the built binary with a fake `claude` first on `PATH`, `FACTORY_PLUGIN_DIR` set, on a temp clone; the skill file read from the module root.
- Docs: process view; scenarios (the planned row at `:676` stays planned for ship, reworded: the plan step's claim is built, ship's loop is the later item); development view's tool row ("Still to come in T-014" removed).
- Leaves alone: `steps/judge-spec.md`, `steps/build.md`, `steps/ship.md` (item Scope).

## Decisions to record

### D-047 — The runner runs a step's `before:` and `after:` tools with the item's id; a failing before tool stops the step, a failing after tool is reported and the state decides

**status**: proposed. **Context**: D-007 §2 and §5 say the runner runs a step's before and after tools; T-014 decides how. **Decision**:

1. **What a listed tool gets** (agent's choice). The runner runs each listed tool as `factory <name> <ID>` would: through the registry (adapter override, then `factory-tool-<name>` on `PATH`, then the built-in; factory's own commands shadow), with the item's id as its only argument and a fresh engine per tool. So `before:`/`after:` may name only tools that take one item; `steps.CheckTools` with `tools.BuiltIn` refuses an unknown name, or `next-id` and `new`, at `go test ./steps`. The tool's output goes to the runner's progress output, never to `factory step`'s stdout.
2. **A failing before tool** (the item's Notes). The list stops and no session starts. One run-log entry: attempt 1, outcome `stuck`, zero turns and cost, the tool's error in `error`, the runs so far in `tools`. `factory step` prints its report and the error and exits non-zero. It never marks the item (D-007 §5). Under `factory run` the item is skipped for the rest of the run, as a stuck one is, and the run goes on (agent's choice): one repository's broken override must not end a run over every item.
3. **A failing after tool** (the item's Notes). After every attempt's session, the after list runs before the state is re-derived; a failure stops it, its error joins the entry's `error` and the progress output, and the outcome is what the state reads. On `retry` the resumed prompt names the tool and its error; on `advanced`, `sent back` or `stuck` the step ends as without tools.
4. **Order and pinning** (agent's choice). Before tools run once per step, before the first attempt and before the worktree; then the brief is built again from a fresh engine, pinned to the step first resolved, so the brief shows what the tools left (the claim's branch). `from` stays the state read before the tools.
5. **Log shape** (the item's Notes). A `tools` list on the attempt's entry (`name`, `seconds`, `result` `ok`|`failed`, `error`); no separate lines, so `factory log`'s steps and retries do not change. `turns` and `cost_usd` stay the session's.
6. **Steps** (the item's Scope). Only `plan` gains `before: [claim]`, keeping its `{{tool "claim"}}` line for the hand-run skill; claim run twice changes nothing. Ship's gate loop, judge-spec and build lists are a later item.

**Consequences**: the plan session no longer spends turns on the claim. The trust line in the physical view changes: the runner now runs an adapter override on its own, which D-012 §10 already ranks with `commands:`. A test hook (`runner.stepOverride`) lets runner tests list tools on a real step.

## Verification

- Stage 1: `go test -count=1 ./steps ./internal/tools`; add `before: [nope]` to a step locally and see `go test ./steps` name the step and `nope`, then revert.
- Stage 2: `go test -count=1 ./internal/runner ./cmd/factory -run 'T014|Before|Around'` (whatever names the build picks); by hand, `bin/factory --config <cfg with tools: {claim: "exit 3"}> --offline step T-1 --step plan` in a scratch clone exits 1 and names `tool claim`, and `bin/factory log --raw` shows the entry with `tools`.
- Stage 3: `go test -count=1 ./internal/runner`; `bin/factory log` over the test's log gives the same counts as without tools.
- Stage 4: `make skills` leaves no diff beyond what the test expects; `go test -count=1 ./cmd/factory ./steps`.
- Each stage: `make check` green; `bin/factory state T-014` names the stage's AC-n as named.

## For the build session

- **The architecture docs say T-014 is still to come** in five places; fix them in the stage that makes each stale: `docs/architecture/logical-view.md:7`, `docs/architecture/process-view.md:159` and the "One step" diagram, `docs/architecture/development-view.md:183`, `docs/architecture/physical-view.md:60` (the trust line: after T-014 the runner runs a listed tool, an override included, on its own), `docs/architecture/scenarios.md:676`.
- **`yaml.Unmarshal` ignores unknown keys in a step's frontmatter**, so a `before:` typo (`befor:`) is silently dropped; `CheckTools` cannot see it. Worth a gotcha line in `docs/gotchas.md` (no new check: D-001).
- **`runner.Run` returns on any `Step` error** (`internal/runner/runner.go:320-326`). Return the before-tool failure as a typed error and treat it as stuck in `Run`, or one broken override ends the whole run.
- **`tools.Run` writes to `Env.Stdout`**: hand it the runner's progress writer, not `os.Stdout`, or tool output interleaves with `factory step`'s report table.
- **`brief.Build` with an empty step name picks the state's next**; after a before tool the next may differ. Rebuild with `st.Step`, not `stepName`.
- **Claim fetches and builds its own engine** (`internal/tools/claim.go`, `Run`); the runner's engine is stale after it. Take a fresh `r.Engine()` for every tool and after the list.
- **A fake `claude` in runner tests reads stdin with `cat > /dev/null`** (`internal/runner/runner_test.go:28`); a test that checks the prompt must save it (`cat > ../prompt-$n.md`) instead.
- **Process note for gotchas** (from this session): a plan session whose turn ended with `exit status 1` before it committed was resumed by the runner; commit the plan as soon as it is written.

## Read first

- `docs/architecture/process-view.md#one-step`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#the-run-log`
- `docs/architecture/development-view.md#extension-points`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/scenarios.md#3-factory-step-a-session-falls-short-is-resumed-advances`
- `docs/architecture/scenarios.md#12-a-step-calls-a-tool-and-a-repository-or-the-operator-swaps-it`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
