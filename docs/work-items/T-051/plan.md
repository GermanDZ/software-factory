# T-051 plan: A test-set report from make judge-eval J=tests SET=test exists for release v0.2.0, over the cases T-074 adds from T-049's reworks and clean merges

## Owner questions

None.

## Answers taken

- **The release tag `v0.2.0` is a person's** (owner verdict, `judgments/owner.md`, 2026-11-21; D-015, D-054 §2 cases 1 and 3). The build does not start until `v0.2.0` exists in the clone and T-074 is merged before it; no session pushes a tag.
- **The build session runs the evaluation, at `BUDGET=20`** (owner verdict 2026-11-21, item Notes' D-NNN-a; D-054 §2 supersedes D-005 §3 case 2). The build writes D-NNN-a as a proposed decision; the owner judge judges it on the branch (`merge: self`, D-071 §3).
- **The report path is `benchmarks/judge-eval/reports/<tag>.json`**, as D-030 has a tagged release's bench report copied to `benchmarks/<name>/reports/<tag>.json` (the item's AC-1).
- **The judge evaluation's format and target are T-056's** (D-115); this item changes neither `tools/judgeeval` nor `evals/judges/`.
- **A run that cannot start inside a session, or spends the budget before the set is run, is a build stop, not a smaller report** (item Notes). This plan adds a third such case, a run that outlasts one command's time limit (D-NNN-b below, agent's choice).
- Nothing here is one of D-054 §2's cases beyond the tag: the money is within the adapter's daily budget (`.claude/factory.yml:66`, 120 USD) and its spending is the owner judge's (D-054 §2), so no question is left for the owner.

## Facts

- `make judge-eval` builds `bin/factory` with `-X main.version=$(VERSION)` and runs `tools/judgeeval` over `$(HERE)evals/judges` of the checkout it runs in, `BUDGET` 20 by default; the comment says "nothing runs it but a person" (`Makefile:92-106`). `VERSION` is `git describe --tags --always --dirty` (`Makefile:9`): in a clean detached worktree at the tag it is `v0.2.0`; any untracked or edited file makes it `v0.2.0-dirty`, any later commit `v0.2.0-N-g<sha>`.
- The report's `release` and `step_hash` come from each case's `factory --offline --json brief <ID> --step sf-judge-tests` in the case's clone, `"mixed"` when cases differ (`tools/judgeeval/main.go:191-209`, `report.go:21-27`, `report.go:99-108`); `release` is the binary's ldflags version (`internal/release/release.go:14-24`, `cmd/factory/internal/cli/cli.go:427`).
- `report.json`'s fields: `judge`, `set`, `step_hash`, `release`, `recall` `{flagged, of}`, `wrong_reason`, `named_not_failed`, `false_flags` `{flagged, of}`, `skipped`, `errors`, `problems`, `cases[]` with `name` (`tools/judgeeval/report.go:14-38`, `:47-65`). A case's `name` is its directory's base name (`tools/judgeeval/evalcase/` `Read`, `c := Case{Dir: dir, Name: filepath.Base(dir)}`; `main.go:97`).
- Cases run one after another, in one process (`tools/judgeeval/main.go:96`); the report is written only at the end.
- A `self` case's commits are pushed from the repository that holds the evals (`main.go` `eval.source`, `:274-288`): a worktree of this clone shares its objects, so a detached worktree at the tag can run every `self` case.
- Recent `sf-judge-tests` sessions in this clone's run log took 107 s, 183 s, 294 s and 344 s and cost 0.51 to 1.58 USD (`.git/factory/runs.jsonl`, T-049, T-052, T-050 on 2026-11-20/21). Each incident also runs a grader `claude -p` session (`tools/judgeeval/grade.go`).
- At `origin/main` 867947a the `test` set holds `t-032-wall-clock-reset` (incident) and `t-034-control` (control); `tune` holds `t-031-control` and `t-038-pilot-pinned` (`ls evals/judges/tests/*`). T-074 (filed on `origin/docs/T-074-file`, `docs/work-items/T-074.md` there) adds at least two incidents alternating `test`, `tune` and keeps controls ≥ incidents in each set, so the `test` set at the tag will hold at least three cases and probably four.
- The only tag is `v0.1.0`; `.claude-plugin/plugin.json:4` reads `"version": "0.1.0"` (`git tag`).
- **`TestBenchmarksAreWellFormed` fails on the path AC-1 names.** `benchmarkProblems` requires every direct subdirectory of `benchmarks/` to hold `brief.md` and an executable `holdout/run` (`tools/process/benchmarks_test.go:334-339`, `:372-391`), and `benchmarks/README.md:9` says so; `benchmarks/judge-eval/` has neither.
- `benchmarks/README.md:7` says a tagged release's report is "copied by hand … and committed by the owner at the release"; D-030's Consequences say "copied by hand".
- `tools/process/` and `Makefile` are `checks:` (`.claude/factory.yml:12`): a branch that changes them shows under `## Checks changed` and needs a decision it adds naming the path (D-117).
- The session allows only `Bash(make:*)`, `Bash(go:*)`, `Bash(git:*)`, `Bash(gofmt:*)`, `max_budget_usd: 10` (`.claude/factory.yml:73-74`); `make judge-eval` is a `make` command, and the nested sessions it starts are their own processes, charged to the case clones' run logs, not to the build session's budget.
- The "Judge calibration" row is `docs/landscape.md:51` (third column: "no record of whether a `verified` item was later fixed; each verdict now records … (T-039) …", grade `behind`); `docs/landscape.md:187` names "T-051 (the M3 report)".
- CI checks out with `fetch-depth: 0` (`.github/workflows/check.yml:13`), which fetches tags, so a test that reads `v0.2.0` reaches it there; a worktree shares the clone's tags.
- A tools/process test already makes a detached worktree at a fixed commit (`tools/process/inprocess_test.go:90`); tools/process tests read git with `exec.Command("git", …)` (`batchedreads_test.go:56`).
- `tools/process` is described in `docs/architecture/development-view.md:68` (its test list) and `benchmarks/` in `development-view.md`'s layout; the judge eval run's output is `docs/architecture/physical-view.md:49`.

