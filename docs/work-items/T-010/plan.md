# T-010 plan: A repository overrides each step's model and effort in its adapter, and a judge is never configured weaker than the work it judges

## Owner questions

None.

## Answers taken

- The adapter may override `model` and `effort` per step as `models: {<step>: {model, effort}}`; the override applies to `factory step` and `factory run`, and a skill run by hand keeps its frontmatter (D-006 §3).
- A judge's model is at least the model of the step it judges, in the order haiku < sonnet < opus, and the engine refuses a configuration that breaks it before any session starts, as configuration validation and not a gate on work (D-006 §2, D-001).
- The model lives only in step frontmatter, never in step prose (D-006 §4).
- The adapter is read from the base, so a `models:` change on a branch takes effect when it merges (D-010).
- None of these touches scope, money beyond the adapter's budgets, safety or privacy (D-005): an override can make a session cheaper or dearer per session, but `max_budget_usd` and `--budget` still bound it. Every other call below is the agent's choice, drafted as D-040.

## Facts

Checked against the code at `origin/main` 1e22d1d. The item's wording matches the code: the runner already passes the step's model and effort, and nothing overrides them.

- `steps.Step` has `Model` and `Effort` from the frontmatter (`steps/steps.go:30-31`); `parse` refuses a step without a model (`steps/steps.go:102-103`). No field names which step a judge judges (`steps/steps.go:25-46`).
- The steps' models today: plan opus/medium (`steps/plan.md:6-7`), build opus/medium (`steps/build.md:6-7`), ship sonnet/medium (`steps/ship.md:6-7`), judge-questions opus/medium (`steps/judge-questions.md:6-7`), judge-tests opus/medium (`steps/judge-tests.md:6-7`), item opus/medium (`steps/item.md:7-8`), inception opus/high (`steps/inception.md:7-8`). So the shipped steps already keep the order.
- judge-questions starts from `questioned`, which only the plan step reaches (`steps/judge-questions.md:8`, `steps/plan.md:9`): it judges plan. judge-tests starts from `built`, which only build reaches (`steps/judge-tests.md:8`, `steps/build.md:9`): it judges build.
- `SkillFile` writes `model` and `effort` into the skill's frontmatter and nothing else from those fields (`steps/steps.go:193-196`), so a new step field does not reach `skills/` unless `SkillFile` writes it.
- `adapter.Adapter` has no `Models` field (`internal/adapter/adapter.go:23-63`). Its `judges` field names which judges run, and its comment says explicitly not "which step a judge reviews, nor any model" (`internal/adapter/adapter.go:58-62`).
- `adapter` imports no package of this module, and `steps` only yaml and text/template; the view holds that as an invariant (`docs/architecture/development-view.md:79`, `:164`).
- `brief.Build` takes the step with `steps.Get` and returns it in `Brief.Step` (`internal/brief/brief.go:58`, `:76`); `brief.Project` does the same for project steps (`internal/brief/brief.go:431-433`).
- `factory --json brief` prints `b.Step.Model` and `b.Step.Effort` (`cmd/factory/main.go:229-236`), so it reports whatever `brief.Build` puts in `Brief.Step`.
- `runner.Step` gets its step from `brief.Build` (`st := b.Step`, `internal/runner/runner.go:171-175`), makes the worktree (`:176`), then calls `r.claude` (`:189`). `factory run` reaches sessions only through `r.Step` (`internal/runner/runner.go:306`).
- `r.claude` passes `--model st.Model` and, when set, `--effort st.Effort` (`internal/runner/runner.go:539-541`).
- `runner.Entry` has `model` and no `effort` (`internal/runner/runner.go:122-144`); its `Model` is set from `st.Model` in `Step` (`:190`), `Inception` (`:374`) and `File` (`:448`).
- `runner.File` gets its step from `brief.Project` with the adapter (`internal/runner/runner.go:433`, `:446`); `runner.Inception` builds an adapter in code with no repository adapter to read (`internal/runner/runner.go:368-369`).
- `agents/sf-ac-reviewer.md:4-5` is opus/medium; the ship step starts it as a subagent, not through the runner, so no adapter override reaches it.
- The inception step's adapter template has no `models:` (`steps/inception.md:50-69`).
- The CLI tests already run the built binary with a fake `claude` first on `PATH` that writes its argv to a file (`plugFake`, `plugEnv`, `plugRun`, `cmd/factory/plugin_test.go:64-105`), and the runner tests use a fake `claude` script (`internal/runner/runner_test.go:27-39`).
- `tools/process/architecture_test.go:114-121` fails when a step or adapter field's yaml name is not in the logical view.
- Views that name this as future work: `docs/architecture/process-view.md:152` (extension point "Per-step model overrides (T-010)"), `docs/architecture/scenarios.md:550` (planned scenario), `docs/architecture/logical-view.md:133`, `:165`, `:171`, `:189`, `docs/design.md:94` ("T-010 adds the adapter's override per step").

