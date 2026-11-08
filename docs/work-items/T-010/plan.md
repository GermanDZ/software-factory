# T-010 plan: model and effort per step, overridable, and a judge never weaker

Checked against `origin/main` at `b65beb9`.

**First, where the item's wording and the code part ways.**

- The item says "`runner.claude` and `brief.Build` resolve step then override". Resolving in two places would let them drift. `runner.Step` already takes its step from the brief (`internal/runner/runner.go:97-101`), and `factory brief --json` already prints `b.Step.Model` and `b.Step.Effort` (`cmd/factory/main.go:171-172`). So this plan resolves once, in `brief.Build`, with one function on the adapter. `runner.claude` passes on what it is given. AC-1's brief half then needs no change in `cmd/factory`.
- The item says the check runs "once before the first session". `factory run` reloads the adapter for every engine it builds (`cmd/factory/main.go:92-98`), so the adapter can change between steps of one run. The check runs at the top of every `Runner.Step`, before the worktree is made. That is before the first session of a `run`, and before each later one. It is pure and cheap.
- There is no judge step on `origin/main` yet (`ls steps/`: build, inception, plan, ship). T-007 adds the first one, `judge-questions`, on opus (T-007's plan, `origin/feat/T-007-questions-judge`). AC-2's test therefore puts a judge step into the library through a seam on `Runner`. A no-AC test checks the shipped library itself. That test passes trivially until the first judge lands.

Invariants kept (logical view, "For the next milestones", and the process and development views):

- A state is a pure function of git and the forge: no state rule changes, and nothing reads the run log.
- The run log stays write-only: it gains a field, nothing more.
- The adapter narrows, never widens: a model or effort that could be read as a flag is refused, never passed through.
- Steps are the only source and skills are generated: the override never touches a skill, so a skill run by hand keeps its frontmatter (D-006 §3).
- Dependencies point one way: `adapter` and `steps` import nothing new. The resolution function takes and returns strings, and the order check takes a resolver func.
- Judge after, by state: the check validates configuration before a session. It never grades work (D-006 §2 calls it "configuration validation, not a gate on work").
- Bounded, and stateless: nothing new is stored.

Extension points used:

- "An adapter field": `adapter.Adapter`, `defaults()` (nothing to default), the logical view's table, `examples/*.yml`, the inception step.
- "A step or judge": `steps/<name>.md` frontmatter gains `judges_step`.
- The process view's row "Per-step model overrides (T-010)" (`docs/architecture/process-view.md:125`). It is honoured one call earlier: the brief, which the runner already uses, carries the resolved model.

Parallel items:

- T-007 adds the adapter field `judges:` (a list of judge names).
- T-011 adds the adapter field `tools:`.
- This plan adds `models:` to the adapter and `judges_step:` to a step's frontmatter. It deliberately does not name the step field `judges`, so `judges` in the logical view keeps one meaning.
- None of the three edits another's field or default.

## Owner questions

None.

## Answers taken

- The adapter's field is `models: {<step>: {model, effort}}`, keyed by step name (`build`, not `sf-build`), as D-006 §3 writes it. D-006.
- The override applies to `factory step` and `factory run`. A skill run by hand keeps its frontmatter. The run log records the model and the effort. D-006 §3.
- The order is haiku < sonnet < opus. A judge whose model ranks below the judged step's is refused before any session, with an error naming both. D-006 §2.
- No prose about models goes into any step body: the frontmatter and the adapter are the only places. D-006 §4.
- Choosing a model from the item's kind or size is out of scope. The item's Scope says so.
- A full model id, or any name outside the three, skips the order check with a logged note. The item's Notes say so.
- Resolution happens in one place, `brief.Build`, through `adapter.(*Adapter).ModelFor`. The runner uses the brief's step. (agent's choice; D-NNN §1)
- An override is applied field by field: `{effort: low}` alone keeps the step's model. (agent's choice; D-NNN §1)
- A judge step names the step it judges with a frontmatter field, `judges_step: <step>`. A naming convention cannot work: `judge-questions` judges `plan`. The field is not called `judges`, because T-007 gives the adapter a `judges:` list. (agent's choice; D-NNN §2)
- `judges_step` must name another step in the library, or `steps.All` refuses the library. A dangling name is a broken library, like a missing `model` (`steps/steps.go:97`). (agent's choice; D-NNN §2)
- The order check covers every judge step in the library, whether or not the adapter's `judges:` (T-007) enables it. A disabled judge costs nothing to check, and enabling it later must not reveal a bad configuration only at run time. (agent's choice; D-NNN §3)
- Effort is passed through but never ordered or ranked. D-006 orders models only. (agent's choice; D-NNN §3)
- `factory step` and `factory run` refuse two more things before any session (stage 1), with no AC:
  - a `models:` key that names no step, since a typo would silently do nothing;
  - a model or effort outside `^[A-Za-z0-9][A-Za-z0-9._:\[\]-]*$`, since a value starting with `-` could be read by `claude` as a flag. This keeps "the adapter narrows, never widens".
  (agent's choice; D-NNN §4)
- `factory brief` refuses nothing. It starts no session, and it reports the resolved model and effort even when a step would be refused. (agent's choice; D-NNN §4)
- `factory inception` keeps its step's frontmatter. It runs before the repository has an adapter, with a default one (`internal/runner/runner.go:262`). Its run log entry gains `effort` like every other entry. (agent's choice; D-NNN §1)

## Facts

- `internal/adapter/adapter.go:17-47`: `Adapter` has no `models` field. `:49-58`: `Session` holds `permission_mode`, `allowed_tools`, `max_budget_usd`, `worktrees`, `retries`. `:90-115`: `defaults()` fills nothing a nil map would need. `:6-12`: the package imports only the standard library and `yaml`.
- `steps/steps.go:25-41`: `Step` has `Model` and `Effort` (`:30-31`) and no field naming a judged step. `:97`: `parse` refuses a step without `model`. `:44-66`: `All` parses every embedded file, checks the file name and sorts. It does no check across steps. `:69-80`: `Get` returns the `Step` by value, so overwriting `Model` on the copy changes nothing shared.
- `steps/steps.go:166-169`: `SkillFile` writes `model:` and `effort:` from the step's frontmatter. The override never reaches a skill.
- `steps/plan.md:6-7` and `steps/build.md:6-7`: opus, medium. `steps/ship.md:6-7`: sonnet, medium. `steps/inception.md:7-8`: opus, high. These match D-006's context.
- `internal/brief/brief.go:51`: `Build` takes the step with `steps.Get`. `:55`: `a := e.Adapter` is in hand. `:187`: it returns `Brief{Step: st, …}`. The brief text never prints the model.
- `cmd/factory/main.go:167-175`: `brief --json` prints `"model": b.Step.Model, "effort": b.Step.Effort`. Once `Build` resolves the step, AC-1's JSON half holds with no change here.
- `cmd/factory/main.go:53`: the runner is built with no `Claude`. `internal/runner/runner.go:309-312`: an empty `Claude` means `claude` from `PATH`. A test can therefore put a fake `claude` first on `PATH` and run the real binary. `cmd/factory` has no test file today (`ls cmd/factory`: `main.go`).
- `cmd/factory/main.go:92-98`: `r.Engine` reloads the adapter from `origin/main` on every call (`loadAdapter`, `:204-214`).
- `internal/runner/runner.go:92-112`: `Step` builds the engine, then the brief, then the worktree (`:102`, a side effect: `git worktree add`), then calls `claude`. A check that must come "before any session starts", and before anything is created, goes between `:96` and `:97`.
- `internal/runner/runner.go:184-216`: `Run` calls `Step` for each pick and returns its error at once (`:206-208`). So an error from `Step` stops a run before any session of that step.
- `internal/runner/runner.go:320-323`: the command line is `--model st.Model`, then `--effort st.Effort` when it is set. `:313-316`: `checkSession` runs first and its error stops the call. This is the existing pattern for refusing configuration.
- `internal/runner/runner.go:57-74`: `Entry` has `Model` (`:63`) and no `Effort`. `:113-114`: `Step` fills `Model: st.Model`. `:267`: `Inception` fills `Model: st.Model`.
- `internal/runner/runner_test.go:26-38`: the fake `claude` ignores its arguments. `:61-63`: the test builds its adapter in code and injects `Claude` and `Engine`. No test inspects the command line or the log's model.
- `tools/process/architecture_test.go:104-112`: every top-level `yaml` field of `steps.Step` and `adapter.Adapter` must appear in backticks in `docs/architecture/logical-view.md` (`named`, `:35`). So `models` and `judges_step` go into the view in the commit that adds them. Nested fields (`ModelOverride`) are not checked, but the view names them anyway.
- `docs/architecture/logical-view.md:39` (class `Step`), `:44-48` (class `RunLogEntry`: no model or effort), `:117` (the `model`, `effort` row), `:133-144` (the adapter table), `:150` (the run log fields) and `:180` (extension point "A step or judge") are what this item changes there.
- `docs/architecture/process-view.md:125` (the T-010 row), `docs/architecture/scenarios.md:203` (the T-010 planned row) and `docs/design.md:84` ("T-010 adds the adapter's override") go stale when this lands.
- `steps/inception.md:49-66`: the adapter template the inception session writes has no `models:`. `examples/kaze.factory.yml` and `examples/studiolo.factory.yml` have none either.

## Stages

### Stage 1: the adapter's `models:` overrides a step's model and effort, and the run log records both (AC-1, AC-3)

Changes:

- `internal/adapter/adapter.go`:
  - Add `type ModelOverride struct { Model string \`yaml:"model"\`; Effort string \`yaml:"effort"\` }`.
  - Add `Models map[string]ModelOverride \`yaml:"models"\`` to `Adapter`, documented as "per step name; a field left empty keeps the step's".
  - Add `func (a *Adapter) ModelFor(step, model, effort string) (string, string)`. It returns the override's non-empty fields over the step's own, and it is nil-safe for an adapter built in code.
  - `defaults()` is unchanged.
- `internal/brief/brief.go`: after `steps.Get` (`:51`), `st.Model, st.Effort = a.ModelFor(st.Step, st.Model, st.Effort)`. Nothing else changes, and the brief's text stays the same.
- `internal/runner/runner.go`:
  - `Entry` gains `Effort string \`json:"effort,omitempty"\``. `Step` (`:113`) and `Inception` (`:267`) fill it from `st.Effort`.
  - New `checkModels(a *adapter.Adapter, lib []steps.Step) (notes []string, err error)`, called at the top of `Step` before `brief.Build`. Any note goes through `r.logf`. In this stage it refuses:
    - a `models:` key that is not a step name, with the error `models.<key>: no step <key> (steps: build, inception, plan, ship)`;
    - a model or effort that does not match `^[A-Za-z0-9][A-Za-z0-9._:\[\]-]*$`.
  - New field `Runner.Steps func() ([]steps.Step, error)`. When it is nil, `steps.All` is used. It is the library `checkModels` sees, and it is a seam like `Engine` and `Claude`.
- `steps/inception.md`: the adapter template gains a commented example under `session:`. Then run `go test ./steps -update` (regenerates `skills/sf-inception/SKILL.md`). The example:
  ```yaml
  # models:            # per step; a field left out keeps the step's own
  #   build: {model: sonnet, effort: low}
  ```
- `examples/kaze.factory.yml`: the same commented example.
- Docs in the same commit:
  - `docs/architecture/logical-view.md`:
    - class `Adapter` gains `models`; class `RunLogEntry` gains `model, effort`;
    - the `model`, `effort` row (`:117`) adds "overridden per step by the adapter's `models` for `factory step` and `run`; a skill run by hand keeps the frontmatter";
    - the adapter table gains a `models` row (default none);
    - the run log fields gain `effort`.
  - `docs/architecture/process-view.md`:
    - scenario 3's wording in "One step" says the model and effort are the step's as the adapter overrides them;
    - the T-010 row (`:125`) becomes "Built: resolved in `brief.Build` by `adapter.ModelFor`; checked in `runner.checkModels`";
    - the failure table gains "the adapter names an unknown step or a malformed model in `models`: refused before any session; fix the adapter".
  - `docs/architecture/development-view.md`:
    - the package map lists `ModelOverride`, `ModelFor` (adapter) and `checkModels` (runner);
    - "Not covered yet" says `cmd/factory` now has one end-to-end test (`models_test.go`), and the rest is T-002's.
  - `docs/architecture/scenarios.md`: a new scenario, "A repository runs a step on another model", with the AC-1 and AC-3 tests; the summary table gets its row.
  - `docs/design.md:84`: the override is now present tense.

Tests, reaching the system:

- `cmd/factory/models_test.go` `TestModelOverride`, `t.Run("T-010 AC-1: an adapter with models build sonnet low runs the build session with --model sonnet --effort low, and brief --json reports them")`.
  - Setup: `go build` the real binary into a temp dir. Make a bare `origin` and a clone holding one feature item `T-1` with a criterion. Push `.claude/factory.yml` on `origin/main` with `models: {build: {model: sonnet, effort: low}}`.
  - Put a fake `claude` first on `PATH`. It writes its arguments one per line to a file, reads stdin, and prints `{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"x"}`. The empty session id means one attempt, then stuck.
  - Run `factory --offline --json brief T-1 --step build`. Its JSON has `model: sonnet` and `effort: low`.
  - Run `factory --offline step T-1 --step build`. It exits 0, and the recorded arguments hold `--model` followed by `sonnet` and `--effort` followed by `low`.
  - A second run with no `models:` on the base gives `opus` and `medium`, the step's own. That shows the override is what changed them.
- `internal/runner/runner_test.go` `TestTheRunLogRecordsModelAndEffort`, `t.Run("T-010 AC-3: every run log entry records the model and the effort the session ran with")`.
  - The existing two-attempt fixture (retry, then advanced) runs with an adapter that has `models: {build: {effort: high}}`, parsed through `adapter.Parse`.
  - Both lines of `runs.jsonl`, decoded as `Entry`, have `model: opus` (the step's) and `effort: high` (the override).
- A no-AC subtest in the same file, "an unknown step or a flag-like model in models is refused before any session". It covers `models: {biuld: …}` and `models: {build: {model: "--dangerously-skip-permissions"}}`. In each case `Step` returns an error naming the key. The fake `claude`, which touches a marker file when run, never ran, and no worktree directory exists.

Leaves alone:

- Every `steps/*.md` frontmatter. No default changes.
- `.claude/factory.yml`: this repository keeps the step defaults.
- `cmd/factory/main.go`: the JSON already reads `b.Step`.
- `internal/state`, and the skills other than `sf-inception`.

### Stage 2: a judge never runs weaker than the work it judges (AC-2)

Changes:

- `steps/steps.go`:
  - `Step` gains `JudgesStep string \`yaml:"judges_step"\``, meaning "the step whose work this judge judges".
  - `All` refuses a `judges_step` that names no other step in the library, or names the step itself.
  - New `var ModelOrder = []string{"haiku", "sonnet", "opus"}` and `func ModelRank(model string) (int, bool)`. This is the one order table the item asks for, in `steps`.
  - New `func CheckJudges(lib []Step, resolve func(step, model, effort string) (string, string)) (notes []string, err error)`. For each step with `JudgesStep`, it resolves both models.
    - If either model has no rank, the step is skipped with the note `judge-x runs on claude-…, which the order haiku < sonnet < opus does not rank: not checked`.
    - Otherwise, a judge ranking below the judged step is an error. Example: `judge-x runs on sonnet (adapter models.judge-x) but judges build, which runs on opus (step build): a judge never runs weaker than the work it judges (D-006)`.
    - Each side says whether its model came from the step or the adapter, so the operator knows which file to fix.
  - It returns every violation joined, not just the first.
- `internal/runner/runner.go`: `checkModels` calls `steps.CheckJudges(lib, a.ModelFor)` after stage 1's checks.
- If T-007 has merged by then: `steps/judge-questions.md` gains `judges_step: plan`, then run `go test ./steps -update`. If not, T-007's build adds it (see "For the build session").
- Docs in the same commit:
  - `docs/architecture/logical-view.md`:
    - the steps table gains `judges_step`;
    - "Key invariants" gains 6: "A judge never runs weaker than the work it judges", with `TestJudgesAreNeverWeaker` and the runner's check;
    - the extension point "A step or judge" names `judges_step`.
  - `docs/architecture/scenarios.md`: the new scenario gains its AC-2 trigger, the refusal path and the tests, and the T-010 planned row (`:203`) is removed.
  - `docs/architecture/process-view.md`: the failure table gains "a judge is configured weaker than the step it judges: refused before any session, naming both".
  - `docs/design.md` "Models": the check, and full ids being unchecked.
  - Write the decision file from the draft below. Take its id with `make next-id P=D` at that moment.
  - Add the two gotchas from "For the build session" to `docs/gotchas.md`.

Tests, reaching the system:

- `internal/runner/runner_test.go` `TestAJudgeIsNeverWeaker`, `t.Run("T-010 AC-2: a judge set below the step it judges is refused by step and run, naming both, before any session starts")`.
  - The library is the real `steps.All()` plus a `judge-x` step, injected through `Runner.Steps`. `judge-x` has `judges_step: build`, `from: [built]` and `to: [built]`.
  - The fixture's fake `claude` touches a marker file when it runs.
  - (a) `judge-x` at `model: haiku` in the step, with no adapter override: `r.Step("BUG-1", "")` errors. The error contains `judge-x`, `haiku`, `build` and `opus`.
  - (b) `judge-x` at `opus` in the step, with the adapter (through `adapter.Parse`) setting `models: {judge-x: {model: sonnet}}`: the error names `adapter models.judge-x`.
  - (c) `r.Run(5, 0)` on configuration (b) returns the same error, with no results.
  - In every case the marker file is absent, and so is the item's worktree.
  - (d) `models: {judge-x: {model: claude-haiku-4-5}}` is not refused. The note is written to `Runner.Out`, and the session runs.
- `steps/steps_test.go` `TestJudgesAreNeverWeaker` (no AC):
  - the shipped library passes `CheckJudges` with no override;
  - a synthetic library whose judge names a missing step is refused by the same validation `All` uses (factor it as `validate(lib)` so the test can call it);
  - `ModelRank` orders haiku < sonnet < opus and does not rank `claude-opus-4-1` or `opusplan`.

Leaves alone:

- Any state rule.
- `brief.Build`: it never refuses.
- The adapter's `judges:` (T-007).
- Ranking full model ids by family.

## Decisions to record

### D-NNN — The adapter's `models:` is resolved once, in the brief; a judge step names what it judges with `judges_step`; the order check validates configuration before any session

**status**: proposed. **Accepted by**: nobody yet. Every point is the agent's choice in planning T-010, under D-006.

**Context**: D-006 sets the rule (declared per step, overridable per step in the adapter, a judge never weaker), and T-010 builds it. Left open were:

- where the override is resolved;
- how a judge says which step it judges;
- which judges are checked;
- what else about `models:` is refused.

**Decision**:

1. `adapter.(*Adapter).ModelFor(step, model, effort)` is the one resolver, applied once in `brief.Build`. `factory brief`, `factory step` and `factory run` therefore see the same model and effort. An override is applied field by field. `factory inception` runs before the repository has an adapter and keeps its step's frontmatter. A skill run by hand keeps its frontmatter (D-006 §3).
2. A judge step names the step whose work it judges with `judges_step: <step>` in its frontmatter. `steps.All` refuses a name that is not another step. The field is not `judges`, which T-007 gives the adapter for the list of judges a repository runs.
3. The order is `steps.ModelOrder`: haiku < sonnet < opus. It applies to every judge step in the library, whether or not the adapter enables it, and to the resolved models of both sides. A model outside the three (a full id, `opusplan`, `sonnet[1m]`) is not ranked, and the check is skipped with a logged note. Effort is never ordered.
4. Before any session, `factory step` and `factory run` refuse:
   - a judge configured weaker than the step it judges;
   - a `models:` key that names no step;
   - a model or effort outside `^[A-Za-z0-9][A-Za-z0-9._:\[\]-]*$`, so an adapter cannot slip a flag to `claude`.

   This validates configuration and never grades work (D-001, D-006 §2). `factory brief` refuses none of these, since it starts no session.

**Consequences**:

- A repository lowers a step's cost in one place, and it sees the effect in `factory log` (`model`, `effort`).
- Every new judge step (T-007, T-008, T-009) declares `judges_step`.
- A full model id can run a judge weaker than its work. The note in the run's output is the only signal. Ranking ids by family is a later call.

**Supersedes**: nothing; it fills in D-006 §2 and §3.

## Verification

- Stage 1:
  - `go test -count=1 ./internal/adapter ./internal/brief ./internal/runner ./cmd/factory ./steps ./tools/process` passes.
  - `go test -count=1 -run 'TestModelOverride|TestTheRunLogRecordsModelAndEffort' -v ./cmd/factory ./internal/runner` shows the "T-010 AC-1" and "T-010 AC-3" subtests passing. Then `make check`.
  - By hand, in a scratch clone with `models: {build: {model: sonnet, effort: low}}` given with `--config`: `bin/factory --offline --config <file> --json brief <ID> --step build` prints `"model": "sonnet"` and `"effort": "low"`.
  - `bin/factory --json brief T-010 --step build` in this checkout still prints `opus` and `medium`.
  - `git status skills/` shows only `sf-inception` changed.
- Stage 2:
  - `go test -count=1 -run 'TestAJudgeIsNeverWeaker|TestJudgesAreNeverWeaker' -v ./internal/runner ./steps` shows "T-010 AC-2". Then `make check`.
  - By hand: `--config` with `models: {judge-questions: {model: sonnet}}` (when T-007 has landed) makes `bin/factory --config <file> step <ID>` fail with an error naming `judge-questions`, `sonnet`, `plan` and `opus`. No worktree is created and nothing is added to `runs.jsonl`.
- Both stages: `make roadmap` lists every item, and `bin/factory --fetch state T-010` reads `building`, then `built`.

## For the build session

These are traps found while planning. The plan phase cannot commit outside `docs/work-items/`, so stage 2 adds the first two to `docs/gotchas.md`.

- **`git worktree add <dir> -b <branch> origin/main` makes the new branch track `origin/main`.** The first push must be `git push -u origin <branch>`; a bare `git push` refuses.
- **Before the build, commit only under `items_dir`.** `hasWork` counts any commit outside `docs/work-items/` as work. A plan session that also edits `docs/gotchas.md` moves its item from `planned` to `building`. Note: `origin/feat/T-011-tool-registry` already has a `docs/gotchas.md` commit on its plan branch.
- **T-007 and T-010 meet at `steps/judge-questions.md`.**
  - If T-007 has merged when stage 2 is built, add `judges_step: plan` to that step and regenerate the skills.
  - If T-010 merges first, T-007's build must add `judges_step: plan` itself. Otherwise its judge goes unchecked: the library test passes, because no step declares a judge.
  - Say so in the stage 2 pull request.
- **Scenario numbers collide.** T-011's plan also adds a "scenario 12". Whoever merges second renumbers, and fixes the summary table and any cross-reference.
- **`cmd/factory` tests share one package (`main`).** T-011 plans `cmd/factory/tools_test.go` with its own helper that builds the binary, and T-002 plans `main_test.go`. Name this file's helpers distinctly (`buildForModels`, `fakeClaudeOnPath`), or reuse T-011's helper if it is on the base by then. Build the binary once per test function, not per subtest.
- **The decision id.** T-007's plan drafts D-009 and T-011's drafts the next free one. Take the id with `make next-id P=D` right before writing the file, and fix the plan's "D-NNN" references in the same commit.
- **`yamlFields` checks only top-level fields** (`tools/process/architecture_test.go:104-112`). `models` and `judges_step` must appear in backticks in the logical view, or `make check` fails. `model` and `effort` inside `models` are not checked, so name them in prose anyway.
- **`Entry.Effort` uses `omitempty`, but the fake `claude` path never leaves it empty for these steps.** AC-3's test must decode each line and check the field. It must not just grep for `"effort"`: an `effort` key in the session's own result text could match.
