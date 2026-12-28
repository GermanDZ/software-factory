# T-145 plan: make bench B=replay can run a feature's plan and build as one session, so the split between them is measured against keeping them apart

## Owner questions

None.

## Answers taken

- The engine, `steps/plan.md` and `steps/build.md` do not change (the item's Not in scope). The joined step exists only in the arm's copy of the module, as a text arm's does (D-223 §6).
- One cause per arm (D-130): the joined arm changes no model and no step's text beyond what joining needs.
- The run stays the owner's (D-223, Consequences), so AC-4 is tried after the merge and nothing here spends money.
- Everything else below is the agent's choice under D-005, recorded in the draft decision: the arm's format, how the joined step is made, what it does with owner questions, its limits, and what the report counts.

## Facts

The item's claims hold on the code: an arm has one `step` and nothing joins two (`tools/judgeeval/evalcase/arm.go:23-32`); eight of the ten pinned cases are `kind: feature`, and T-107 and T-108 are `kind: bug` (the item files at each merge's first parent).

**The arm and the gate**

- An arm's frontmatter is read non-strictly (`internal/items/items.go:363`, `yaml.Unmarshal`), so on the base a `join:` key is ignored and the arm fails only as `step "" is not one of …` (`arm.go:62-72`).
- `make check` reads the replay's arms through `evalcase.LoadArmsFor(dir, <every step>)` in `TestReplayCasesPinned` (`tools/process/replaycases_test.go:61-64`), and the tool makes the same call in `pickArms` (`tools/replay/main.go:132`). A rule in `Arm.check` therefore reaches both, with no edit under `tools/process/`.
- Judge-eval reads its arms with `ArmSteps` = `judge-tests`, `build` (`arm.go:16`, `:117`). It uses `a.Step` everywhere (`tools/judgeeval/main.go:145`), so it must never receive a joined arm.

**The run**

- `replayCase` asks `factory state`, then runs `factory step <ID>` with one binary and one config for the whole case (`tools/replay/run.go:131-227`).
- A feature at `ready` or `claimed` reads next `sf-plan`; a kind in `skip_plan_kinds` reads `sf-build` (`internal/state/state.go:2195-2199`). Every pinned parent has `skip_plan_kinds: [bug, chore]`, so a bug case never reads `sf-plan`.
- `factory step <ID> --step <S>` runs a named step instead of the next one (`cmd/factory/internal/cli/cli.go:608-618`). The build step starts from `ready` and `claimed`, claims first, and ends at `built` (`steps/build.md:8-12`). The runner counts it done only at a `to` state (`internal/runner/runner.go:595`); at `planned` it resumes the same session, up to `session.retries`, 3 by default (`internal/runner/runner.go:640-654`, `internal/adapter/adapter.go:1025`). So a build step that also writes the plan is one session, and the runner itself pushes it past the plan.
- With work on the branch, the plan's open questions are not looked at. With only a plan, open questions read `questioned`, next `sf-judge-questions` (`state.go:1324`, `:1367`, `:1387-1418`).
- No pinned parent sets `acceptance_author`, so the baseline goes from `planned` straight to `sf-build`. No pinned parent sets `judges`, `models` or `session.timeout`; all set `session.max_budget_usd: 10`.
- All eight features merged with `None.` under `## Owner questions` and no questions verdict in `docs/work-items/<ID>/judgments/`.
- `plan` and `build` run on the same model and effort today, `opus` and `medium` (`steps/plan.md:6-7`, `steps/build.md:6-7`).

**What a session is given, beyond the step's text**

- `read_first` is per step: `all`, then the step's own list (`internal/brief/brief.go:462-465`, `internal/adapter/adapter.go:1289`). The parents' `plan` list holds sections the `build` list does not.
- `## What good looks like` is the step's `judgment` list (`brief.go:283-284`).
- The cost cap is per session, `--max-budget-usd` (`runner.go:1811`), and so is the time limit, 2 h when unset (`adapter.go:730-740`).

**Building the arm's binary**