Invariants kept (logical view, "For the next milestones"): a state is still a pure function of git and the forge (the override changes how a session runs, never what state is read); the adapter narrows, never widens (a model and an effort are not permissions); the run log stays write-only for the engine. Development view: `adapter` and `steps` still import no package of this module. Extension points used: "An adapter field" (logical view: `adapter.Adapter`, `defaults()`, the table, `examples/*.yml`, the inception step), "A step or judge" (a new frontmatter field), and process view's "Per-step model overrides (T-010)", where `claude` builds `--model` and `--effort`.

## Stages

### Stage 1: the adapter's `models:` override (AC-1)

- `internal/adapter/adapter.go`: `Models map[string]ModelOverride` (`yaml:"models"`), `ModelOverride{Model, Effort string}`, and `(*Adapter).ModelFor(step, model, effort string) (string, string)`: the override's non-empty fields win, each field on its own (an override with only `effort` keeps the step's model). Strings in, strings out, so `adapter` still imports nothing of the module.
- `internal/brief/brief.go`: `Build` and `Project` set `st.Model, st.Effort = e.Adapter.ModelFor(st.Step, st.Model, st.Effort)` right after `steps.Get`. Then `factory --json brief`, `runner.Step`, `runner.File` and `r.claude` all see the resolved step with no change of their own. Inception keeps the frontmatter (no adapter yet).
- Test: `cmd/factory/models_test.go` `TestModelOverrides`, `t.Run("T-010 AC-1: …")`: a clone with a ready bug `BUG-1` and an adapter `models: {build: {model: sonnet, effort: low}}` (by `--config`), the built binary run with `plugFake`'s claude on `PATH` (`plugEnv`, `plugRun`, a plugin dir as `plugin_test.go` makes one): `factory step BUG-1` leaves an args file with `--model` then `sonnet` and `--effort` then `low`; `factory --json brief BUG-1` prints `"model": "sonnet"`, `"effort": "low"`. A second case without `models:` keeps `opus`/`medium`. Reaches the system through the binary's argv and stdout.
- Leaves alone: `steps/*.md` and `skills/` (a skill run by hand keeps its frontmatter, D-006 §3), the order check (stage 3), the run log (stage 2).
- Docs in the same commit: logical view's adapter table (`models`), `examples/*.yml` (a commented `models:` line), the inception template's commented example (`steps/inception.md`, then `make skills`), process view's extension row turned into a sentence on where the override resolves, design.md §Models' "T-010 adds" sentence to the present tense.

### Stage 2: the run log records the effort (AC-3)