## Stages

### Stage 1: the v0.2.0 test-set report, its row and its test (AC-1, AC-2, AC-3)

Precondition, checked first, before any money is spent: `git rev-parse --verify -q refs/tags/v0.2.0^{commit}` succeeds, `git show v0.2.0:.claude-plugin/plugin.json` reads `0.2.0`, and T-074's cases are in `git ls-tree v0.2.0 evals/judges/tests/` (more than the four of 867947a). If the tag is missing, the build ends at once with no commit (the item waits for the owner); if the tag lacks T-074's cases, a build stop (`stop.md`) saying the tag predates T-074.

Test first, in a new `tools/process/judgeevalreport_test.go`:

- `TestJudgeEvalReport` with the three criteria as subtests named `T-051 AC-1: …`, `T-051 AC-2: …`, `T-051 AC-3: …`, each run against the real files and against fixtures through one function, `judgeEvalReportProblems(report []byte, cases []string, landscape []byte, tag string) []string`, so each failure the criteria list is shown to fail:
  - AC-1: reads `benchmarks/judge-eval/reports/v0.2.0.json`; a problem when the file is missing or does not parse, or `judge` ≠ `tests`, `set` ≠ `test`, `release` ≠ `v0.2.0` (fixtures: no file, `judge: spec`, `set: tune`, `release: v0.2.0-dirty`).
  - AC-2: the case names are `git ls-tree -d --name-only refs/tags/v0.2.0:evals/judges/tests/test/` from `root`; a problem for each name missing from the report's `cases[].name` and each report case not in the tree (fixtures: one dropped, one extra). A missing tag is a failure naming the tag, never a skip.
  - AC-3: the line of `docs/landscape.md` that starts `| Judge calibration |` contains `v0.2.0`, the report's `step_hash`, and the four counts written as in D-NNN-c below; a problem for each one absent (fixtures: each count changed by one, the tag missing, the hash missing).
- Leaves alone: `tools/judgeeval`, `evals/judges/`, `TestJudgeEvalsAreWellFormed`.

Then, the changes:

