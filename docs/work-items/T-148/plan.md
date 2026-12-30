# T-148 plan: make bench B=replay scores a build with checks of its item's criteria that a correct build passes whatever its wording

## Owner questions

None.

## Answers taken

- The score stays tests a tool runs; no model grades a build, and the engine is untouched (D-001, D-005, the item's Out).
- Checks reach the build through the binary (D-223 §1). Cases, `until` and the case's repository do not change (D-223 §1 and §2, D-270).
- The run of 2026-12-29 is already read: D-271 keeps the split between plan and build, and §2 reopens it once "a correct build passes whatever its wording". So the item's note that T-145's AC-4 waits for the owner is out of date; nothing here decides it.
- **Where the other correct builds come from** (the spec judge's finding on point 4). `../software-factory-bench` is not on this machine, as it was not on the judge's. The builds are written by hand; see draft decision §3. If the build session finds the directory, it may pin a diff from it instead, after reading it as the item says.
- **AC-5 stays `[tried]`** (the spec judge's finding on point 1). A plan does not rewrite criteria. What the finding asks for is done anyway: the build runs the command over the ten cases before its last commit and records the output in `ship-notes.md`, and a test in `make check` holds the README's counts to the pins. The person's try repeats a run already seen green.
- The bug-test change is in no criterion (the judge's first note), so stage 1 names it and a test covers it.

## Facts

The tool, as the item's Causes say (checked):

- The own files are the merge's, written over the result at their paths (`tools/replay/score.go:91-93`, `:127-137`); only a file the result *added* is removed for a clash (`:86`, `:154-166`); only top-level tests count (`readJSON`, `:246-266`).
- The score tree is made by pushing one ref into `<dir>/score` (`score.go:63-79`), so any commit of the source can be scored the same way. `-reference` already does that for the merge (`tools/replay/run.go:81-86`).
- `Checker.Check` holds a pin to the history (`tools/replay/replaycase/replaycase.go:137`) and has two callers: the tool, before any case is made (`setup`, `tools/replay/main.go:111`), and `make check`, through `TestReplayCasesPinned` (`tools/process/replaycases_test.go:43`). A fault added in `Check` reaches both.
- `bugKey` (`replaycase.go:193`) compares item, merge and tests only, so a new field on a bug pin does not disturb the line rule.
- `Load` (`replaycase.go:50`) unmarshals leniently: an unknown or a missing key is no error.
- `report.json`'s `own` and the table's `OWN` are asserted by `tools/replay/acceptance_test.go` (`:983-1009`, `:1193-1207`), `joined_acceptance_test.go` (`:271-353`, `:714-731`, `:836`) and `score_test.go`. `accWriteBench` (`acceptance_test.go:357`) writes every fixture's `cases.yml`; `casegate_test.go:171` uses it too.

The cases:

- The ten items hold 36 criteria at their merges' first parents: T-092 4, T-097 4, T-048 5, T-107 1, T-108 1, T-096 4, T-112 4, T-110 3, T-076 5, T-044 5.
- All ten first parents have `cmd/factory/internal/factorytest` with `Main`, `ShipRun`, `NewRepo`, `ClaimRepo`, `PlugRepo`, `PlugEnv`, `PlugRun` and `ToolsRun`. `NewMergeJudge` and `GitStarts` are missing at T-048, T-076 and T-044; `MarkHooks` is there only at T-112.
- **The format was tried while planning.** A check of T-092 AC-1 in a package of its own, `cmd/factory/heldout`, with its own `TestMain` calling `factorytest.Main(m, &bin)`, asking only for each line's id, title, verdict and date and their order, passed on the merge and failed on its first parent (`unknown command "decisions"`). 22 s for the first tree with a cold build cache, 3.5 s for the second.
- The bug tests are eight: BUG-029 one, BUG-023 three, BUG-034 three, BUG-036 one. The last four never compile (`benchmarks/README.md:33`), so four stay.
- The adapter ignores keys it does not know at these commits (no `KnownFields` in `internal/adapter`), so an unbuilt field is silently accepted on a first parent.
- The non-test, non-docs diffs of the ten merges are 3,783 lines together.

What scans the repository's files: `gofmt -l .` reads every `.go` file (`Makefile:95`), and `tools/process` reads every tracked `*_test.go` for names (`testnames_test.go`), some of those scans without skipping `testdata`. A file that does not end in `.go` is out of reach of all of them and of `go test ./...`.

Invariants kept (development view, "Invariants a change must not break"): package dependencies stay as listed (`tools/replay/replaycase` imports no other package of the module); every package stays in the view. No extension point is listed for a benchmark; the ones used are `Checker.Check` for pins and `-reference`'s path for scoring a tree with no session.

## Stages

One branch; each stage is green and could merge on its own.

### The format (agent's choice), for the acceptance tests and the build

Beside `cases.yml`, per case:

- `checks/<ID>/check_test.go.txt`: one Go test file, `package replaychecks`, with its own `TestMain`. A criterion's check is the top-level `func TestAC<n>(t *testing.T)`.
- `checks/<ID>/other.patch`: a `git apply` patch that makes the other correct build.

In `cases.yml`, per case; `own:` stays, as the record of how D-223 §1 chose the case, and is not scored:

```yaml
  - item: T-1
    merge: <sha>
    own: [...]
    other: {onto: merge, from: "by hand: <what differs>"}   # onto: merge | parent
    dropped: {AC-2: "<the reason>"}
    bugs:
      - item: BUG-1
        merge: <sha>
        tests: [...]
        left_out: "<why no result can compile them>"        # optional
```

`onto: parent` applies the patch to the merge's first parent (a whole build, as a replay's result is); `onto: merge` applies it to the merge.

A tree is scored by writing the check file to `cmd/factory/replaychecks/check_test.go` (the directory removed first) and running `go test -json` on that package alone. Its package has no other file, so no name in the build's own test files can clash (AC-4).

`report.json`:

- a run has `criteria: {passed, total}` in place of `own`, and `bug` as today;
- `failing` entries are `{kind: "criterion", criterion: "AC-2", cause}` or, for a bug's test, as today with `kind: "bug"`; `cause` is `fail` (a skip too), `build` or `missing`;
- a case has `dropped: [{criterion, reason}]` and `bugs_left_out: [{item, tests, reason}]`;
- each of `totals` has `criteria` and `bug`; the report has `dropped` and `bug_tests_left_out`, counts over its cases.

The table: `CASE`, `DROPPED`, then per run `STATE`, `CRITERIA`, `BUG`, `SESSIONS`, `COST`, `SECONDS`; the total row the same; under it, one line with the number of bug tests left out.

The command that tries the checks: `go run ./tools/replay -cases <cases.yml> -out <dir> -try [-case ID]`, run by hand as `-reference` is, with no `-factory`. Per case it scores `merge`, `other` and `parent` and prints `T-1: 1 checked, 1 dropped`. A fault is a line `T-1 AC-1: <fails|does not compile> on other` (or `on merge`) or `T-1 AC-1: passes on parent`; a patch that does not apply is a fault of every checked criterion of its case, on `other`. The last line gives the totals of checked, dropped and faults. Exit 1 with any fault, else 0. A check that does not compile on the parent is a `note:` line and no fault: AC-2 does not list it, but it says the check uses something the merge added.

### Stage 1: the format, the score, the report and `-try` (AC-1, AC-2, AC-4)

Changes `tools/replay/replaycase/replaycase.go`, `tools/replay/{main,score,report,run}.go`, and the tests that asserted `own`. The real cases get `dropped` entries reading `not written yet (T-148)` for all 36, so the strict pin check holds from the first commit; the two later stages replace them.

- `Load` reads each case's two files; `Check` faults a criterion of the item as filed at the first parent with neither a check nor a reason, with both, a check or a drop naming no such criterion, a blank reason, and a check whose case has no `other.patch`. Each fault names the case and the criterion.
- The own round goes; the checks' round replaces it. Bug rounds stay, without those with `left_out`.
- AC-1: the tool built and run as a process, on the fixture source of `acceptance_test.go`, with the fake `claude`; reads `report.json` and stdout. Needs a fixture item with at least three criteria: one passed, one failed, one dropped. A second assertion covers a `left_out` bug.
- AC-2: the same process with `-try` on fixtures: a clean one (exit 0), then one fault at a time: a check too strict for `other`, one that does not compile, one that passes on the parent. The fake `claude` proves no session started.
- AC-4: a fixture base with a test file under `cmd/factory/`, and a result that adds to it a helper with the name of one in the check. The criterion passes.
- `TestAcceptanceT128*`, `TestAcceptanceT145*`, `TestScoreRounds` and `casegate_test.go` move from `own` to `criteria`, keeping their `T-nnn AC-n` names. The fixtures get check files through `accWriteBench`. The wrong-`own` pin stays refused.

Leaves alone: `prepare.go`, when a run stops, the arms, the engine, the steps.

### Stage 2: the checks of T-092, T-097, T-096, T-107 and T-108 (no AC of its own; 14 criteria towards AC-3)

Adds the five directories under `benchmarks/replay/checks/` and their pins. Shown by `-try -case <ID>` on each. No code changes, unless a check shows the tool wrong.

### Stage 3: the checks of T-048, T-112, T-110, T-076 and T-044, and the documents (AC-3, AC-5)

Adds the other five (22 criteria), removes the last `not written yet`, and brings the documents up to date.

- AC-3: on a fixture, `Checker.Check` (and the tool, exit non-zero) names the case and the criterion when a pin is taken away; and over the real `cases.yml` every criterion of the ten has a check or a reason, none reading `not written yet`. The real pins also go through `TestReplayCasesPinned`.
- AC-5 `[tried]`: no test names it. `TestReplayCountsInREADME` in `tools/replay` holds the README's checked and dropped counts to the pins; the full `-try` output goes in `ship-notes.md`.

What to expect of the 36. These are readings of the criteria, not tried except for T-092 AC-1:

| Criterion | Expected |
|---|---|
| T-048 AC-5 | dropped: it asks for what the base already prints, so it passes on the first parent |
| T-110 AC-2 | dropped: the criterion names no output that shows the parsed limit; with `timeout: 0` the base also runs a session with no limit |
| T-112 AC-1, AC-2, AC-4 | try first: the criterion does not say where the answer file goes. Read the path from the build's own `factory brief T-1 --step judge-tests`, which has to tell the session (AC-3). If that does not find it on both builds, drop them with that reason |
| T-044 AC-4 | checked: the second half (this repository's adapter names the four paths) fails on the base; parse the YAML, any order |
| T-076 AC-2 | checked: the base also reads `unready` after three stops, so the check goes on until three unchanged stops follow the changed list and asks for `needs-owner` |
| T-092 AC-4 | checked through `factory dashboard --port 0` and HTTP |
| T-097 AC-3 | checked: the three messages differ from each other; on the base all three are the same unknown-command error |
| the rest | checked |

## Decisions to record

One decision, id from `factory next-id D` when it is written (`D-273` was free on 2026-12-30). It amends D-223 §1, §3 and §4 and names `Makefile` and `tools/process/replaycases_test.go`.

**D-NNN — a replay is scored by checks of its item's criteria, each tried on two correct builds and on the base**

Context: on 2026-12-29 the baseline and the joined arm each passed 4 of 20 own tests, though the tests judge passed every case. The failed tests assert the merge's own wording and layout, which the criteria do not ask for.

1. **A check asserts only what its criterion says** (agent's choice). An exact string only where the criterion gives it. For "says which" or "names the holder", the check looks for the fact (an id, a branch, git's reason), or that the cases differ. Where a criterion needs an interface it does not name, the check reads it from what the build prints for its user (help, usage, a brief), never from the merge's code; if that is not enough, the criterion is dropped. Rejected: a list of accepted wordings, which fails the next build that words it a new way.
2. **A check is fair when it passes on the merge and on one other correct build, and fails on the merge's first parent** (agent's choice). One that cannot is dropped with its reason, which the report prints. `-try` runs this and starts no session.
3. **The other builds are written by hand** (agent's choice). The builds of 2026-12-29 are on the owner's machine only. Each hand-written build is a patch, onto the merge by default, that changes every message, label, order and layout the criteria leave free, using the wordings T-148's table records from those builds. Its pin says `by hand` and what differs. Its limit: it varies what a user sees, not the design, and its author also wrote the check. A build from a later run can replace it, as a patch onto the parent. Rejected: waiting for the owner to commit the old diffs, which holds the item for a stronger second build but no different rule; paying for new builds, which the item rules out.
4. **The score is per criterion** (agent's choice), so a miss in AC-3 does not hide AC-1. The merge's own test files are no longer run. Counts from before do not compare: 4 of 20 is not a score of criteria. This replaces "its merge's tests for its criteria" in T-128 AC-3.
5. **The checks run in a package of their own**, `cmd/factory/replaychecks`, and are kept as `.go.txt` files, so this repository's `go test`, `gofmt` and scans never read them (agent's choice).
6. **Bug tests no result can compile leave the score** (agent's choice): BUG-034's three and BUG-036's one. The report counts them. The four that stay are reported apart from the criteria.
7. A build used to write or tune a check is no evidence about its arm.

Consequences: D-271 §2's first condition is met; its second run is the owner's to start. A new case needs its checks and its other build before it can be pinned. The checks can be read from this checkout by a replay's session, as the merged tests could (D-223).

Supersedes: D-223 §1 (its last sentence), §3 (the own files) and §4 (the own round and the count per top-level test).

## Verification

- Each stage: `make lint test-fast`; stage 1 also `go test ./tools/replay/... ./tools/process -run 'Replay|Acceptance'`.
- Stages 2 and 3, per case: `go run ./tools/replay -cases benchmarks/replay/cases.yml -out <new empty dir outside the checkout> -try -case <ID>`. Give each case its own call, a few cases at a time, so none meets the 600 s limit of one command.
- Once per check, by hand: read the criterion beside the check and ask what a correct build could print that fails it.
- Before the last commit: `-try` over all ten and `-reference` over all ten. The reference should pass every checked criterion and fail the four bug tests that stay. If `-try` over the ten in one command would pass 600 s, record the ten single runs and say so. Both outputs go in `ship-notes.md`.
- `make check` before the end. No session and no spend anywhere; do not run `make bench B=replay` itself.

## For the build session

- **The pull request will be the owner's to merge** (D-254). `Makefile:162-168` says a case is scored "with the tests that merged", and the comment of `TestReplayCasesPinned` lists what a pin is held to; both go stale and both are `checks:` paths. The decision names them. Change only those comments there.
- Stale once stage 1 lands: `benchmarks/README.md`'s replay section (what is scored, how to read `joined` by OWN and BUG, the reference's 20 of 20 and 0 of 8), `docs/architecture/scenarios/T-128.md` steps 6 and 7 and its trigger, `docs/architecture/scenarios/T-145.md` step 6, the rows of `tools/replay` and `tools/replay/replaycase` in the development view (`:36`, `:84`, `:85`; at most 600 bytes a row), the replay row of the physical view (`:49`), and the package comments of `tools/replay/main.go` and `replaycase.go`.
- `docs/gotchas.md:134` says a bug test that reads `build` on every result stays held out: rewrite that sentence. Add there: a check is a `.go.txt` file, uses only `factorytest` helpers the first parent has, and is tried with `-try`; a check that does not compile on the parent uses one the merge added.
- `docs/landscape.md:383` onwards is the dated record of the 2026-12-29 run: leave its numbers. `benchmarks/README.md` says they do not compare with the new counts and are no evidence about an arm.
- The first parent accepts an adapter key it does not know, so a check that only asks "is this accepted" passes there.
- `-try` runs commits of this repository from November and December, with their own `go.mod`. They built offline here with go 1.26.7.
- T-110's sessions ignore `SIGTERM` and sleep 300 s. On the first parent nothing ends them, so the check must kill what it started and end by its own short deadline, or `-try` takes minutes a tree and leaves processes behind.
- T-108 needs a cleanup that fails: a pre-receive hook that writes `locked` into the worktree's git directory does it on the merge. The words `worktree was kept` are the merge's own; git's reason is the fact to look for.
- The bug round keeps its old weakness: a build that adds a clashing helper to a test file its base had still makes a bug's test read `build`. AC-4 is about the held-out checks only; note it, do not fix it.
- Write down in `ship-notes.md` each criterion dropped beyond the table above, and why.

## Read first

- `docs/architecture/scenarios/T-128.md`
- `docs/architecture/scenarios/T-145.md`
- `docs/architecture/development-view.md#build-rules`
- `docs/gotchas.md#judge-evaluations-and-benchmarks`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#tests-in-toolsprocess`
- `docs/decisions/D-271.md`
- `benchmarks/README.md#replay`