- `internal/runner/runner.go`: `Entry.Effort string` (`json:"effort,omitempty"`, so a line written before T-010 reads as it did), set from `st.Effort` beside `Model` in `Step`, `Inception` and `File`.
- Test: `internal/runner/models_test.go` `TestTheLogRecordsModelAndEffort`, `t.Run("T-010 AC-3: …")`: `bugRepo` with the existing `fakeClaude`, an adapter in code with `Models: {"build": {Model: "sonnet", Effort: "low"}}`; `r.Step("BUG-1", "")` writes two attempts; every line in `runs.jsonl` has `"model":"sonnet"` and `"effort":"low"`. A second case runs `r.File` with a fake that files an item (or reuses `file_test.go`'s fake) and checks its line names the item step's model and effort. Reaches the system through the run log file the runner writes.
- Leaves alone: `runner.Report` and `factory log`'s table (no new column; `factory log --raw` shows the field); `tools/bench` reads `Model` only and keeps doing so.
- Docs: logical view's run log field list gains `effort`.

### Stage 3: a judge is never configured weaker than what it judges (AC-2)

- `steps/steps.go`: a frontmatter field `judges: <step>` (the step whose work this one judges), and the order table in one place: `var ModelOrder = []string{"haiku", "sonnet", "opus"}` and `func CheckOrder(all []Step) (notes []string, err error)`. For each step with `judges`, it finds the judged step (an unknown name is an error), and when both models are in `ModelOrder` and the judge's ranks lower, returns an error naming both, e.g. `judge-tests runs sonnet, weaker than build's opus, the work it judges (haiku < sonnet < opus, D-006)`. When either model is not in the table (a full model id, or an alias like `opus[1m]`), it skips that pair and returns a note naming it. `SkillFile` does not write `judges`, so `skills/` do not change.
- `steps/judge-questions.md`: `judges: plan`; `steps/judge-tests.md`: `judges: build`. `TestStepsMatchTheGraph`'s neighbour in `steps/steps_test.go`: a test that every `judges` names an item step and that the shipped steps pass `CheckOrder` with no error.
- `internal/runner/runner.go`: `func (r *Runner) checkModels(a *adapter.Adapter) error`: refuses a `models:` key that names no step (an error listing the step names: a typo would otherwise silently keep the frontmatter), resolves every step through `a.ModelFor`, runs `steps.CheckOrder`, logs each note with `r.logf`. `Step` calls it right after `r.Engine()`, before `brief.Build`, the worktree and any session; `Run` calls it once before its loop, so a refused adapter picks nothing.
- Tests: `cmd/factory/models_test.go` `TestJudgesAreNeverWeaker`, `t.Run("T-010 AC-2: …")`: an adapter `models: {judge-tests: {model: sonnet}}` (build stays opus); `factory step BUG-1` and `factory run` each exit non-zero, stderr names `judge-tests`, `sonnet`, `build` and `opus`, the fake's args file does not exist (no session started) and no `<worktrees>/BUG-1` was made. Also `models: {build: {model: haiku}, judge-tests: {model: sonnet}}` runs (judge above the work). Unit cases in `steps/steps_test.go` `TestCheckOrder`, `t.Run("T-010 AC-2: a step that sets a judge below the step it judges is refused, naming both")` with steps built in code (the step half of the criterion: the embedded steps cannot be made to break it from outside), and a full model id that skips with a note. Reaches the system through the binary's exit code, stderr and the absence of the fake's args file.
- Docs: logical view's step field table (`judges`) and adapter row for `models` (unknown keys are refused by `step` and `run`), process view (the check before the first session), scenarios.md: the planned row at `:550` becomes a scenario quoting `TestModelOverrides`, `TestJudgesAreNeverWeaker`, `TestTheLogRecordsModelAndEffort` and `TestCheckOrder`; D-040's file.

## Decisions to record

### D-040 — The adapter's `models:` resolves in the brief, a judge step names the step it judges with `judges:`, and the order check runs in `factory step` and `factory run`

**Date**: 2026-11-11

**status**: proposed

**Accepted by**: —

**Context**: D-006 asks for a per-step override in the adapter, a run log that records model and effort, and an order check (haiku < sonnet < opus) that refuses a judge configured below the work it judges. T-010 builds it. Several calls D-006 leaves open.

**Decision**:

1. `models:` is a map of step name (`build`, not `sf-build`) to `{model, effort}`. Each field overrides on its own; an empty one keeps the step's. A key that names no step is refused by `factory step` and `factory run`, naming the steps there are (agent's choice: a typo silently keeping opus would cost money unnoticed).
2. The override is resolved once, in `brief.Build` and `brief.Project`, through `adapter.ModelFor`, so `factory brief --json`, `factory step`, `factory run` and `factory file` agree. `factory inception` and a skill run by hand keep the frontmatter (agent's choice).
3. A judge step names the step whose work it judges in its frontmatter, `judges: <step>`: judge-questions `judges: plan`, judge-tests `judges: build` (agent's choice over a naming convention, which would break for a judge whose name is not `judge-<step>`; the adapter's `judges:` names which judges run and is unrelated).
4. The order table is `steps.ModelOrder`, the one place it is written, and `steps.CheckOrder` applies it. A model not in the table (a full id, an alias with a suffix) skips the check for that pair with a note in the run's output, never an error (agent's choice, as the item asks).
5. Only the model is ordered; effort is passed as written and not compared or validated (agent's choice: Claude Code owns its effort names, and D-006 orders models only).
6. The check runs at the start of `runner.Step`, before the brief, the worktree and any session, and once before `runner.Run`'s loop. `factory brief` does not run it (it starts no session).
7. The `sf-ac-reviewer` subagent that the ship step starts keeps its own frontmatter model (opus); no adapter override reaches it (agent's choice; out of T-010's scope, since the runner does not start it).
8. The run log's `effort` is omitted when empty, so lines written before T-010 read unchanged.

**Consequences**: a repository sets `models: {build: {model: sonnet, effort: low}}` and sees it in `factory brief --json`, the session's argv and `factory log --raw`. Setting a judge below its work fails `factory step` and `factory run` before anything is spent. A new judge step adds `judges:`. The adapter's `models:` is read from the base like every other field (D-010).

**Supersedes**: nothing.

## Verification

- Stage 1: `go test -count=1 ./cmd/factory -run TestModelOverrides` and `./internal/adapter ./internal/brief`. Manually: put `models: {build: {model: sonnet, effort: low}}` in a temp adapter and run `bin/factory --config <it> --json brief T-010 --step build | grep -E '"(model|effort)"'`; without `--config` it still reads `opus`/`medium`.
- Stage 2: `go test -count=1 ./internal/runner -run TestTheLogRecordsModelAndEffort`; `tail -1 .git/factory/runs.jsonl` after any real `factory step` shows `"effort"`.
- Stage 3: `go test -count=1 ./steps ./internal/runner ./cmd/factory -run 'TestCheckOrder|TestJudgesAreNeverWeaker|TestSteps'`. Manually: a temp adapter with `models: {judge-tests: {model: haiku}}` and `bin/factory --config <it> step T-010` exits non-zero naming judge-tests, haiku, build and opus, and no claude process starts.
- Every stage: `go test ./steps -update` leaves `skills/` unchanged except the inception skill (stage 1's template), and `make check` is green (it runs the architecture test that wants `models` and `judges` in the logical view).

## For the build session

- **`judges` is two different fields.** The adapter's `judges:` (a list of judge names that run, `internal/adapter/adapter.go:58-62`) and the step's new `judges:` (one step name it judges) share a yaml name. Say which in each doc sentence; the architecture test checks step fields and adapter fields separately, so both must appear in their own tables in the logical view.
- **Resolve the override in `brief.Build`, not in `r.claude`.** `cmd/factory/main.go:234` prints `b.Step.Model` for `brief --json`; resolving only in the runner would leave AC-1's brief half false. `runner.Step` already takes its step from the brief.
- **Run the check before `r.worktree`** (`internal/runner/runner.go:176`): AC-2 says before any session, and a worktree made for a refused run is litter the test should catch.
- **`plugFake` reports no session id**, so the runner stops after one attempt and the item reads `claimed`/`ready`; that is fine for AC-1 and AC-2, which read argv and the exit code. For AC-3's two-attempt log use `internal/runner`'s `fakeClaude` instead.
- **`adapter` must not import `steps`** (development view invariant): `ModelFor` takes and returns strings; the unknown-key check lives in the runner, which imports both.
- **A `models:` change on this repository's own adapter takes effect only once merged** (gotchas, "The adapter is read from origin's default branch first"); test with `--config`.
- **Stale docs to fix with the code:** `docs/architecture/process-view.md:152` (extension row), `docs/architecture/scenarios.md:550` (planned row), `docs/architecture/logical-view.md:133`, `:165` ("nor on which model" stays true for the adapter's `judges`), `:171`, `:189`, `docs/design.md:94`.
- **Edit `steps/inception.md`, then `go test ./steps -update`**: the template is inside a fenced YAML block in the step body; a commented line (`# models: {build: {model: sonnet, effort: low}}`) keeps the template valid YAML.

## Read first

- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#the-run-log`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#where-new-runtime-pieces-plug-in`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios.md#planned-scenarios-not-built-yet`
- `docs/design.md#models`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
