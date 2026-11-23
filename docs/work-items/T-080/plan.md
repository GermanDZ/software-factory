# T-080 plan: `factory study` runs every walk of the product's journeys and then an analyst session that writes a report comparing the records and the product's data with each expectation and with the last study, listing its findings and filing none until the adapter says how many

## Owner questions

None.

## Answers taken

- M4 is product feedback. `sf-study` is a project step that `factory run` never starts, as the retrospective is. The analyst is a session of its own, never a walker, and it reads the previous study's report. A finding needs two walks, or data that contradicts what the persona believed. A study starts observed: it files nothing until `product.filings` says how many it may file, at most five. The engine checks only that the file the step owed is on its branch, and grades nothing (D-140 §2, §5.6, §5.7, §6, §7; D-050 §4, §6; D-001).
- `product.filings` already exists. It defaults to 0 and is capped at 5 (`adapter.MaxFilings`), so this item adds no adapter field (T-077, D-141 §1).
- One walk is `runner.Walk`. It stages the product, runs one session, takes the data, and commits the record to origin's `docs/study-<date>` under a repeat number it takes from the branch (T-079, D-144). The study calls it once per walk and builds no other staging.
- A runner session holds no forge credentials, and the runner pushes (D-096). A session files work by `sf-item`'s steps or by a filing branch that the runner pushes after the session (D-121). A nested `factory file` cannot push from a locked session (see `## Facts`).
- Walks run one at a time, paced to the adapter's budgets as `factory run` is. Parallel runs are the platform's (D-054 §5, D-019).
- A finding carries `Important` or `Nit` (D-079). The analyst runs at opus, high effort (D-006 §2; the item's Notes).
- The item's Notes draft five points, each the agent's choice: the report's place and shape, what makes a finding, what the engine checks, observe as the tool's absence, and the analyst's model. Decision A below records them with the calls this plan adds. Every other call is the agent's choice under D-005.
- The spec judge asked for two things. The row format is pinned in decision A §4: the first three cells are the journey id, the persona id and the `E-n`. The date is pinned in decision A §2: a study's date is fixed when it starts and passed to every walk it runs, so a study that crosses midnight stays on one branch.

## Facts

- `runner.Walk(journey, persona)` does the following, in order:
  - fetches (`internal/runner/walk.go:66`);
  - refuses with no `product:` (`:74-76`);
  - resolves the base to one sha and reads `product.Load` there (`:81-91`);
  - refuses an unknown journey, an unknown persona, a persona the journey does not name, and no `commands.stage`, all before anything runs (`:92-111`);
  - runs the stage (`:159-165`) and one session (`:179`);
  - when the session leaves no record, logs one `stuck` run-log line and returns an error (`:190-198`);
  - takes the data (`:200-211`);
  - commits and pushes on `docs/study-<day>`, where `<day>` is `r.now()` taken *after* the session (`:214-215`, `commitWalk` `:230-273`).

  It returns `WalkResult{Branch, Record, Data}` (`:39-41`). The day and the sha are both chosen inside it, so it cannot be told the study's day or the study's sha.
- `commitWalk` numbers the repeat from the highest `<journey>.<persona>.<n>.md` on `refs/remotes/<remote>/docs/study-<day>` after a fetch (`walk.go:239-251`, `nextRepeat` `:292-307`). A second study on the same day therefore adds `.3` and `.4` beside the first study's `.1` and `.2`.
- The walk's records and data sit at `<dir>/studies/<day>/walks/<journey>.<persona>.<n>.md` and `<dir>/studies/<day>/data/<journey>.<persona>.<n>.txt` (`walk.go:257-258`). Their frontmatter is `walkFront` (`walk.go:45-55`).
- `runner.Retro` is the pattern for an analyst-like project step, judged after the session (`internal/runner/retro.go:37-110`):
  - it fetches first, then builds the prompt with `brief.Project(e, "retro", "")` (`:64`), adds the date and branch line (`:69`), and runs one session in `r.Root` (`:73`);
  - the runner then pushes the local branch with `tools.PushBranch` and opens its pull request with `tools.OpenPRIfNone` (`:86-96`);
  - it fetches again and checks the branch (`:97-105`);
  - it writes one run-log line, `item -`, `stuck` or `advanced` (`:101-107`).

  The retro step tells the session to make its own worktree with `git worktree add --no-track -B docs/retro-<date> <dir> <start>`, where `<start>` is the origin branch when it exists (`steps/retro.md`, step 3).
- `runner.StudyDesign` compares blobs before and after the session (`internal/runner/studydesign.go:58`, `:95-103`), so an untouched file never counts as the session's.
- `tools.PushBranch` pushes `refs/heads/<branch>` without force and fetches. It prints "nothing pushed" for a branch that has no local copy (`internal/tools/push.go:31-61`).
- The session's tools come from `runner.claude` (`internal/runner/runner.go:1216-1262`):
  - the allowed tools are `checkSession(a.Session, r.AllowCommands)`: the adapter's `allowed_tools` whose first word is in `SafeCommands`, or a command the operator passed with `--allow-cmd` (`:1224`, `:1409`, `:1415-1433`);
  - a locked session also drops `gh` rules (`:1228-1238`) and is denied `lockedOut` (`:1255-1258`, `:1350`).

  `factory` is not in `SafeCommands`, so it is allowed only through `--allow-cmd factory`. There is no per-call way to drop a rule or add a deny, so AC-4 needs one. Under `permission_mode: auto` (the default), a command absent from `--allowedTools` can still be run, and only a `--disallowedTools` rule refuses it.
- A nested `factory file` in a runner session cannot push (`docs/gotchas.md:191`, D-121). The session runs in `lockedEnv`, and `remote.origin.pushurl` points nowhere. Its filing branch stays local and its nested run-log line reads `stuck`. `runner.pushFiled` pushes every new local `docs/<ID>-file` branch that no worktree holds, and opens its pull request (`internal/runner/runner.go:1048-1100`). It runs after `factory file`'s session (`:1021`) and after each item attempt (`:439`). `Retro` never calls it, which is why retro's filings still fail (`gotchas.md:191`).
- Pacing lives inline in `Run`, in two parts (`internal/runner/runner.go:715-751`):
  - the budget windows: `budgetFor`, `readLog`, `NewMedians(...).Of(kind, step)`, `windowOpen`, `r.wait(ctx, WaitBudget, …)`;
  - the account usage: `readUsage`, `usageOpen`, `r.wait(ctx, WaitUsage, …)`.

  `inboxStep` repeats the first part (`:1556-1566`). There is no shared helper.
- `factory run` gets its context from `signal.NotifyContext(p.ctx, os.Interrupt, syscall.SIGTERM)` (`cmd/factory/internal/cli/cli.go:404-406`). The `walk` case is at `cli.go:279-295`. The command list is at `cli.go:97`, and the usages are at `cli.go:517-533`; `cmd/factory/help_test.go` reads both.
- `factory journeys` counts walks as `j.Walks(repeats)` = personas × `*a.Product.Repeats`, at the resolved base (`cmd/factory/internal/cli/journeys.go:31-50`; `internal/product/product.go:51`). A study walks exactly that set.
- Expectation ids are normalised to `E-<whole number>` (`internal/product/product.go:155-166`). A journey's id is its file name (`:126-127`), so the report's keys are `Journey.ID`, the persona slug and `Expectation.ID` as `product.Load` returns them.
- `product.Journey` holds `ID, Title, Personas, Seed, Expectations, Path` (`product.go:32-39`). `Expectation` is `{ID, Kind, Text}` (`:25-29`).
- `brief.ProjectCommand` defaults to `"factory " + step` (`internal/brief/brief.go:537-549`), which already reads right for `study`.
- The skill tests are one `checkGenerated` subtest per project step (`steps/steps_test.go:45-56`). `TestARunnerBriefRunsNoForgeCommand` lists, by name, the steps rendered with `Runner: true` and the steps that must say "the runner push" (`steps/locked_test.go:17`, `:26`).
- `product.filings` is `*int` and is never nil after `defaults()` when `product:` is set (`internal/adapter/adapter.go:127-129`, `:566-575`). It is capped at 0 to 5 by `checkProduct` (`:260-261`). The comment "T-080 reads it" is at `:128`, and the logical view's adapter row says the same (`docs/architecture/logical-view.md:191`).
- The following will be stale once this item ships:
  - `docs/architecture/logical-view.md:205` says nothing reads the directory but study design and the walk;
  - `logical-view.md:207` says a walk's `<date>` is "the runner's local day";
  - `docs/architecture/process-view.md:16-17` is the runtime table, which has no `study` row;
  - `process-view.md:197` has the walk paragraph, and needs a study paragraph after it;
  - `process-view.md:213-218` is the failure table, and `:218` is the plugin row;
  - `process-view.md:254` lists the commands with no start line;
  - `docs/architecture/development-view.md:116-133` is the commands table;
  - the run-log paragraph (`logical-view.md`, `## The run log`) names each project step's line.
- This repository declares no `product:` until T-082, so every test builds its own fixture (the walk's fixture is `walkRepo`, `internal/runner/walk_test.go:41-60`, with the fake `fakeWalk` at `:20-28`).

## Stages

### Stage 1: the step (AC-1)

This stage adds `steps/study.md`:

```yaml
step: study
skill: sf-study
scope: project
model: opus
effort: high
source: T-080; D-140 §5.6, §5.7, §6, §7; D-050; D-079
```

It also adds the generated `skills/sf-study/SKILL.md` (`go test ./steps -update`).

The body tells the analyst the following. The runner's prompt supplies everything below it.

1. **Read what the study holds.** Read every record and data file the prompt names, with `git show <ref>:<path>`. Read each journey's expectations and the last study's report as the prompt gives them. Read nothing of the product's source to decide what a walk showed.
2. **Judge each expectation against what the walks and the data show**, per journey, persona and expectation:
   - **Walks:** `met`, `not met`, `mixed` (across repeats), or `not reached` (no walk of the pair left a record, or none got that far).
   - **Data:** for an `[outcome]` expectation, what the data showed; `-` for an `[experience]` one.
   - **Last study:** `same`, `better`, `worse`, `new`, or `changed` when the expectation's text is not the last study's text.
3. **A finding** names its expectation, the walks and data files it rests on, a severity (`Important` or `Nit`), and the one sentence that would file it. Write a finding only when two walks show it, or when a data file contradicts what a record says the persona believed. A thing only one walk shows goes under `## Seen once` and files nothing.
4. **The report** is `<product.dir>/studies/<date>/report.md`, with these sections:
   - `## What was walked`: the base's sha; the journeys, personas and walks; and which walks left no record.
   - `## Expectations`: one table with the header `| Journey | Persona | Expectation | Kind | Walks | Data | Last study |` and one row per journey, persona and `E-n`. The first three cells are exactly the ids the prompt gives: `J-01`, the persona's slug, `E-1`.
   - `## Findings`: each as `### F-n: <one line>`, with its expectation, its evidence, its severity and its sentence.
   - `## Seen once`.
   - `## Filed`: each finding filed, with its id, or each that was not, with its sentence.
5. **Filings.** File nothing unless the prompt's `## Filings` section says how many you may file. When it does, file at most that many, the most severe first, with `factory file "<sentence>"` from the main checkout, and list the rest under `## Filed` as not filed.
6. **A worktree of its own:**
   - `git fetch`;
   - `git worktree add --no-track -B docs/study-<date> <a directory outside this checkout> origin/docs/study-<date>`;
   - write the report there;
   - commit only the report, as `docs(study-<date>): report`;
   - the runner pushes and opens the pull request;
   - remove the worktree.

   Never touch a record, a data file, a persona or a journey.

Its `judgment` lists those points. It runs no `git push`, no `gh` and no `factory pr`, and it says "the runner pushes".

Other changes in this stage:

- `steps/locked_test.go:17` adds `study` to the rendered list, and `:26` adds it to the list of steps that must say the runner pushes.
- `brief.ProjectCommand("study")` needs no change: `factory study` is right.

Test: `steps/steps_test.go` `TestSkillsInSync` adds the subtest `t.Run("T-080 AC-1: skills/sf-study/SKILL.md is generated from steps/study.md, and go test ./steps fails when they differ", …checkGenerated(t, "study", "sf-study"))`. It reaches the system the way every skill test does: it renders the embedded step and compares it with the file on disk.

Leaves alone: the runner and the CLI. A person can run `/sf-study` by hand. The stage can merge on its own.

### Stage 2: `factory study`, its walks, the analyst and the report check (AC-2, AC-3)

**The walk, made callable by the study.** `runner.Walk(journey, persona)` stays as it is for `factory walk`. It becomes a thin call to `r.walk(journey, persona, at walkAt)`, where `walkAt{Day, SHA string}` is empty for `factory walk`. In that case it keeps T-079's behaviour: the day is `r.now()`, and the sha is resolved by the walk. When the study calls it, it is given the study's day and the study's sha. `product.Load` then runs at that sha, and `commitWalk` uses that day. All of T-079's tests stay green unchanged.

**Pacing.** A helper `(r *Runner) pace(ctx, a *adapter.Adapter, step string) error` waits, as `Run` does at `runner.go:715-751`, for the budget windows (with the run log's median for `("", step)`) and for the account usage. Only that pair is shared. `Run` and `inboxStep` keep their own loops: refactoring them to call it is optional, and must keep their tests green.

**`internal/runner/study.go`, `(r *Runner) Study(ctx context.Context, o StudyOptions) (string, error)`.** `StudyOptions{Journey, Analyze string}`; stage 2 uses only the zero value. It does the following, in order:

1. Fetch, then `r.Engine()`. Return `ErrNoProduct` with no `product:`, and `ErrNoStage` with no `commands.stage`. Resolve the base to one sha.
2. Run `product.Load` at that sha. A fault is the error. No journey at all is an error: `no journey under <dir> at <base>`.
3. The day is `r.now()`'s local day, taken once. The branch is `docs/study-<day>`.
4. For each journey in order, each persona in `j.Personas`, and each repeat `1..*Product.Repeats`:
   - `r.pace(ctx, a, "walk")`;
   - `r.walk(j.ID, persona, walkAt{day, sha})`;
   - record an error as `<J> <persona> walk <k>: <first line>`, and go on. A stuck walk does not stop the study.

   The context's cancellation stops the loop with an error.
5. Fetch. List `<dir>/studies/<day>/walks/` and `data/` at `refs/remotes/origin/docs/study-<day>` (`gitcat.Tree`). With no record at all, the study is stuck before the analyst: one run-log line (`item -`, `step study`, `stuck`, `no walk left a record on origin/docs/study-<day>`) and an error.
6. Note the blob of `<dir>/studies/<day>/report.md` on that branch, which is empty when there is none.
7. Find the last study: the `report.md` under `<dir>/studies/<d>/` at the base with the greatest `<d>` (a `YYYY-MM-DD` name, compared as text), or none.
8. Build the prompt with `brief.Project(e, "study", "")`, then add:
   - the date and branch line, as `Retro`'s (`retro.go:69`);
   - `## What the study walked`: the base's sha, and the branch and ref to read it at;
   - `## The journeys`: for each journey, its id, title, personas and every `E-n [kind] text`, from `product.Load`. This is the analyst's copy of the expectations;
   - `## The records`: every record path and every data path the branch holds for the day;
   - `## Walks that left none`: for each pair, `<J> <persona>: <held> of <repeats> walks left a record`, when held is below repeats, followed by this run's walk errors. When there are none, the section says `Every walk left a record.`;
   - `## The last study`: its path and the `git show <base>:<path>` that reads it, or `There is no earlier study on <base>: every row's last study is new.`

   There is no `## Filings` section in this stage; the step says to file nothing without one.
9. `r.pace(ctx, a, "study")`. Then run one session, `r.claude(e.Adapter, r.Root, st, prompt, "", "study")`, with the model and effort after `models: {study: …}`.
10. The runner runs `tools.PushBranch` of `docs/study-<day>` and then `tools.OpenPRIfNone`, through `r.toolFunc`, as `Retro` does.
11. Fetch. Read `report.md` at `refs/remotes/origin/docs/study-<day>`. The study is stuck in either of these cases:
    - the file is missing, or its blob equals the one noted in step 6: `no new report at <path> on origin/<branch>`;
    - `product.ReportMissing(body, prod)` returns rows: `the report has no row for J-01 owner E-2, …`.

    Stuck is one run-log line (`item -`, `step study`, `stuck`), an error, and no retry. Otherwise the line reads `advanced` (`reached study`) and `Study` returns the report's path.

**`internal/product/report.go`, `ReportMissing(report []byte, p Product) []string`.**

- The wanted set is every `(Journey.ID, persona, Expectation.ID)` for each journey, each of its personas and each expectation.
- A row is a line that starts with `|`, split on `|` and with each cell trimmed. A row counts when its first three cells equal a wanted triple; an `E-n` cell is normalised as `product.Load` normalises one (`E-01` reads `E-1`). Anything else is ignored: the header, the separator line, extra cells, other tables.
- It returns the missing triples as `J-01 owner E-2`, in the order of the journeys, then personas, then expectations.

It reads no cell beyond the three keys, and no finding (D-001, D-140 §7). It lives in `internal/product`, beside the format it checks, so that T-081 reads the report through the same package (agent's choice).

**The CLI.**

- `case "study"`: no arguments in this stage, else `usage: factory study`. Check `a.Product == nil` and return `runner.ErrNoProduct` before `withPlugin`, as `walk` does.
- Then `withPlugin`, `signal.NotifyContext` as `run` does, and `r.Study(ctx, runner.StudyOptions{})`. Print the report's path.
- `study` joins `cli.Commands`, `cli.Usages` and the `factory` usage line.

**Tests.**

`internal/runner/study_test.go` `TestStudy` runs on `walkRepo`'s base, extended with:

- journey `J-01` (personas `[owner, reviewer]`, `E-1 [outcome]`, `E-2 [experience]`);
- journey `J-02` (`[owner]`, `E-1 [experience]`);
- `repeats: 2`, a bare origin, and the walk stage from `walk_test.go`;
- a fake `claude` that reads its prompt. When the prompt is the walk's (`# sf-walk`), it acts as `fakeWalk` does: it writes `record.md`, except for the pair named in `$STUDY_NORECORD`. When the prompt is the analyst's (`# sf-study`), it saves the prompt and does what `$STUDY_MODE` says:
  - `report`: a worktree on `docs/study-<date>` from origin, a report with a row for every triple it parses from the prompt's `## The journeys`, a commit, then remove the worktree;
  - `norow`: the same report without `J-02 owner E-1`;
  - `none`: nothing.

The subtests:

- "T-080 AC-2: factory study runs one walk for each journey, persona and repeat factory journeys lists, then one analyst session whose prompt names every journey with its expectations, every record and data file the walks committed, the walks that left none, and the last study's report on the base (or says there is none)". It checks:
  - the fake was started 6 times with a walk prompt (J-01 × 2 personas × 2, plus J-02 × 1 × 2) and once with an analyst prompt, the analyst last;
  - the count equals `sum(j.Walks(repeats))`, `factory journeys`' total, computed in the test from `product.Load`;
  - the analyst's prompt holds each `E-n` text, each committed record and data path, the pair `$STUDY_NORECORD` named as `1 of 2` (or `0 of 2`) with its walk error, and the line saying there is no earlier study;
  - a second run, on a base that holds `docs/product/studies/2026-11-20/report.md`, names that path instead.
- "T-080 AC-3: factory study succeeds only when origin's docs/study-<date> holds <product.dir>/studies/<date>/report.md with a table row for every expectation of every journey and persona; an analyst that leaves none, or leaves a report missing a row, is stuck with one run-log line". It checks:
  - in `report` mode, `Study` returns the path, `git show refs/remotes/origin/docs/study-2026-11-23:docs/product/studies/2026-11-23/report.md` succeeds, and the run log's last line is `- study advanced`;
  - in `none` mode and in `norow` mode, an error (naming `J-02 owner E-1` for `norow`), exactly one `study` line in the run log reading `stuck`, and the walks' lines before it;
  - with every walk in `$STUDY_NORECORD`, no analyst prompt, and one `stuck` `study` line.

`internal/product/report_test.go` `TestReportMissing` gets table cases with no AC name: a header and a separator, `E-01`, extra cells, a row in another table, and a missing persona.

`cmd/factory/mergetest/study_test.go` `TestStudyCommand` runs the binary with the plugin (as `walk_test.go` there does). It is named "T-080 AC-3: factory study prints the report's path and exits 0, and exits non-zero with the reason when the analyst leaves no report". It also covers the usage line for a stray argument and `ErrNoProduct`.

**Leaves alone:** `product.filings` and the allowed tools (stage 3); `--journey` and `--analyze` (stage 4); `factory run`, which never runs a study; the dashboard; T-081's marks on findings.

**Architecture, in this stage's commits:**

- `process-view.md`:
  - a `factory study` runtime row;
  - a paragraph after the walk's;
  - failure rows: no record at all, and no report or a missing row;
  - the plugin row adds `study`;
  - the known limit on start lines adds `study`;
  - the pacing helper under "Where new runtime pieces plug in".
- `logical-view.md#personas-and-journeys`:
  - the study reads the directory;
  - the report's place and table;
  - a walk started by a study takes the study's day and sha.
- The run-log paragraph: the study's line.
- `development-view.md`: the commands table, and the `internal/product` row (`ReportMissing`).
- The new scenario `docs/architecture/scenarios/T-080.md`.
- Decision A's file, D-NNN from `make next-id P=D`.

### Stage 3: filings and the analyst's allowed commands (AC-4)

**The allowed commands.** `runner.claude` gains a way to narrow one session: an unexported `sessionOpts{drop, deny []string}`. The `claude` signature is the build's choice: a variant `claudeWith`, or a field the study sets. The options work like this:

- `drop` removes every allowed rule whose first word (`toolRe`) is in the list, after `checkSession`;
- `deny` adds `--disallowedTools` rules.

Every other caller passes none, so its arguments stay byte for byte the same.

**What the study does with `*Product.Filings`:**

- **`0` (unset reads 0 after `defaults()`):**
  - the prompt's `## Filings` section says: `This study is observed (product.filings is 0): file nothing. Write each finding with the sentence that would file it, under ## Filed as not filed.`;
  - the session gets `drop: ["factory"]` and `deny: ["Bash(factory:*)"]`, so `factory` is not among its allowed commands even when the operator passed `--allow-cmd factory` and the adapter allows `Bash(factory:*)`. The deny is what holds under `permission_mode: auto`;
  - the runner calls no `pushFiled`.
- **`n > 0`:**
  - the section says: `You may file at most <n> findings with factory file "<sentence>", the most severe first; list the rest under ## Filed with their sentences.`;
  - no drop and no deny. `factory` is allowed only as before, by `--allow-cmd factory` (D-010: the adapter alone never widens it);
  - after the session, before the report check, the runner calls `r.pushFiled(&entry, known, false)`, with `known` taken from `knownIDs` before the session. The nested `factory file`'s local filing branches are then pushed and their pull requests opened (D-121's mechanism; the nested run-log line still reads `stuck`, see `## For the build session`).

**Tests.** `TestStudy` gains this subtest: "T-080 AC-4: with product.filings unset or 0 the analyst's prompt tells it to file nothing and to write each finding with the sentence that would file it, and the session is started without factory among its allowed commands; with product.filings: 3 the prompt tells it to file at most three with factory file and to list the rest". The fake saves its arguments (`"$@"`, one per line). The fixture runs with `AllowCommands: ["factory"]`, `session.allowed_tools: ["Bash(factory:*)", "Bash(go:*)"]`, `repeats: 1` and one journey. The subtest checks:

- with `filings` unset, and with `filings: 0`: the prompt holds the observe sentence; the arguments hold no `--allowedTools Bash(factory:*)`, hold `--disallowedTools Bash(factory:*)`, and still hold `Bash(go:*)`;
- with `filings: 3`: the prompt holds `at most 3` and `factory file`; the arguments hold `--allowedTools Bash(factory:*)` and no factory deny;
- with `filings: 3`, a fake analyst that also commits a local `docs/T-9-file` branch holding a new item: origin holds `docs/T-9-file` after the study.

**Leaves alone:** the cap is said in the prompt and is not counted by the runner. `pushFiled` pushes every filing the session left (D-001: the runner fences nothing). Retro's filings are left alone too, though the same `pushFiled` call would fix them: that is its own item (see `## For the build session`).

**Architecture:**

- `logical-view.md:191`: `filings` is read by `factory study`, with the observe rule;
- `process-view.md`: the study paragraph gains the filings and the deny;
- `physical-view.md#trust-boundaries`: an observed study's session is denied `factory`;
- the scenario's steps;
- `adapter.go:128`'s comment;
- decision A §6.

### Stage 4: `--journey` and `--analyze` (AC-5)

**The flags.** `factory study [--journey J-NN] [--analyze YYYY-MM-DD]`, parsed with `parseFlags`. Both together is a usage error. `--analyze` must parse as `2006-01-02`, else this usage error: `--analyze takes a date YYYY-MM-DD`.

**`StudyOptions.Journey`.**

- The journey must be in `product.Load` at the sha by its exact id, else `journey J-9 is not under <dir>/journeys at <base>`, before any walk.
- Only that journey's personas × repeats are walked.
- The analyst still gets every journey and every pair, and the report still needs every row. A pair not walked today reads under `## Walks that left none` from the branch's counts, and its rows read `not reached`, unless an earlier run that day left its records (agent's choice, decision A §5: AC-3's rule is the same with or without the flag).

**`StudyOptions.Analyze = <date>`.**

- No walk runs and no stage command runs. The day is `<date>`.
- `refs/remotes/origin/docs/study-<date>` must exist after the fetch, else `no study branch docs/study-<date> on origin`, before any session.
- The expectations are read at the base's sha now. Each record's frontmatter keeps the sha it walked.
- From step 5 on, it runs as the study does: the same prompt with no walk errors (the counts alone), the same report check and the same run-log line.

**Tests.** `TestStudy` gains this subtest: "T-080 AC-5: factory study --journey J-01 walks only that journey, and factory study --analyze <date> starts no walk and runs the analyst on the walks that date's branch already holds". It checks:

- `--journey J-01`: 4 walk prompts, all `J-01`, and one analyst prompt that lists `J-02 owner: 0 of 2`;
- `--analyze 2026-11-23` after that run, with a stage command that writes a file when it runs: no walk prompt, the stage never ran, and one analyst prompt naming exactly the records the branch holds;
- `--analyze 2026-11-30`, with no branch: an error and no session;
- `--journey J-9`: an error and no session.

`cmd/factory/mergetest/study_test.go` gains "T-080 AC-5: factory study rejects --journey with --analyze and a malformed date with the usage line, starting no session" (exit 1, the usage on stderr, no fake-session file).

**Leaves alone:** a schedule; `factory run`.

**Architecture:** the commands table's usage, the process view's paragraph, and the scenario's steps.

## Decisions to record

### A: `factory study` (one file, D-NNN from `make next-id P=D` in stage 2's build; every point is the agent's choice; §6 is true from stage 3 and §7 from stage 4)

`# D-NNN — `factory study` walks every journey, persona and repeat at one sha and one date, then one analyst session writes `<product.dir>/studies/<date>/report.md` with a row per expectation; the engine checks the rows by id, and an observed study's session is denied `factory``

**Origin**: T-080's item and plan, under D-005, D-140 §5 to §7 and D-050. It names no path in `checks:`.

**Decision**:

1. `sf-study` is a project step (opus, high, D-006 §2: it judges what the product did and runs no weaker than the sessions that built it). `factory study` runs it. `factory run` never does (D-140 §2).
2. A study fixes its date (the runner's local day when it starts) and the base's sha when it starts, and walks every journey, each persona the journey names, `product.repeats` times, through `runner.Walk`'s code with that date and sha. A study that crosses midnight stays on one branch, and every walk of it ran on one commit. `factory walk` alone keeps D-144 §6's day and its own sha. Walks run one at a time, each after the budget windows and the account usage allow it, as `factory run` does (D-054 §5). A walk that is stuck does not stop the study.
3. The analyst gets these in its prompt, by name and not by content:
   - the step;
   - every journey with its expectations;
   - every record and data file the date's branch holds;
   - for each pair, how many of its walks left a record, and this run's walk errors;
   - the last study, which is the `report.md` under `<product.dir>/studies/<d>/` on the base with the greatest `<d>`, or a line saying there is none.

   A study with no record on its branch is stuck before the analyst starts.
4. The report is `<product.dir>/studies/<date>/report.md` on `docs/study-<date>`. Its sections are `## What was walked`, `## Expectations`, `## Findings`, `## Seen once` and `## Filed`.
   - **The table.** `## Expectations` holds one table, `| Journey | Persona | Expectation | Kind | Walks | Data | Last study |`, with one row per journey, persona and `E-n`, its first three cells the ids `product.Load` reads.
   - **Walks:** `met`, `not met`, `mixed` or `not reached`.
   - **Data:** for an `[outcome]` expectation, what the data showed; `-` otherwise.
   - **Last study:** `same`, `better`, `worse`, `new` or `changed`.
   - **A finding** is `### F-n: …`, with its expectation, the walks and data it rests on, `Important` or `Nit` (D-079), and the sentence that would file it. It is written only when two walks show it, or a data file contradicts what a record says the persona believed; what one walk alone shows is under `## Seen once` (D-140 §5.6).
   - **The pull request.** The runner pushes the branch and opens its pull request, for the owner to merge.
5. `factory study` succeeds only when, after a fetch, origin's `docs/study-<date>` holds the report at a blob it did not hold before the session, and `product.ReportMissing` finds a row for every journey, persona and expectation. It matches the first three cells of each `|` line and reads no other cell and no finding (D-001, D-140 §7). Anything else is stuck: one run-log line (`item -`, `step study`), no retry. `--journey` narrows the walks, not the report.
6. **Observe is the tool's absence.**
   - With `product.filings` 0, the prompt says to file nothing and to write each finding's sentence, and the session runs with every `factory` rule dropped from its allowed tools and `Bash(factory:*)` denied, whatever `--allow-cmd` says.
   - With `filings` n > 0, the prompt allows at most n filings with `factory file`. `factory` is still allowed only through `--allow-cmd factory`. After the session the runner pushes the filing branches the session left (`pushFiled`, D-121), since a nested `factory file` cannot push from a locked session.
   - The runner does not count filings against the cap (D-001).
7. `factory study --journey J-NN` walks only that journey. `factory study --analyze <date>` runs no walk and no stage command, and runs the analyst on what `docs/study-<date>` already holds, so a study whose analyst was stuck, or whose step changed, is read again without paying for the walks. The two flags are refused together.

**Consequences**:

- **Cost.** A study costs `factory journeys`' total in walks, one opus session, and the filings' sessions; each is under `session.max_budget_usd`.
- **Shadowing.** `study` joins factory's commands and shadows a tool of that name (D-012 §4).
- **No start line.** A study writes none, so the dashboard does not show it.
- **What observe does not cover.** Under `permission_mode: auto` a session could still run a factory binary by path (`./bin/factory`), which no rule names. Because the runner pushes no filing when `filings` is 0, such a filing stays local and would claim its id (gotchas, "A filing branch left local"). That is a known limit, not a fence.
- **Rewriting a report.** A second study the same day adds walks beside the first's (`.3`, `.4`) and rewrites the report.

**Supersedes**: D-144 §6, in part: for a walk a study starts, `<date>` is the study's date and `sha` the study's commit.

## Verification

- **Stage 1:** `go test ./steps -count=1 -run 'TestSkillsInSync|TestARunnerBriefRunsNoForgeCommand'`; `make skills` leaves no diff; `make test-fast`.
- **Stage 2:**
  - `go test ./internal/runner -count=1 -run 'TestStudy|TestWalk'` (T-079's walk tests stay green after the `walkAt` refactor);
  - `go test ./internal/product -count=1`;
  - `go test ./cmd/factory/mergetest -count=1 -run 'TestStudyCommand|TestWalkCommand'`;
  - `go test ./cmd/factory -count=1 -run Help`.
  - By hand, on a scratch clone with `product:`, a stage command and a fake `claude` that dispatches on the prompt's first heading: run `bin/factory study`, then `git show origin/docs/study-$(date +%F):<dir>/studies/$(date +%F)/report.md`, and `bin/factory log --raw | tail` shows the walks' lines and one `study` line.
- **Stage 3:** `go test ./internal/runner -count=1 -run 'TestStudy|TestRunner|TestFile'` (every other caller of `claude` is unchanged; existing tests that compare the arguments stay green).
- **Stage 4:** `go test ./internal/runner -count=1 -run TestStudy`; `go test ./cmd/factory/mergetest -count=1 -run TestStudyCommand`.
- **Every stage:**
  - `make check` before the push;
  - `grep -n 'runner.Study\|ReportMissing' docs/architecture/*.md` shows the views name the new code (the views test fails otherwise);
  - `go test ./tools/process -count=1` checks the scenario's quoted tests.

## For the build session

- **The walk's day is taken after the session** (`walk.go:214`), so a study that passes nothing would split across two branches at midnight. Pass the study's day and sha in (`walkAt`); keep `factory walk`'s behaviour when it is empty, and keep T-079's tests unchanged.
- **A nested `factory file` cannot push from the analyst's locked session** (`gotchas.md:191`). Stage 3 calls `r.pushFiled(&entry, known, false)` after the session, with `known` from `knownIDs` taken before it. The nested process's own run-log line still reads `stuck` (its push failed), and then the outer push succeeds. Write that into `gotchas.md` beside the nested-filing entry, and say that `factory retro` would be fixed by the same call: file it with `factory file` as its own item rather than changing `Retro` here.
- **Absent from `--allowedTools` is not denied under `permission_mode: auto`.** AC-4's "without `factory` among its allowed commands" is the drop. The deny `Bash(factory:*)` is what makes observe hold. A binary run by path (`./bin/factory`) is matched by neither, which is a known limit for the physical view.
- **`runner.claude`'s arguments are compared by existing tests.** Add the narrowing so that every caller but the study passes nothing, and its argument list stays byte for byte the same.
- **The fake `claude` serves two steps.** Dispatch on the prompt's first line (`# sf-walk` or `# sf-study`), as `walkPrompt` writes `# <skill>` (`walk.go:321`) and `brief.Project` its own heading. Check what `brief.Project` prints first before relying on it. It sees the locked environment, not `r.Environ` (T-079's trap): pass test paths through files beside the fixture.
- **The analyst's fake must build its branch from `origin/docs/study-<date>`**, which the walks pushed with `PushSHA` and fetched. `git worktree add -B` fails while an earlier worktree holds that branch: remove it in the fake.
- **The report check compares blobs.** A rerun (`--analyze`) that leaves the earlier report untouched is stuck, not a pass, as study design's check is.
- **Rows are keyed by `product.Load`'s ids.** `E-01` in a journey file reads `E-1`; normalise the report's cell the same way. A journey's id is its file name. Match the first three cells exactly after trimming; do not try to read a cell's value.
- **`TestARunnerBriefRunsNoForgeCommand` renders each listed step with `Runner: true`.** Add `study` to both lists, so the step says "the runner push…" and names no `git push`, `gh` or `factory pr`.
- **Docs this item makes stale:**
  - `logical-view.md:191` ("T-080 reads it");
  - `logical-view.md:205` (the directory's readers);
  - `logical-view.md:207` (a walk's date);
  - `process-view.md:16-17`, `:197`, `:213-218` and `:254`;
  - `development-view.md:116-133`;
  - `adapter.go:128`'s comment;
  - the run-log paragraph's list of project steps' lines.

  Add `docs/gotchas.md` entries under the engine-reads-git section, after T-079's: the study's fixed date and sha, the nested filing pushed by the study, the deny under `auto`, and the blob-and-rows check.
- **No study runs on this repository until T-082** declares `product:` and the stage commands; every test builds its fixture.

## Read first

- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#personas-and-journeys`
- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/scenarios/T-079.md`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
