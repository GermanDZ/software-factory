# T-039 plan: A judge's verdict file records the rules it judged by (the step's content hash and the factory release), the model and the effort it ran with, beside the subject's sha

## Owner questions

None.

## Answers taken

- The engine supplies the four values; the brief renders them and the judge copies them. The runner never rewrites a verdict (the item's Notes, agent's choice; drafted below as D-NNN §1).
- The fields are informational only: never routed on, never a note when absent, never a parse error (D-001, D-005 §1; the item's Scope "Out"; drafted below as D-NNN §4).
- The owner judge's verdicts, under `<decisions>/judgments/` and `<items_dir>/<ID>/judgments/owner.md`, carry the same fields (the item's Notes, agent's choice; D-NNN §5).
- `model` and `effort` are the values after the adapter's `models:`, resolved once in `brief.Build` through `Adapter.ModelFor` (D-040 §2). The run log takes them from the same `b.Step` (D-040 §8), so the verdict and the log line cannot differ for a session the runner starts.
- `step_hash` is the git blob id of the embedded `steps/<step>.md`, 12 hex digits (agent's choice; D-NNN §2). It is more than "a short hex prefix": `git log --find-object=<prefix>` (after expanding it with `git rev-parse`) finds the exact text of the rubric in this repository's history.
- `release` comes from a new package, `internal/release`, which holds what `factory version` prints today (agent's choice; D-NNN §3). `internal/brief` cannot read `cli.Version`, since `cmd/factory/internal/cli` imports `internal/brief`.
- `factory status --json` gains `verdicts` on each row: one entry for each verdict the derivation read and found current, with `judge`, `verdict`, `sha` and the four fields, each four omitted when empty (agent's choice; D-NNN §6). "Current" means what the engine already means by it, so a stale verdict is not listed; its note stays.
- The item says `factory --version`; the command is `factory version` (`cmd/factory/internal/cli/cli.go:128-129`). The plan uses `factory version`.

## Facts

- A verdict's frontmatter is parsed into `state.Verdict{Judge, Verdict, SHA, Body, Note}` (`internal/state/state.go:880-886`) by `Engine.Verdict` (`internal/state/state.go:891-904`); a decision's is parsed by `Engine.DecisionVerdict` into the same struct (`internal/state/decisions.go:109-122`).
- Both read through `items.Frontmatter`, which calls `yaml.Unmarshal` without `KnownFields` (`internal/items/items.go:188-200`). An unknown key is dropped, so an older binary reads a new verdict unchanged, and an old verdict parses into the new struct with the new fields empty. AC-3 needs no code for parsing.
- Where each judge's verdict is read and found current: questions `Engine.planned` (`internal/state/state.go:847-878`, current at :866), tests `Engine.tested` (`internal/state/state.go:932-960`, current after the `OwnWorkUnchangedSince` case at :956), spec `Engine.spec` (`internal/state/state.go:1191-1196` onwards; the function starts at :1191), the item's owner verdict `Engine.owner` (`internal/state/state.go:1757-1762` onwards), and a decision's owner verdict in `decisionOf`'s `judged` (`internal/state/decisions.go:155-176`). The tests verdict is read a second time at `internal/state/state.go:1045`, not for routing.
- `state.State` is what `status --json` prints (`internal/state/state.go:103-134`; `print` in `cmd/factory/internal/cli/cli.go:801-823`, wrapped in `runner.StatusRow` when there are estimates). It has no verdict field today.
- The step library is embedded with `//go:embed *.md` (`steps/steps.go:23-24`); `steps.All` reads each file (`steps/steps.go:61-84`) and `parse` splits it (`steps/steps.go:100-`). `Step` has no hash field (`steps/steps.go:27-59`).
- A step's body is a `text/template` rendered with `steps.Ctx` (`steps/steps.go:126-153`, `Render` at :160-180). `SkillCtx` (`steps/steps.go:184-199`) is what the generated skills use; it has no item and no adapter.
- `brief.Build` resolves the model and effort with `a.ModelFor` and then renders the body with `Ctx(e, id)` (`internal/brief/brief.go:87-89`); `brief.Ctx` builds the context (`internal/brief/brief.go:554-584`). `brief.Project` does the same for project steps (`internal/brief/brief.go:506-509`).
- `factory brief --json` prints `model` and `effort` from `b.Step` already, and no `step_hash` or `release` (`cmd/factory/internal/cli/cli.go:413-424`).
- The runner takes the session's model and effort from the brief's step (`internal/runner/runner.go:289-293`; built again at :337) and writes them on every run-log line (`internal/runner/runner.go:306`, :366, :388-391; `Entry.Model`, `Entry.Effort` at :181-184). `--model` is passed from `st.Model` (`internal/runner/runner.go:1160`). `r.stepOverride` (:294-296) is a test hook that may change `st` after the brief.
- The release string: `main.version` is set by `-ldflags -X` (`cmd/factory/version.go:3-7`, `Makefile:75`, `Makefile:89`), copied to `cli.Version` in `main` (`cmd/factory/main.go:29`), and `versionString` falls back to the module version, then `dev` (`cmd/factory/internal/cli/version.go:12-20`). Only `main.go` and `version.go` name `cli.Version`.
- The four judge steps write their frontmatter from a fenced example: `steps/judge-spec.md:61-65`, `steps/judge-questions.md:65-69`, `steps/judge-tests.md:97-101`, and `steps/judge-owner.md:71-75` for a decision, with the item's owner verdict described in prose at `steps/judge-owner.md:106-107` and :135-136. Every judge step sets `effort` (`steps/judge-*.md:7`), so a rendered `effort:` is never empty on this repository.
- `TestTheTestsJudgeCarriesTheReviewersRubric` (`steps/steps_test.go:240-`) compares the reviewer's numbered and bulleted rules with the judge-tests body; new lines in the frontmatter example are neither, so it is unaffected.
- `factorytest.Parity` briefs `T-1` in-process and through the binary and fails on any difference (`cmd/factory/internal/factorytest/parity.go:14-22`); its fixture sets `judges: []` (`parity.go:134`), so T-1's brief is the plan's, which carries no release. `factorytest`'s binary is built without `-ldflags` (`cmd/factory/internal/factorytest/bin.go:41`), `binary_test.go` builds with `-X main.version` (`cmd/factory/binary_test.go:19`).
- A runner test's fake `claude` reads the prompt on stdin (`internal/runner/spec_test.go:15-28`, `cat > /dev/null`) and writes the verdict itself; `cmd/factory/sessiontest/models_test.go:48-97` checks `brief --json`'s model and effort and the session's `--model`/`--effort` through the built binary with `--config`.
- The logical view describes each verdict's frontmatter (`docs/architecture/logical-view.md:94`, :96, :98, :195), the step fields (:138-152) and the brief (:151), and lists "A verdict" under extension points (:229-231). The development view's package map lists every package (`docs/architecture/development-view.md:37-60`); `tools/process/architecture_test.go` fails when a package is missing from it (D-008 §4).
- Today's verdicts carry `judge`, `verdict` and `sha` only, e.g. `docs/work-items/T-030/judgments/spec.md`.

Invariants kept (logical view, "Invariants a change must not break"): a state is a pure function of git and the forge (no field of the four is read for routing); a judge's verdict enters the model only as a file on the item's branch. Extension points used: "A verdict" (fields on `state.Verdict`, read with `Engine.Verdict`/`DecisionVerdict`), and the step/brief context (`steps.Ctx`, filled in `brief.Build`).

## Stages

### Stage 1: the brief names the four values and the judge writes them (AC-1, AC-2)

Changes:
- `internal/release/release.go` (new): `var Version string` and `func String() string`, the logic of `cli.versionString` moved here. `cmd/factory/main.go` sets `release.Version = version`; `cli.versionString` and `cli.Version` go, `factory version` prints `release.String()`. `cmd/factory/version.go`'s comment names the new target.
- `steps/steps.go`: `Step.Hash string` (`yaml:"-"`), set in `All` to the first 12 hex digits of the git blob id of the embedded bytes (`sha1("blob <len>\x00" + bytes)`). `steps.Ctx` gains `StepHash`, `Release`, `Model`, `Effort`. `SkillCtx` fills them with placeholders that tell a person to copy the line `factory brief $0 --step <step> --json` prints (`<step_hash from factory brief --json>` and so on).
- `internal/brief/brief.go`: `Build` and `Project` set the four fields on the context after `ModelFor`, from `st.Hash`, `release.String()`, `st.Model`, `st.Effort`, before `Render`.
- `steps/judge-spec.md`, `judge-questions.md`, `judge-tests.md`, `judge-owner.md`: each frontmatter example gains `step_hash: {{.StepHash}}`, `release: {{.Release}}`, `model: {{.Model}}`, `effort: {{.Effort}}`, and a sentence that the four are copied as written; judge-owner's two prose descriptions of `owner.md` name them too. `go test ./steps -update` regenerates `skills/sf-judge-*/SKILL.md`.
- `cmd/factory/internal/cli/cli.go`: `brief --json` adds `step_hash` and `release`.
- Docs in the same commit: the logical view (step fields, brief, each verdict paragraph), the development view (the new package, its row and arrows), a scenario `docs/architecture/scenarios/T-039.md`, design.md "Judges" one sentence.

Tests and how they reach the system:
- `internal/brief/brief_test.go`, `T-039 AC-1`: for each of `judge-spec`, `judge-questions`, `judge-tests`, `judge-owner` (the last on a decision fixture and on a `needs-owner` item), `brief.Build` against the real-git fixture with an adapter whose `models:` moves the judge (e.g. `{judge-spec: {effort: high}}`) has the lines `step_hash: <steps.Get(step).Hash>`, `release: <release.String()>`, `model:` and `effort:` equal to `b.Step.Model`/`b.Step.Effort` and to the override.
- `cmd/factory/statustest/brief_test.go` (or a new `verdictfields_test.go` there), `T-039 AC-1`: the built binary's `--json brief <ID> --step judge-tests` (and the other three) with `--config`: the JSON's `step_hash`, `release`, `model`, `effort` equal the values in its `brief` text, and `release` equals what the same binary's `version` prints.
- `steps/steps_test.go`: `Hash` is 12 hex digits and equals `git hash-object steps/<name>.md`'s prefix for every step (one test, no AC).
- `internal/runner/` (new `verdictfields_test.go`), `T-039 AC-2`: a fake judge that copies the `step_hash:`, `release:`, `model:` and `effort:` lines from the prompt on stdin into the verdict it writes, run through `Runner.Step` and through `Runner.Run`, with an adapter override on the judge's effort: the verdict file's frontmatter parses with all seven fields, and its `model` and `effort` equal the run-log line's `model` and `effort` for that session.

Leaves alone: `state` (nothing reads the fields yet), routing, existing verdict files, `agents/sf-ac-reviewer.md`, the run log's format.

### Stage 2: old verdicts route as before, and `status --json` reports the fields (AC-3, AC-4)

Changes:
- `internal/state/state.go`: `Verdict` gains `StepHash` (`yaml:"step_hash" json:"step_hash,omitempty"`), `Release`, `Model`, `Effort`, and JSON tags on `Judge`, `Verdict`, `SHA` (`Body`, `Note` stay out of JSON). `State` gains `Verdicts []Verdict` `json:"verdicts,omitempty"`. Each place that finds a verdict current (questions, tests, spec, item owner, and a decision's `judged`) appends it, before its routing switch returns; no case, note or route changes.
- Docs: the logical view's verdict paragraphs say the four fields are read and reported, never routed; the scenario T-039 gains stage 2's tests; the landscape's "Judge calibration" row may say the data now exists (still `behind`).

Tests and how they reach the system:
- `internal/state/` (new `verdictfields_test.go`), `T-039 AC-3`: one fixture per judge (spec at `claimed`, questions with an open question, tests at `built`, the item's owner verdict at `needs-owner`, a decision's owner verdict), each run twice, once with a verdict holding only `judge`, `verdict`, `sha` (bytes as in `docs/work-items/T-030/judgments/spec.md`) and once with the four fields added: `State`, `Next` and `Notes` are equal between the two runs and to the pre-change expectation, and no note names `step_hash`, `release`, `model` or `effort`.
- `cmd/factory/statustest/` (same file as stage 1's or `verdicts_test.go`), `T-039 AC-4`: the built binary's `--json status --all` on a fixture with one new-format and one old-format current verdict: the first row's `verdicts` names the judge with its four values, the second's has `judge`, `verdict` and `sha` and no `step_hash`, `release`, `model` or `effort` key; a stale verdict is not listed.

Leaves alone: the table output of `status` (no column, no note), `Earlier` and `Round`, the dashboard, any comparison of verdicts (a later item).

## Decisions to record

### D-NNN — A judge's verdict records the step's blob id, the factory release, and the model and effort it ran with; the engine supplies them through the brief and never reads them for routing

**Date**: (the build's date)

**status**: proposed

**Context**: T-039. A verdict pins what it judged (`sha`) but not what it was judged by. The step file's rubric changes between releases and the adapter's `models:` moves a judge to another model or effort (D-040). The run log has `model` and `effort` but lives outside git and per machine. Judge calibration (`docs/landscape.md`) has no data to start from.

**Decision**:

1. The engine, not the session, supplies the values: `brief.Build` renders them into the judge step's frontmatter example through `steps.Ctx` (`StepHash`, `Release`, `Model`, `Effort`) and the judge copies them. The runner never edits a verdict (agent's choice: no tool edits a file on the item's branch after a session).
2. `step_hash` is the first 12 hex digits of the git blob id of `steps/<step>.md` as embedded in the binary, so two runs of one release agree and `git log --find-object` finds the rubric's text (agent's choice over a sha256 prefix, which git cannot look up).
3. `release` is `factory version`'s string, held by `internal/release` (`release.Version` set from `main.version`, else the module version, else `dev`); a dev build writes `dev` or a pseudo-version (agent's choice: `internal/brief` cannot import `cmd/factory/internal/cli`).
4. `model` and `effort` are after the adapter's `models:` (D-040 §2), the values the session's `--model` and `--effort` and its run-log line carry.
5. The fields are informational. Their absence is never a note, a parse error or a change of state; a value that differs from the running one makes nothing stale. All four judges write them, the owner judge in `<decisions>/judgments/` and in an item's `owner.md` too (agent's choice).
6. `factory status --json` lists on each row, as `verdicts`, the verdicts the derivation found current, each with `judge`, `verdict`, `sha` and whichever of the four it carries (agent's choice: a stale verdict is already a note).
7. A skill run by hand renders placeholders and tells the session to copy what `factory brief <ID> --step <step> --json` prints; a hand-run judge that skips them writes a verdict that still routes (agent's choice).

**Consequences**: every verdict written after this carries the rules and the model it was judged by, in git; a later item can compare two verdicts on one subject. Changing a judge step's text changes its `step_hash` in every brief. `factory version` moves to `internal/release`. A brief for a judge step differs between an in-process call (`release` `dev`) and a built binary.

**Supersedes**: nothing; it refines D-005 §2, D-011, D-017 and D-036 for the verdict's frontmatter.

## Verification

- `make test-fast` after each stage; `make check` before pushing.
- `go test ./steps -update && git diff --stat skills/`: only the four `sf-judge-*` skills change.
- Stage 1, by hand: `bin/factory brief T-039 --step judge-tests` shows the four lines; `bin/factory --json brief T-039 --step judge-tests | jq '{step_hash, release, model, effort}'` shows the same values; `git hash-object steps/judge-tests.md | cut -c1-12` equals `step_hash`; `bin/factory version` equals `release`.
- Stage 2, AC-3 on this repository: build the base's binary (`git worktree add /tmp/t039-base origin/main && (cd /tmp/t039-base && go build -o /tmp/factory-base ./cmd/factory)`), then `diff <(/tmp/factory-base --offline status --all | awk '{print $1,$2,$3}') <(bin/factory --offline status --all | awk '{print $1,$2,$3}')`: no difference but T-039's own row, and `bin/factory --offline status --all` prints no note naming the new fields.
- Stage 2, AC-4 on this repository: `bin/factory --offline --json status --all | jq '.[] | select(.verdicts) | {id, verdicts}'` lists old verdicts with `judge`, `verdict`, `sha` only.

## For the build session

- `internal/brief` cannot read `cli.Version`: `cmd/factory/internal/cli` imports `internal/brief`. Hence `internal/release`; add it to the development view's package map and the dependency graph or `tools/process/architecture_test.go` fails.
- In-process `cli.Run` (the command tests' `ShipRun`, `factorytest.Parity`) reads `release.String()` from the test binary (`dev`), the built binary from its build info (a pseudo-version or `(devel)` → `dev`; `binary_test.go` sets `-X main.version`). Compare `release` against the same binary's `factory version`, never against a literal. `Parity` briefs a plan today (`judges: []`); if it ever briefs a judge step, it will differ on `release`. Write this into `docs/gotchas.md`.
- The step hash is of the embedded file, frontmatter included: editing a judge step's `model:` changes its `step_hash`. Compute the blob id from the raw bytes `files.ReadFile` returns, not from `Body`, so it equals `git hash-object steps/<name>.md`.
- `SkillCtx` is one value for every step: its placeholders cannot name the step, so word them "the `step_hash` `factory brief $0 --json` prints for this step".
- `Render` uses `missingkey=error`, which is for maps; new struct fields that are empty render as empty strings, not errors. Check the regenerated skills read sensibly.
- `Verdict` is also `branchdecisions.go`'s `BranchDecision.Verdict` (`internal/state/branchdecisions.go:14-16`) and `Round`'s history (`internal/state/rounds.go`); adding fields there changes nothing, but don't add JSON tags that put `Body` into `status --json`.
- Stage 2 appends to `s.Verdicts` only where a verdict is current; the switch in each of `planned`, `tested`, `spec`, `owner` and `decisionOf.judged` returns in several cases, so append once just after the currency checks, before the verdict-value cases (and not in the "counts as none" branch for an unknown value, which is not a verdict the route used).
- The fake judge for AC-2 must read the prompt from stdin rather than discard it (`cat > /dev/null` in `fakeSpecJudge`); the runner passes the brief on stdin.
- The item says `factory --version`; the command is `factory version`.
- `docs/landscape.md`'s "Judge calibration" row (line 51) stays `behind`; a sentence that verdicts now carry their rules and model is welcome, not required.

## Read first

- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#decisions`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/design.md#judges-d-005`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/decisions/D-040.md`
- `docs/decisions/D-036.md`
