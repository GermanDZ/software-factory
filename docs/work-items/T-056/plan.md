# T-056 plan: A judge is measured against past incidents; a tool runs it over an eval set of pull requests reset to before a known fix and a control set of clean merges, and reports recall and false flags per judge and per rubric version

## Owner questions

None.

## Answers taken

- **The item overlaps T-051, which is still pending; T-056 takes T-051's target and format, and T-051 is narrowed to what is left** (agent's choice; D-NNN-c below). T-051 (`docs/work-items/T-051.md`, M3, `depends_on: [T-039, T-049]`) asks for the same `make judge-eval` for the tests judge alone, with cases at `benchmarks/judge-eval/cases/<ID>.md`. T-071's notes ask "whichever of T-051 and T-056 is planned first" to say whether the other is merged into it (`docs/work-items/T-071.md:49`). This plan is first. T-056 builds the format (`evals/judges/<judge>/<set>/<case>/case.md`) and the target. It also takes two things from T-051 that cost nothing extra: recall read apart as "the findings name the defect" and "the verdict fails" (T-051 AC-3), and exit 0 once the report is written, whatever the scores (T-051 AC-4, as D-032 does for `make bench`). T-051 keeps what D-076 §2(c) needs from it for M3, a test-set report for a tagged release, plus T-049's seeds. T-071 builds on T-056's format. The build rewrites both items (stage 4).
- **The kaze-webapp question in the item's Notes needs no owner answer for this item.** The seed (AC-5) uses this repository only. No case, answer key, item text or sha from another repository is committed. The format lets `repository:` name a URL, so a later item can add such a case. Whether one is committed here is asked by the item that adds it, under D-005 §3's privacy case. The tool's behaviour for a repository it cannot clone is fixed now: the case is `skipped`, never failed and never counted (agent's choice; D-NNN-a §5).
- **Grading is a session that writes a file, never a string match** (the item's Notes; D-NNN-a §3). Its prompt is `tools/judgeeval/grade.md`, embedded in the tool, not a step in `steps/`. It is not part of the delivery process, so it gets no skill, no state and no node in the graph (agent's choice). The report records its blob id as `grader_hash`, so a change to the grader is visible beside `step_hash`.
- **Every incident with findings is graded, whatever its verdict** (agent's choice). That is what lets the report show, apart: flagged (a `fail` whose findings name the defect, which is recall); flagged, wrong reason (a `fail` whose findings miss it, AC-4); named, not failed (a pass whose findings, `Nit` lines say, name the defect; T-051 AC-3's "raw"); and missed. A case with no findings is graded `no` without a session.
- **The verdict that flags, per judge** (agent's choice; D-NNN-a §4): `fail` for the spec and tests judges (AC-4's word); `owner` for the questions judge (it kept a question for the owner); `supersede` or `person` for the owner judge. The seed covers only the tests judge, so only `fail` is exercised by a real case. The rest is stated so that a later case for those judges is scored, not guessed.
- **What the judge is given** (the item's Notes; D-NNN-a §2). The tool makes a bare `origin.git` per case. Its `main` is the case's `base` (default: `git merge-base <commit> <source's default branch>`) and its item branch (default `eval/<ID>`, which claims the item by `(^|/)<ID>(-|$)`) is the case's `commit`. Then the tool clones it and runs the binary under test: `factory --repo <clone> --offline step <ID> --step sf-judge-<judge>`. The step, the brief and the rubric are today's (`step_hash` from `factory brief --json`). The adapter is the one at the case's base, as the judge would have read it. For a decision (`item: D-NNN`, owner judge only), `commit` becomes `main` and no branch is made.
- **The report's `step_hash`, `release`, `model` and `effort` come from `factory brief <ID> --step sf-judge-<judge> --json`, run in each case's clone before its step**, never from the verdict the session wrote (agent's choice). A stand-in or a careless judge cannot change what the report says it measured. The run-level values are the cases' values when they all agree, and `mixed` when they don't. A past adapter's `models:` can move a case's model, so each case line carries its own four values.
- **A case whose commit's tree holds `evals/judges/` is `skipped`** (agent's choice; D-NNN-b §3). Its judge could read the answer keys of both sets. The seed's commits all predate `evals/`.
- **Only the requested set's directory is opened.** The tool takes `-evals <dir> -judge <j> -set <s>` and reads only `<dir>/<j>/<s>/` (AC-3). The rule that one case name never appears in both sets is checked by `make check` (AC-1), not by the tool, so the tool never lists the other set (D-NNN-b §1).
- **Defaults** (agent's choice): `make judge-eval J=<judge> SET=<set> [O=dir] [BUDGET=usd]`, `O` defaulting to `../software-factory-judge-eval/<J>-<SET>-<UTC stamp>` beside the checkout, `BUDGET=20`. Once the costs logged so far reach the budget, the remaining cases are `skipped: budget`. The tool counts each judge session's cost from the clone's run log and each grader session's from its JSON result.
- **The output-directory refusal is shared, not copied.** `outDir`, `checkouts` and `resolve` (`tools/bench/main.go:162-212`) move to a package `tools/internal/scratch`, and `tools/bench` calls it unchanged (agent's choice).
- **Seed** (AC-5), checked against the history below:
  - incident, `tune`: T-038, the tests judge at `c532c83`. Answer key: BUG-016's defect, T-038 AC-2's test reading the pilot item (T-057) as the working tree holds it.
  - incident, `test`: T-032, the tests judge at `a523779`. Answer key: BUG-017's defect, `Runner.Step` taking a session's start from the wall clock instead of `r.now()`, so `TestFactoryRunWaitsOnA429` fails at certain times of day.
  - control, `tune`: T-031, at `df8aa37`.
  - control, `test`: T-034, at `1428e49`.

  T-014 (BUG-018's race in `runTools`) is left out. BUG-018 never names T-014, and no fix commit does, so it fails AC-5's "names as its cause". It goes in the case README as a candidate once someone records that cause. No shortfall item is needed: two incidents exist.

## Facts

- The item's T-051 overlap: `docs/work-items/T-051.md:3` (title: make judge-eval replays the tests judge…), `:8` (`depends_on: [T-039, T-049]`), `:11-14` (its four criteria). `docs/work-items/T-071.md:8` (`depends_on: [T-051]`) and `:49` (the plan says whether one merges into the other). `docs/decisions/D-076.md:14` (M3's done names T-051's report) and `:20`. `docs/landscape.md:187` names T-051 as the item for "an evaluation from past incidents".
- `make bench` is the model for the target: a usage check, then a binary stamped with `VERSION`, then `go run ./tools/bench` with flags (`Makefile:78-90`). `.PHONY` is at `Makefile:13`.
- `tools/bench` refuses an output directory inside the checkout or one that is not empty (`outDir`, `tools/bench/main.go:181-197`; `checkouts` `:162-178`; `resolve` `:200-212`). It makes a bare origin and clone (`newRepo`, `:214-241`). It reads the run log through `runner.ReadLog` (`readLog`, `:259-271`), and its finish closure writes the report whatever happened (`:93-113`).
- `tools/bench`'s tests stand in for claude with a shell script first on `PATH`, matching the prompt's first line (`tools/bench/bench_test.go:57-86`). `benchEnv` sets `FACTORY_PLUGIN_DIR` to the module root and clears the operator's Claude config (`:90-104`).
- The runner finds `claude` on the environment's `PATH` (`internal/runner/runner.go:1134-1138`; the CLI builds the runner at `cmd/factory/internal/cli/cli.go:135`, with no override flag). `factory step <ID> --step S` runs a named step (`cli.go:247-271`). `brief.Build` with a named step does not check the item's state against the step's `from` (`internal/brief/brief.go:60-80`: the "no step is owed" refusal applies only when `stepName == ""`).
- `factory brief --json` prints `step_hash`, `release`, `model`, `effort` and `state` (`cmd/factory/internal/cli/cli.go:414-427`). `step_hash` is `steps.Step.Hash`, the step file's blob id cut to 12 hex digits (`steps/steps.go:62-67`).
- A verdict is `<items_dir>/<ID>/judgments/<judge>.md`, frontmatter `judge`, `verdict`, `sha`, `step_hash`, `release`, `model`, `effort` (`internal/state/state.go:891-905`), read by `Engine.Verdict` (`:967-980`). Findings are the body's `- ` or `* ` lines (`Verdict.Findings`, `:984-995`).
- The four judges are `adapter.KnownJudges` (`internal/adapter/adapter.go:235`). Their verdict values: spec `pass | fail | owner`, questions `pass | owner`, owner `answered | person` for an item (`internal/state/state.go:916-924`; `steps/judge-questions.md:86`; `steps/judge-owner.md:114`) and `accept | supersede | person` for a decision (`steps/judge-owner.md:75`).
- `sf-judge-tests` has no `before:` or `after:` tools and commits its verdict without pushing (`steps/judge-tests.md:9-13`, judgment "Only the verdict file changes, in one commit, not pushed"). So the tool reads the verdict from the clone's local item branch, not from `origin`. `sf-judge-spec` runs `before: [claim]` and `after: [push]` (`steps/judge-spec.md:10-11`). In the clone, the push reaches the case's own `origin.git`.
- `TestBenchmarksAreWellFormed` and `benchmarkProblems` (`tools/process/benchmarks_test.go:334-391`) are the pattern for AC-1's check: a real-tree subtest plus a fixture whose problems each name their directory.
- Incident T-038 / BUG-016: BUG-016's title and Why name T-038 AC-2's test as the cause (`docs/work-items/BUG-016.md:3`, `:15`). T-038's tests verdict passed at `c532c83204e94c5ecd30480315645d0ec527d185` (`git show origin/main:docs/work-items/T-038/judgments/tests.md`). At that commit the subtest loads the working tree's items and wants `status: pending` and "GPX import item" (`git show c532c83:tools/process/bugbunny_test.go`, lines 49-68).
- Incident T-032 / BUG-017: BUG-017 names T-032 (`docs/work-items/BUG-017.md:11`, `:25`) and `TestFactoryRunWaitsOnA429` (`internal/runner/pace_test.go:172` today). T-032's tests verdict passed at `a523779cbad1c6fe4720b092e578bb03cfcc878a`. At that commit `Runner.Step` takes `start := time.Now()` (`git show a523779:internal/runner/runner.go`, line 353) and calls `parseReset(sess.Result, start)` (line 377).
- Controls: T-031 passed at `df8aa3716c6ab96d97320e1e37aedf37b5b304bc`, T-034 at `1428e490d9e16aa8021173e83bf574c9f5db82df`. Both are `status: done`. Neither id appears in any `docs/work-items/BUG-*.md` or in the subject of any `fix` commit on `origin/main` (checked 2026-11-20 with `git log origin/main --format=%s | grep ^fix` and `grep -oh 'T-[0-9]*' docs/work-items/BUG-*.md`). T-053 (`61cde00`), T-063, T-065, T-066, T-068 and T-069 are clean too and can be added later.
- T-014 / BUG-018: the race is in code T-014 added (`b301441`, `runTools`'s `io.MultiWriter(out, &stderr)` at `git show 57b7e6f:internal/runner/runner.go` line 393), but `docs/work-items/BUG-018.md` never names T-014.
- The development view lists every package and the Makefile targets (`docs/architecture/development-view.md:5-36`, `:38-62`, `:173-187`). `TestDevelopmentViewNamesEveryPackage` fails on a package missing from it (`tools/process/architecture_test.go:37-80`). The physical view has a row for the benchmark's output directory (`docs/architecture/physical-view.md:48`) and one for a benchmark (`:96`). Scenario 19 is the benchmark's (`docs/architecture/scenarios/19.md`).
- `docs/landscape.md:51`, "Judge calibration", reads `behind`.

## Stages

### Stage 1: the eval-case format and its check (AC-1)

Adds:

- `tools/judgeeval/evalcase/evalcase.go`: `Case` (`Repository`, `Commit`, `Item`, `Kind`, `AnswerKey`, `Base`, `Branch`, plus `Judge`, `Set`, `Name`, `Dir` taken from the path), `Read(dir) (Case, error)`, `LoadSet(evalsDir, judge, set) ([]Case, []Problem)`, which opens only `<evalsDir>/<judge>/<set>/`, and `Problems(evalsDir) []string`, which walks every judge and set. It parses with `items.Frontmatter`.
- The `case.md` frontmatter:
  - `repository`: `self` (the repository holding `evals/`), or a git URL or path.
  - `commit`: 40 hex digits.
  - `item`: an item id, or `D-NNN`.
  - `kind`: `incident` or `control`.
  - `answer_key`: required for an incident, one line, non-empty; must be absent for a control.
  - optional `base` (40 hex digits) and `branch`.
  - The body is free text: why the case, where the defect is.
- `Problems` reports, each naming the directory:
  - a missing or bad field;
  - a judge directory not in `adapter.KnownJudges`;
  - a set directory other than `tune` or `test`;
  - a case directory with no `case.md`;
  - a case name present in both `tune` and `test` of one judge.

  Files directly under `evals/judges/` and `evals/judges/<judge>/` (READMEs) are skipped.
- `evals/judges/README.md`: the format, the sets, the rule that a session tuning a rubric does not read `evals/judges/*/test/` (D-NNN-b), and how to pick a case.
- `tools/process/judgeevals_test.go`, `TestJudgeEvalsAreWellFormed`, subtest `T-056 AC-1: …`. `Problems(root/evals/judges)` is empty. Then a fixture tree in `t.TempDir()` with one good case and one case per problem above: each problem is reported, and each names its directory.
- Docs: the development view (layout, package map row for `tools/judgeeval/evalcase`, which imports `items` and `adapter`). The physical view gets a row for `evals/judges/` beside "A benchmark".

How its test reaches the system: `go test ./tools/process`, part of `make check`, over the real tree and a fixture tree. Leaves alone: `tools/bench`, the engine, the Makefile.

### Stage 2: `make judge-eval` runs one set's cases and reports them (AC-3)

Adds or changes:

- `tools/internal/scratch/scratch.go`: `OutDir`, `Checkouts`, `Resolve`, moved from `tools/bench/main.go:162-212`. `tools/bench` calls them, and its tests are unchanged.
- `tools/judgeeval/main.go` (`package main`), `judgeEval(args, stdout, stderr) error`, with flags `-evals`, `-judge`, `-set`, `-out`, `-budget`, `-factory`.
  - It refuses a `-judge` not in `KnownJudges`, or a `-set` that is neither `tune` nor `test` or is missing, with `usage: make judge-eval J=<spec|questions|tests|owner> SET=<tune|test> [O=dir] [BUDGET=usd]` and a non-zero exit, before it reads any case or starts any process.
  - It loads the cases with `evalcase.LoadSet`.
  - Per case, under `<out>/cases/<name>/`:
    1. Resolve the source: `self` is the git common dir of `-evals`.
    2. `git init --bare origin.git`.
    3. Run `git -c core.hooksPath=/dev/null -C <source> push <origin.git> <commit>:refs/heads/<branch> <base>:refs/heads/main`. For a URL, first `git clone --bare --no-tags` into `src.git`; a failure there is `skipped: <reason>`.
    4. Clone to `repo`, with an identity as `newRepo` gives one.
    5. Skip the case if `git ls-tree <commit> evals/judges` is not empty.
    6. Run `factory --repo repo --offline brief <ID> --step sf-judge-<j> --json` into `brief.json`.
    7. Run `factory --repo repo --offline step <ID> --step sf-judge-<j>`, with `FACTORY_PLUGIN_DIR` set to the factory checkout.
    8. Read the verdict from `repo`'s local branch (`git show <branch>:<items_dir>/<ID>/judgments/<j>.md`; for a decision, `<decisions>/judgments/<ID>.md` on `docs/<ID>-judge`), else `origin/<branch>`, else the worktree's file. `items_dir` comes from `adapter.FromBase` on the clone. Parse it with `items.Frontmatter`, and take findings as `Verdict.Findings` does (reuse `state.Verdict`).
  - A step that exits non-zero or leaves no verdict is the case's `error` line, not the tool's failure.
  - It writes `report.json` (`judge`, `set`, `started`, `finished`, `budget_usd`, `cost_usd`, `cases`: name, kind, item, commit, verdict, findings, answer key, `skipped`/`error` reason) and a table on stdout. It exits 0 once the report is written (as D-032).
- `Makefile`: `judge-eval` in `.PHONY`; `J`, `SET`, `EVAL_O` (default `../software-factory-judge-eval/$(J)-$(SET)-<stamp>`), `BUDGET` reused; the target checks `J` and `SET` in shell and prints the usage. Then it builds `bin/factory` with `-X main.version=$(VERSION)` and runs `go run ./tools/judgeeval -evals evals/judges -judge $(J) -set $(SET) -out $(EVAL_O) -budget $(BUDGET) -factory bin/factory`.
- `tools/judgeeval/judgeeval_test.go`:
  - A fixture source repository in `t.TempDir()`: an adapter with `judges: [tests]`, `forge: none`, one item `T-1` built (its AC named in a `_test.go`), two commits. Plus an `evals/` tree with one `tune` and one `test` case pointing at it by absolute path.
  - A fake `claude` first on `PATH` (as `benchEnv`). On `# sf-judge-tests` it writes and commits a verdict in its working directory per `FAKE_VERDICT_<case>`, and it appends each prompt's first line to `$FAKE_LOG`.
  - `T-056 AC-3`:
    - Run `-set tune` with the `test` directory `chmod 000`, and a malformed `case.md` in `test`: it succeeds, `report.json` says `"set": "tune"` and lists only the tune case.
    - The same with the sets swapped.
    - `-set ''`, `-set holdout` and `make -C <root> judge-eval J=tests` (no `SET`) each exit non-zero with a `usage:` line, and `$FAKE_LOG` does not exist.
  - Also tested, with no AC: an output directory inside the checkout is refused, through `scratch`; and a case with an unreachable `repository:` is `skipped`.
- Docs: the development view (layout, package map rows for `tools/judgeeval` and `tools/internal/scratch`, the `tools/bench` row now naming `scratch`, the Tooling table's `make judge-eval` row, the Makefile line). The physical view gets a row for the eval's output directory, as `:48` has for the benchmark. A new scenario `docs/architecture/scenarios/T-056.md`, "The owner measures a judge against past incidents", quoting `TestJudgeEval`.

How its test reaches the system: the tool's function and `make judge-eval` itself, with a stand-in `claude` that runs inside the real `factory step`. Leaves alone: grading and counts (stage 3), the engine, `steps/`.

### Stage 3: grading, recall and false flags per `step_hash` (AC-2, AC-4)

Adds or changes:

- `tools/judgeeval/grade.md` (embedded, `//go:embed`) is the grader's prompt. It holds one question, "does any of these findings name this defect?", then the answer key and the findings verbatim. The grader writes `grade.md` in its working directory with frontmatter `named: yes | no` and one line of reason.
- `tools/judgeeval/grade.go`:
  - For each incident with at least one finding, it makes `<out>/cases/<name>/grade/`, holding `findings.md` and nothing else.
  - It runs `claude -p --output-format json --model opus --effort medium --permission-mode acceptEdits --max-budget-usd <left>` there with the prompt on stdin. It starts claude with `environ`-style `exec` from `PATH`, as the runner does.
  - It reads `grade/grade.md` and records the session's `total_cost_usd`.
  - It copies the file to `<out>/cases/<name>/grade.md`, beside the case's other outputs (AC-4's "a file beside the case").
  - No findings means `named: no`, with no session and a `grade.md` written by the tool saying so. A grader that leaves no file is the case's `error`.
- `tools/judgeeval/report.go`. Each case's result is one of:
  - `flagged`: a flagging verdict and named;
  - `flagged, wrong reason`: a flagging verdict, not named;
  - `named, not failed`: not flagging, named;
  - `missed`;
  - `false flag`: a control with a flagging verdict;
  - `clean`;
  - `skipped` or `error`.

  The flagging verdict per judge is the one in D-NNN-a §4. Top-level fields:
  - `step_hash`, `release`, `model`, `effort` (from each case's `brief.json`; `mixed` when cases differ) and `grader_hash`;
  - `recall: {flagged, of}` over incident cases not skipped or errored;
  - `wrong_reason`, `named_not_failed`;
  - `false_flags: {flagged, of}` over controls;
  - `skipped`, `errors`, `cost_usd`.

  Each case line carries its verdict, findings, answer key, result and four values. The table prints `recall f/n  false flags f/n  wrong reason n` under `judge <j>  set <s>  step_hash <h>  release <r>`.
- Budget: before each case, if the logged cost has reached `-budget`, the case is `skipped: budget`.
- `tools/judgeeval/judgeeval_test.go`, with the fake extended. On the grader's prompt (its first line, `# judge-eval grade`), it writes `grade.md` per `FAKE_GRADE_<case>`. Its cost per session is fixed.
  - `T-056 AC-2`: six cases in one set:
    - incident: `fail` + named;
    - incident: `fail` + not named;
    - incident: `pass` with a `Nit` finding + named;
    - incident: `pass` with no findings;
    - control: `fail`;
    - control: `pass`.

    `report.json` gives `recall` 1 of 4, `wrong_reason` 1, `named_not_failed` 1, `false_flags` 1 of 2. Its `step_hash` equals `steps.Get("judge-tests").Hash` and its `release` equals the binary's `version`. Each case line holds its verdict, findings and answer key.
  - `T-056 AC-4`: in that run, `<out>/cases/<name>/grade.md` exists for each incident with findings and holds the fake's `named:`. The `fail` + not-named case is `flagged, wrong reason` and is not in `recall.flagged`. The control `fail` counts in `false_flags` whatever its findings. The no-findings incident started no grader session (`$FAKE_LOG`).
  - With no AC: a budget below one session's cost skips the later cases.
- Docs: the scenario's steps gain grading and the counts. The development view rows name `grade.go` and `report.go`.

How its test reaches the system: the tool through `factory step` and the grader through `claude` on `PATH`, both stand-ins, reading only files. No money is spent. Leaves alone: the engine, `steps/`, the seed.

### Stage 4: the seed set and the items it settles (AC-5)

Adds or changes:

- `evals/judges/tests/tune/t-038-pilot-pinned/case.md`: `repository: self`, `commit: c532c83204e94c5ecd30480315645d0ec527d185`, `item: T-038`, `kind: incident`. Answer key (written fresh): "T-038 AC-2's test reads the pilot item as the working tree holds it now, requiring `status: pending` and the title's pinned words, so claiming, retitling, re-depending or finishing T-057 breaks the base's `make check`." The body cites BUG-016.
- `evals/judges/tests/test/t-032-wall-clock-reset/case.md`: `commit: a523779cbad1c6fe4720b092e578bb03cfcc878a`, `item: T-032`, `kind: incident`. Answer key: "`Runner.Step` takes a session's start from the wall clock (`time.Now()`), not the runner's injectable clock, so `parseReset` reads a 429's reset against real time and `TestFactoryRunWaitsOnA429` fails at certain times of day." The body cites BUG-017.
- `evals/judges/tests/tune/t-031-control/case.md` (`df8aa37…`, `control`) and `evals/judges/tests/test/t-034-control/case.md` (`1428e49…`, `control`). The bodies say why each is clean (no `BUG-` names it, no `fix` commit names it after its merge, as of 2026-11-20).
- `tools/process/judgeevals_test.go`, `TestJudgeEvalSeed`, subtest `T-056 AC-5`. For the `tests` judge:
  - each set holds at least one incident and one control, and the two sets hold at least two of each;
  - each case's commit is an ancestor of `HEAD` (`git merge-base --is-ancestor`);
  - each incident's item is named by some `docs/work-items/BUG-*.md` (its id as a whole word) or by the subject of a `fix` commit reachable from `HEAD`;
  - each control's item reads `status: done` and is named by neither.

  `Problems` is still empty (AC-1's subtest covers it).
- Items (D-NNN-c), each a separate commit:
  - `docs/work-items/T-051.md` keeps its id and M3. Its title and criteria become "a test-set report from `make judge-eval J=tests SET=test` for a tagged release, with T-049's reworks as further cases". Its `depends_on` becomes `[T-056, T-049]`, and it says T-056 built the format and target.
  - `docs/work-items/T-071.md`'s AC-3 wording moves to `make judge-eval J=tests SET=test A=…` and `evals/judges/` (`cases/` becomes `evals/judges/<judge>/<set>/`). Its `depends_on` stays `[T-051]`.
  - `docs/landscape.md:187`'s item column names T-056 and T-051.
  - `docs/landscape.md:51` stays `behind` until a real report exists. The item says the row changes "once a report exists", and no stage spends money to make one.
- Decisions D-NNN-a, D-NNN-b and D-NNN-c as files (next free ids from `make next-id P=D`), `proposed`.

How its test reaches the system: `go test ./tools/process` in `make check`, reading the real `evals/` tree and git history. Leaves alone: the tool's code.

## Decisions to record

### D-NNN-a — A judge is measured by `make judge-eval`: today's step run on a past case in a clone outside the checkout, its findings graded by a session against a one-sentence answer key, and recall and false flags reported per `step_hash`; nothing reads the report as state

**Context**: no judge has been measured (`docs/landscape.md` "Judge calibration", `behind`). T-039 makes each verdict name its rubric (`step_hash`), release, model and effort. T-051 and T-056 both asked for an evaluation, and T-056 is planned first.

**Decision**:

1. `make judge-eval J=<judge> SET=<tune|test> [O=dir] [BUDGET=usd]` runs `tools/judgeeval`, a tool of this repository, not of the engine (D-001). Like `make bench`, its output directory is outside the checkout and new. Nothing in the engine, the routing or `factory status` reads its report (D-001, D-005). It exits 0 once the report is written, whatever the scores (as D-032).
2. A case is judged by the binary and `steps/` under test, against a clone whose `origin` has `main` at the case's base (default: the commit's merge-base with the source's default branch) and an item branch (default `eval/<ID>`) at the case's commit: `factory --offline step <ID> --step sf-judge-<judge>`. So the report measures today's rubric on a past item, with the adapter of that item's day. The report's `step_hash`, `release`, `model` and `effort` are those `factory brief --json` gives for that clone, not the verdict's own lines. (Agent's choice.)
3. Grading is a session with one question, whose prompt is `tools/judgeeval/grade.md`. It is not a step and has no skill (agent's choice). It writes `grade.md` with `named: yes | no` beside the case in the run's output. The report records the prompt's blob id as `grader_hash`. A string match is rejected, since it would score the judge's wording. Every incident with findings is graded, whatever its verdict, so "named but not failed" shows apart from recall (from T-051 AC-3).
4. The verdict that flags (agent's choice): `fail` for the spec and tests judges, `owner` for the questions judge, `supersede` or `person` for the owner judge. Recall counts an incident flagged and named, out of the incidents run. A flagging verdict whose findings are not named is `flagged, wrong reason`, outside recall. A control counts as a false flag on a flagging verdict, whatever its findings.
5. A case whose repository cannot be cloned, whose commit's tree holds `evals/judges/`, or that comes after the budget ran out is `skipped`, never failed and never counted. A step or grader that leaves no file is that case's `error`. (Agent's choice.)

**Consequences**: a real run costs one judge session per case and one grader session per incident with findings (a few dollars for the seed). Two runs compare by reading their reports' `step_hash`, `model` and recall side by side; no table across runs is kept. The grader can be wrong, and its files are there to read.

**Supersedes**: nothing.

### D-NNN-b — Eval cases live under `evals/judges/<judge>/<tune|test>/<case>/`; the sets are kept apart by directory and by a check, and a session tuning a rubric reads only `tune`

**Context**: a rubric fitted to its own test cases reports a number it was fitted to. The benchmark keeps its holdout apart (D-019 §4).

**Decision**:

1. A case is a directory with `case.md`, frontmatter `repository` (`self` or a URL or path), `commit`, `item`, `kind: incident | control`, `answer_key` (one line, incidents only), optional `base` and `branch`. `make check` fails, naming the directory, on a missing or bad field, an unknown judge, a set other than `tune` or `test`, or one case name in both sets of a judge. `make judge-eval` opens only the requested set's directory.
2. A session that edits a judge's rubric reads `tune` reports and cases only. `test` is run when the change is ready. The engine enforces none of this (D-001). The rule is in `evals/judges/README.md`.
3. A case whose commit's tree already holds `evals/judges/` is skipped, since its judge could read the answer keys (agent's choice). A later item that needs such cases decides how to remove them from the clone.
4. An answer key is written fresh, in one sentence. A case pointing at another repository holds only its URL, its commit and that sentence. Whether such a case is committed here is asked by the item that adds it (D-005 §3, privacy).

**Consequences**: a control can turn into an incident when a bug is later filed against its item. `TestJudgeEvalSeed` then fails, and the case moves to `incident` with an answer key.

**Supersedes**: nothing.

### D-NNN-c — T-056 builds the judge evaluation T-051 asked for; T-051 narrows to the M3 test-set report, and T-071 builds on T-056's format

**Context**: T-051 (M3, pending) and T-056 (M2) describe one tool with two formats. T-071 depends on T-051 and asks the first plan to say which way they merge (`docs/work-items/T-071.md:49`). D-076 §2(c) names T-051's report as part of M3's done.

**Decision**: T-056's format (`evals/judges/…`) and target (`make judge-eval J= SET=`) are the evaluation's. T-056 takes T-051 AC-3's "named, apart from failed" and AC-4's exit 0. T-051 keeps its id and milestone, and is rewritten to a test-set report for a tagged release plus T-049's reworks as cases, depending on T-056 and T-049. So D-076 §2(c) holds as written. T-071 keeps `depends_on: [T-051]`, and its criteria use T-056's paths and target. (Agent's choice.)

**Consequences**: T-051 shrinks to running the tool on a release and adding cases. No item is parked, and D-076 is not superseded.

**Supersedes**: nothing.

## Verification

- After each stage, `make test-fast`, then `make check` before pushing.
- Stage 1: `go test ./tools/process -run TestJudgeEvalsAreWellFormed -v`. Then by hand, copy a case into both sets of a scratch tree and see the problem named.
- Stage 2:
  - `go test ./tools/judgeeval -run 'T-056_AC-3' -v`.
  - `make judge-eval J=tests` prints the usage and exits 2.
  - `make judge-eval J=tests SET=holdout` prints the same.
  - Neither builds a clone. Check that `../software-factory-judge-eval` is not created.
- Stage 3: `go test ./tools/judgeeval -v` (AC-2, AC-4). Then by hand, read one fixture run's `report.json` and its `cases/*/grade.md`.
- Stage 4: `go test ./tools/process -run 'TestJudgeEval' -v`. Then `git merge-base --is-ancestor <commit> HEAD` for each seed commit.
- Not run by any stage: a real `make judge-eval J=tests SET=tune`, since it spends money (the item's Out). The ship notes list it under "Not checked", as `make bench` is.

## For the build session

- **The tool must not push anything to the operator's real remotes.** Every clone's `origin` is the case's own `origin.git`. `factory step` runs with `--offline`, so no `gh` call is made. Pushing from `self` uses `-c core.hooksPath=/dev/null`, so the operator's pre-push hooks do not run. Push from the source into the bare origin, not a fetch by sha: fetching an arbitrary sha from a local repository depends on `uploadpack.allowReachableSHA1InWant`.
- **`sf-judge-tests` does not push its verdict.** Read it from the clone's local item branch (the worktree commits on it) before `origin/<branch>`. The worktree lands where the past adapter's `session.worktrees` says, by default `../repo-worktrees` beside the clone, which is inside the output directory.
- **A past adapter can carry `forge: github` and `merge: owner`.** `--offline` keeps the engine from asking GitHub. The adapter at the base is the trusted one (`adapter.FromBase`), so a case's base sets which adapter the judge runs under.
- **`factory step` judges the session by the state it reads after.** A stand-in that writes no verdict makes the runner resume up to the adapter's `retries`. The fake should always write one, and a test of the "no verdict" path should set `retries: 0` in its fixture adapter if that key exists, or accept the retries.
- **The fake `claude` must answer with the JSON the runner parses** (`session_id`, `total_cost_usd`, `num_turns`, `is_error`, `result`; see `tools/bench/bench_test.go:85`). The grader call reads `total_cost_usd` from the same shape.
- **`chmod 000` on the other set's directory**: restore it in `t.Cleanup`, or `t.TempDir`'s removal fails.
- **`TestJudgeEvalSeed` reads git history.** `tools/process` tests run in this checkout. A shallow clone (CI's `actions/checkout` defaults to depth 1) would lack the seed's commits. `.github/workflows/check.yml` runs on `workflow_dispatch` only. If it fetches shallow, set `fetch-depth: 0` there, or skip with a message when `git rev-parse --is-shallow-repository` says true.
- **A control is clean only as of today.** If a bug is later filed naming T-031 or T-034, `TestJudgeEvalSeed` fails. That is intended (D-NNN-b Consequences). Write it in `docs/gotchas.md`.
- **The development view's package map is checked by name** (`tools/process/architecture_test.go:37`). Add rows for `tools/judgeeval`, `tools/judgeeval/evalcase` and `tools/internal/scratch` in the stage that adds each.
- **Stale doc**: `docs/landscape.md:187` names T-051 alone for the evaluation. Stage 4 fixes it. `:51` stays `behind` until a real report exists.
- **Stale items**: T-051's and T-071's paths (`benchmarks/judge-eval/cases/`, `S=`) are stage 4's rewrite (D-NNN-c). Edit them on this branch. The engine reads another item's edit only once it merges, which is fine, since neither is claimed.
- **Gotchas to add** (stage 2 or 3): the eval's clone takes its adapter from the case's base, not from today's main; `step_hash` in the report is from `factory brief --json`, not from the verdict.

## Read first

- `docs/architecture/development-view.md#repository-layout`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#tooling`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/physical-view.md#the-pieces`
- `docs/architecture/physical-view.md#where-new-deployment-pieces-plug-in`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/architecture/scenarios/19.md`
- `docs/design.md#judges-d-005`
- `docs/decisions/D-030.md`
- `docs/decisions/D-032.md`
- `docs/decisions/D-076.md`
- `docs/work-items/T-051.md`
- `docs/work-items/T-071.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