- `PrepareText` copies the module, overlays one step file, regenerates the skills and builds the binary (`tools/judgeeval/evalcase/prepare.go:21-75`). Only its lines 48-58 are about a text arm.
- `steps/plan.md` ends with `Don't build: the next session does.`, once; that is the one sentence of the plan step that contradicts joining.

**The report**

- `report.json` has `seconds` per run but no totals (`tools/replay/report.go:46-60`). The table has no seconds column, and it prints no `note` (`report.go:101-145`).
- `logTotals` counts every run-log entry with a session id, so a session resumed three times counts as four (`tools/replay/run.go:258`). A resumed attempt keeps its session id (`runner.go:518`, `:1835`).

**Cost**: this repository's run log gives $88 for the ten items' first runs (all steps, $4.55 to $13.03 each). Two runs of ten are about $177.

## Stages

Two stages; the second builds on the first.

### Stage 1: a joined arm, and the run that uses it (AC-1, AC-2)

**The arm.** `benchmarks/replay/arms/joined.md`, frontmatter only:

```yaml
---
join: [plan, build]
---
```

`tools/judgeeval/evalcase/arm.go`: `Arm` gets `Join []string` (`yaml:"join"`) and `IsJoin()`; `Overlay()` returns `join` for it. `check` treats an arm with `join:` apart:

- `join` is exactly `[plan, build]`, in that order; anything else is a problem saying so;
- with any of `step`, `model`, `effort`, `replace` or a body, the problem reads `an arm that joins steps changes no step's model or text`;
- both steps must be in `allowed`, so a joined arm under `evals/judges/arms/` is a problem (judge-eval has no plan step);
- the joined text must compose from the current steps (below), so a step edit that breaks it turns `make check` red, as a stale `replace:` does.

**The joined step.** New `tools/judgeeval/evalcase/join.go`:

- `JoinBody(plan, build steps.Step) (string, error)` returns the build step's new body: a short preamble; the plan step's body with `Don't build: the next session does.` replaced by an instruction to go on to the second part (an error unless it is there exactly once); the plan's `judgment` bullets, which the build's brief would not carry; then the build step's body, unchanged.
- The preamble says: this one session writes the plan, then builds it; commit the plan alone, as `docs(<ID>): plan`, before any other change; no questions judge runs between the parts, so answer each question yourself as `(agent's choice)`, with a proposed decision where a later session would reopen it, and leave `## Owner questions` at exactly `None.`; do not push.
- `PrepareJoin(env, a, module, baseline, dir)` builds the arm's factory with `steps/build.md` = its own frontmatter + `JoinBody`. Move the copy, the skills and the build out of `PrepareText` into one helper that takes the edit as a function; both call it.

**The run**, `tools/replay/run.go` and `prepare.go`:

- `run.all` builds a joined arm with `PrepareJoin`. `ArmInfo` gets `join` (the two steps); `step` is empty; `step_hash` is the composed file's.
- In `replayCase`, a joined arm runs a step with its own binary and plugin only when the item reads next `sf-plan`: `factory step <ID> --step build`, with a second config. Every other step, and every step of a bug case, runs the baseline's binary and `factory.yml`. `step_hash` is set on a run only when the joined step ran.
- `factory-joined.yml`, beside `factory.yml`, is the same adapter with `read_first.build` = `plan`'s entries then `build`'s, each once (a `read_first` that is a list already serves every step: leave it), `session.max_budget_usd` doubled when above 0, and `session.timeout` twice `Session.Limit()` when that is not 0.
- `Result.Joined` (`joined`) counts the joined steps run. `Result.Split` (`split`) is set when the state after a joined step is not `built` or `shipped`: `the joined session ended at <state>, next <next>`. The case then goes on as the baseline does, and the first split's text is kept.

Leaves alone: `steps/`, `skills/`, `internal/`, `cmd/`, `Makefile`, `tools/process/`, `tools/judgeeval/*.go`, `cases.yml`.