- `tools/process/benchmarks_test.go`: `benchmarkProblems` skips `judge-eval` (a constant beside it, with a comment citing D-NNN-c), and its fixture subtest gains a `judge-eval/reports/x.json` with no brief that reports no problem. `benchmarks/README.md`: a `## judge-eval` section saying `benchmarks/judge-eval/reports/<tag>.json` holds a tagged release's `make judge-eval` report and is no benchmark; line 7's "by hand … by the owner" corrected for judge-eval reports (a session copies it, D-NNN-a).
- The run (D-NNN-a, D-NNN-b): `git worktree add --detach <scratch>/v0.2.0 v0.2.0` outside the checkout (e.g. `../software-factory-judge-eval/v0.2.0-src`), then, from that worktree, `make judge-eval J=tests SET=test BUDGET=20 O=<outside both>` in the foreground with the Bash tool's 600000 ms timeout. Check `report.json`'s `release` is `v0.2.0` (not `-dirty`), `errors` and `skipped` are 0 and `cost_usd` ≤ 20; copy it to `benchmarks/judge-eval/reports/v0.2.0.json` byte for byte; `git worktree remove` the source worktree. A report with `errors` or `skipped` above 0 is still the report (D-032's reading); the build says so in its notes and a stop is not needed unless the set was not run (budget spent).
- `docs/landscape.md:51`: the third column gains the sentence of D-NNN-c with the report's numbers; `:187`'s "T-051 (the M3 report)" becomes "T-051 (the `v0.2.0` report)". The grade `behind` is left as it is (agent's choice: a landscape read regrades it).
- `Makefile:97`: "nothing runs it but a person" becomes "a person, or T-051's build at a release (D-NNN-a)".
- Docs: `docs/architecture/development-view.md:68` names `TestJudgeEvalReport` (`judgeevalreport_test.go`) and the `judge-eval` exception of `TestBenchmarksAreWellFormed`; the layout's `benchmarks/` line names `judge-eval/reports/`. `docs/architecture/scenarios/T-056.md` gains a step: a release's report is kept at `benchmarks/judge-eval/reports/<tag>.json` and its counts in the landscape row (or a new `scenarios/T-051.md` if that one does not fit). Decisions D-NNN-a, D-NNN-b, D-NNN-c written as `proposed`, naming `tools/process/` and `Makefile` so `## Checks changed` is explained.

How the test reaches the system: it reads the committed report, the tag's tree through `git ls-tree` and the committed landscape doc, as `make check` and CI run it; nothing is faked but the fixtures that show each failure.

Fits one session: one run (~4 cases, 15-25 minutes of nested sessions, about 4 to 8 USD by the run log's numbers), one test file, a few doc lines. Mergeable on its own.

## Decisions to record

**D-NNN-a — T-051's build session runs `make judge-eval J=tests SET=test BUDGET=20` at `v0.2.0` and commits its report** (owner verdict 2026-11-21, agent's choice; text as the item's Notes): a detached worktree at the tag outside the checkout, `O` outside both, the report copied to `benchmarks/judge-eval/reports/v0.2.0.json` on the item's branch, as D-030 has a tagged release's bench report copied. 20 USD is the target's default, above the adapter's `max_budget_usd: 10` per session and within its daily budget; under D-054 §2 that is the owner judge's to approve. The Makefile's "nothing runs it but a person" cites this decision. A run that cannot start from inside a session, or spends the budget before the set is run, is a build stop with the reason. Supersedes nothing; refines D-030's "copied by hand" for this report.

**D-NNN-b — A judge-eval run that a session's one command cannot hold is a build stop, not a background run** (agent's choice): the Bash tool holds a foreground command at most 600000 ms; the session allows only `make`, `go`, `git` and `gofmt` and its brief forbids background work it would end the turn on. So the build runs `make judge-eval` once, in the foreground, at that timeout. A run the timeout kills is a build stop whose reason names the limit, the cases finished (from the output directory's `cases/*/`) and what was spent, and the revise moves the run to a person at a terminal, who copies the report the same way. No partial report is committed, and the tool is not changed to run a subset (AC-1 asks for `make judge-eval`'s report). Rejected: backgrounding `make` and polling, which the session's allowed tools and its brief do not support; a `-case` flag, which makes a report AC-1 does not name. Supersedes nothing.

**D-NNN-c — `benchmarks/judge-eval/` holds judge-eval reports and is no benchmark; the landscape row carries the counts in one fixed sentence** (agent's choice): `TestBenchmarksAreWellFormed` skips `benchmarks/judge-eval/`, which holds only `reports/<tag>.json`. The "Judge calibration" row's third column adds: "`v0.2.0` test set (`benchmarks/judge-eval/reports/v0.2.0.json`, step `<step_hash>`): recall <recall.flagged>/<recall.of>, false flags <false_flags.flagged>/<false_flags.of>, flagged, wrong reason <wrong_reason>, named, not failed <named_not_failed>", and `TestJudgeEvalReport` checks those substrings. The grade stays a landscape read's. Changes `tools/process/` (a `checks:` path). Supersedes nothing.

## Verification

- `git rev-parse --verify -q 'refs/tags/v0.2.0^{commit}'` and `git show v0.2.0:.claude-plugin/plugin.json`: the tag exists and is `0.2.0`; `git ls-tree -d --name-only v0.2.0:evals/judges/tests/test/` lists T-074's `test` cases.
- Before the run: `go test -count=1 -run 'TestJudgeEvalReport|TestBenchmarksAreWellFormed' ./tools/process` fails on the missing report and the missing row text, and the fixture subtests pass.
- After the run: `jq '{judge,set,release,step_hash,recall,false_flags,wrong_reason,named_not_failed,errors,skipped,cost_usd,cases:[.cases[].name]}' benchmarks/judge-eval/reports/v0.2.0.json` by eye against the `ls-tree` list; `cmp` with the output's `report.json`.
- Break each in turn and see the test fail, then restore: change `release` to `v0.2.0-dirty`; drop a case from `cases`; change one count in the landscape row.
- `make check` green; `bin/factory evidence T-051` names all three criteria; `git status` clean and `git worktree list` without the scratch worktree.

## For the build session

- **The path AC-1 names breaks `TestBenchmarksAreWellFormed`** (`tools/process/benchmarks_test.go:372-391`): every directory under `benchmarks/` must be a benchmark. Exempt `judge-eval` in the same commit as the report, and say so in `benchmarks/README.md:9`, or `make check` goes red.
- **Run from a clean detached worktree, never from this checkout.** `make judge-eval` reads `evals/judges/` from the checkout it runs in (`Makefile:106`) and stamps `git describe --dirty` (`Makefile:9`): from the item's branch it would read `v0.2.0-N-g…` and this branch's evals. Leave nothing untracked in the worktree (no `O` inside it; `scratch.OutDir` refuses that anyway), or the stamp reads `-dirty`. `go build` writes `bin/`, which is git-ignored, so it is not dirty; check `git status --porcelain` there before the run.
- **One foreground command holds at most 10 minutes; the set likely takes longer.** With ~4 cases at 2-6 minutes of judge session each plus a grader per incident, the run may be killed by the Bash tool's 600000 ms timeout and its report never written (the report is written only at the end, `main.go:96`). That is D-NNN-b's build stop: write `stop.md` naming the limit, the cases under `O/cases/` with a `step.log`, and the cost the case clones' run logs hold; commit no partial report.
- **The tag must be in the clone.** The build session cannot fetch (credentials dropped, `lockedEnv`); if `v0.2.0` is not there, end with no commit and say so: the item waits for the owner, and a stop would wrongly send it to revise.
- **`release` reads `mixed` or `v0.2.0-…` if anything differs between cases**: compare it to `v0.2.0` before copying; a wrong stamp means the run was not from the tag, so rerun only if the budget left allows, else stop.
- **`tools/process/` and `Makefile` are `checks:` paths** (`.claude/factory.yml:12`): the decisions the branch adds must name them, or the tests judge finds the change unexplained (D-117, gotchas "`checks:` is read from the base").
- **Write the decisions before `factory gate`**: one added after makes the gate record stale (gotchas, the engine reads git).
- **Stale docs to fix in the build:** `Makefile:97` ("nothing runs it but a person"); `benchmarks/README.md:7` ("copied by hand … committed by the owner"); `docs/landscape.md:187` ("T-051 (the M3 report)"); the item's Notes cite D-054 §5's 40 USD daily budget, but the adapter now sets `daily_usd: 120` (`.claude/factory.yml:66`) — the 20 USD fits either.
- **The AC-2 test must read the tag, not the checkout**: cases T-074 or later items add to `test` on main after the tag would otherwise break it. Resolve `refs/tags/v0.2.0`, not `v0.2.0`, so a branch of that name cannot shadow it (gotchas, "A base must be a remote-tracking branch").

## Read first

- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/physical-view.md`
- `docs/architecture/scenarios/T-056.md`
- `docs/gotchas.md#working-in-this-checkout`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#running-sessions`
- `benchmarks/README.md`
- `docs/decisions/D-030.md`
- `docs/decisions/D-115.md`
- `docs/work-items/T-051/judgments/owner.md`