Same commits: the development view (the `tools/replay` and `tools/judgeeval/evalcase` rows, the test-layers row "The replay"), scenario `docs/architecture/scenarios/T-145.md`, a line in scenario T-128 pointing to it, the decision.

**How the tests reach it**

- AC-1: `evalcase.LoadArmsFor(<dir>, <every step>)`, the call `TestReplayCasesPinned` makes, over arm files on disk: `joined.md` reads with no problem; one with `model:`, one with a body and one with `step:` are each a problem naming their file. The built tool, run with `ARM=` naming a bad one, exits 2 with that problem before any session. The repository's own `joined.md` goes through `TestReplayCasesPinned` as it stands.
- AC-2: `TestAcceptanceT128Arms`' way: the tool line from `make -s -n bench B=replay ARM=joined`, the built tool and factory, a fixture source and a fake `claude` that logs each brief. The fixture gets a `kind: feature` case and a `kind: bug` case. The fake writes a plan on `# sf-plan`, and on `# sf-build` writes the code, plus the plan first when none is on the branch. Assert from the fake's log: for the feature, the baseline has one `sf-plan` and one `sf-build`, the arm one `sf-build` and no `sf-plan`, its brief holding the plan part; for the bug, the same briefs in both, none with the plan part. Assert from the case's `origin.git`: `plan.md` is on `main` in both. Assert from the report: `done` and the same held-out counts in both.
- Beside them, unit tests: `JoinBody` over the real steps and over a plan step without the sentence; the second config over a mapping, a list and a missing `read_first`; a fake that leaves only a plan with an open question, whose run reports `split` and still finishes.

### Stage 2: the report compares quality and cost (AC-3), and the owner's run (AC-4 [tried])

`tools/replay/report.go`, and `logTotals` in `run.go`:

- The table gets a `SECONDS` column after `COST` for every run and in the total row.
- `report.json` gets `totals`, keyed as `runs` is (`baseline` and each arm): `cases` (runs that were scored), `own` and `bug` (`{passed, total}`), `sessions`, `cost_usd`, `seconds`. The table's total row prints from the same values.
- `sessions` counts distinct session ids, so a resumed session is one; an entry with turns and no id still counts as one.
- Under the table, one line per run that has a `split` or a `note`, starting `note: <ID> (<run>): `, so a case that did not hold as one session, or stopped short, does not read as a cheaper one.

Same commits: `benchmarks/README.md` (the arm, how to run it, how to read it) and scenario T-128's step 7.

**How the test reaches it**: AC-3 runs the tool as in stage 1 over the same two cases, with a different cost per brief in the fake, and reads `report.json` and stdout. For the baseline and the arm, per case, held-out counts, sessions, cost and seconds are there; sessions and cost equal what the fake logged; `totals` equals the sum of the cases; the table's total row says the same.

**AC-4** has nothing to build. After the merge the owner runs:

```sh
make bench B=replay ARM=joined BUDGET=250
```

$250 leaves room over the $177 estimate; the default of 80 would leave cases `not run: budget`. The result goes in `docs/landscape.md`'s tenth read and in a decision.

## Decisions to record

One decision, written in stage 1 (id from `factory next-id D`; stage 2's points 6 and 7 go in with it when both stages are one pull request):

> # D-NNN — A replay arm may join a feature's plan and build into one session, composed from the two current steps, and changes nothing else
>
> **status**: proposed
>
> **Origin**: T-145's item Scope and plan, the agent's choice under D-005. Extends D-130 and D-223 §6.
>
> **Context**: The tenth read (docs/landscape.md) finds one long session beats a chain of bounded ones. A feature's plan and build are such a chain, and no arm can join two steps: D-130's arm overlays exactly one.
>
> **Decision** (all agent's choice):
>
> 1. **Format.** A second kind of arm: `join: [plan, build]` and nothing else. With a `step`, `model`, `effort`, `replace` or body it is a problem `make check` names: joining is the arm's one cause. Only the replay takes it; under `evals/judges/arms/` it is a problem.
> 2. **The joined step** is the build step, run from where the item reads next `sf-plan`, its body composed at run time from the current `plan` and `build` steps. The arm holds no text, so it cannot fall behind them. It keeps the build's frontmatter, so its model and effort are the build's.
> 3. **Only the first session is joined.** Every other step, a rebuild after a refuted verdict and every bug case included, runs the baseline's binary and config.
> 4. **Owner questions are answered in the session** as the agent's choice, since no judge can run inside it. A session that stops anyway goes on as the baseline does, and the report says the case split and where.
> 5. **What the joined session gets is what the two had together**: both steps' `read_first` and rubrics, and twice the per-session cost cap and time limit. Otherwise the arm would also measure less reading and half the allowance.
> 6. **Totals** per run are in `report.json`, with how many cases they cover.
> 7. **A session resumed is one session** in the report's count, for the baseline too. Reports from before this decision counted each attempt.
>
> Rejected: joining in the engine or the steps (the item keeps the route as it is); a text arm on `build` (its text would reach the bug cases and would copy the plan step); going on from the plan step to `built` (its `to:` and after tools would need changing as well).
>
> **Consequences**: An edit to `steps/plan.md` that drops the sentence the composition replaces turns `make check` red until `join.go` follows. If the two steps' models ever differ, the arm also changes the plan's model; the reader of the report must know it. A case whose adapter sets `acceptance_author` would lose its acceptance session under the arm; no pinned case does. The bug cases run the same in both columns, so their difference shows the run-to-run noise.
>
> **Supersedes**: nothing.

## Verification

- Each stage: `go test -count=1 ./tools/replay/... ./tools/judgeeval/... ./steps`, then `go test -count=1 -run 'TestReplayCasesPinned|TestJudgeEvalArms|TestPackageDependencies|TestScenarios' ./tools/process`, then `make lint test-fast`.
- Stage 1, by hand with no money spent: put a `step:` line in `joined.md`, see `TestReplayCasesPinned` fail naming the file, and revert it. Read the joined brief once: build the arm's binary through the test and print `factory brief` for the fixture's feature. It must hold the plan part, then the build part, and no `Don't build`.
- Stage 2: read the table the AC-3 test's run prints, with its total row and its `note:` lines.
- No session of the factory runs a real replay. AC-4 is the owner's.

## For the build session

- The three rows to change in `docs/architecture/development-view.md` are long single lines: 75 (`tools/replay`), 81 (`tools/judgeeval/evalcase`) and 223 (the replay's tests). Edit them in place; the package map is too long to copy into a brief, so it is not under `## Read first`. No package is added, and `evalcase` already imports `steps`, `adapter` and `environ`.
- `Makefile` and `tools/process/` are under the adapter's `checks:`: a change to either hands the pull request to the owner to merge (D-254). Nothing here needs one.
- `replayCase` sets `res.Note` by assignment, so a later note replaces an earlier one. Keep `split` in its own field.
- `steps.Step.Body` is trimmed and rendered as a Go template. The plan and build bodies both use `{{if .Runner}}` and `{{tool …}}`: compose the raw bodies, never rendered ones. The judgment bullets hold no `{{`; keep it so.
- `accRows` (`tools/replay/acceptance_test.go:830`) takes as a case's row any line whose first field is the case's id and which holds `n/m`. That is why the new lines start with `note:`.
- The fixture adapter in the T-128 tests sets `judges: []` and only chore cases, so a new fixture needs its own feature and bug items. Leave the T-128 fixtures as they are.
- For `docs/gotchas.md`, "Running sessions": a joined arm uses two binaries and two configs in one case. `factory.yml` and the baseline binary serve every step but the joined one, so when reading a case by hand, `factory-joined.yml` explains only that session.

## Read first

- `docs/architecture/scenarios/T-128.md`
- `docs/decisions/D-130.md`
- `docs/decisions/D-223.md`
- `benchmarks/README.md#replay`
- `tools/replay/run.go`
- `tools/judgeeval/evalcase/arm.go`
- `tools/judgeeval/evalcase/prepare.go`
