# T-050 plan: A judge can be put in observe mode, where its session runs and its verdict is written but every verdict routes as a pass, so a new or changed judge is measured before it can send work back

## Owner questions

None.

## Answers taken

- Only `tests` and `spec` can be observed; `questions` and `owner` decide rather than review, so there is no pass to fall back to (the item's Notes; D-011, D-054). Recorded as D-126 §1 (agent's choice).
- The spec judge can be observed: its `fail` routes only to `unready` and `sf-revise-item` (D-036 §5). Recorded as D-126 §2 (agent's choice).
- The outcomes report counts a judge only for items merged while the adapter at the merge commit observed it, using the verdict current at the merged head (the item's Notes). Recorded as D-126 §6 (agent's choice).
- An observed spec `owner` verdict also routes as a pass. The spec verdict reads this from the title's "every verdict routes as a pass" (`judgments/spec.md`, row 4). D-126 §3.
- A refusal of a bad `observe:` entry is a configuration error that `adapter.Parse` reports, the same as a negative `judge_rounds` (`internal/adapter/adapter.go:388`) or a bad `bookkeeping` entry. It is not a gate on work (D-001; D-019's Consequences on T-010). D-126 §1.
- Nothing here touches D-005 §3 or D-054 §2. There is no change to scope, money, irreversible actions or privacy, so no question reaches the owner.

## Facts

- `judges:` is `Adapter.Judges`, and `defaults()` sets it to `KnownJudges` when it is unset (`internal/adapter/adapter.go:63`, `:458-460`). `KnownJudges` is `questions, tests, spec, owner` (`:355`), and `Runs` is a `slices.Contains` (`:358`). So a check that an observed judge is run has to happen after `a.defaults()` in `Parse` (`:390`).
- `Parse` already refuses configuration: `judge_rounds` < 0 at `:388`, then `checkBookkeeping`, `checkChecks`, `checkReview` and `checkVerify` at `:391-402`. Every command loads the adapter through it (`Load` `:373`, `FromBase` `:511`), so a refusal makes `factory status` exit non-zero. `cmd/factory/statustest/bookkeeping_test.go:39-47` tests that path, both for `--config` and for the base's own adapter.
- The tests verdict routes in `Engine.tested` (`internal/state/state.go:1026-1066`). A current `pass` gives `Verified` (`:1053-1056`). A current `fail` gives `Refuted`, with `refutedNotes` putting the findings into `s.Notes` (`:1057-1063`), and `roundsRoute` can turn it into `needs-owner` (`:1060`). No verdict, or a stale or bad one, stays `Built` (`:1036-1052`).
- With an open pull request, `openPR` calls `tested`. It returns `Verified` only until `namesHead` finds `CoversHead`'s text in the body's `## Tests judge` section (`:1127-1145`). `coversRe` matches only `at <sha>: pass. It covers the pushed head (its code at <sha>)` (`:1093`), and `CoversHead` writes only `: pass.` (`:1083`). So an observed `fail` routed as verified would stay `verified` and re-ship forever unless the cover line also matches an observed verdict.
- The spec verdict routes in `Engine.spec` (`:1318-1363`), which `Of` calls for an unclaimed item (`:811`, usual `Ready`) and a claimed one (`:847`, usual `Claimed`). `pass` gives the usual next (`:1339-1342`). `fail` gives `Unready`, next `sf-revise-item`, with `findingNotes` putting the findings into `s.Notes` (`:1343-1354`), or `roundsRoute` (`:1351`). `owner` gives `e.owner(...)` (`:1355-1360`).
- Briefs print every `s.Notes` line as `- Note: …` (`internal/brief/brief.go:180-182`). So a finding that the state does not put into a note reaches no brief by that path.
- The `earlier` part prints every earlier tests verdict's findings (`internal/brief/earlier.go:27-80`, through `Engine.Earlier`). `steps/ship.md:12` and `steps/judge-tests.md:11` read `earlier`, and `steps/build.md:13` does not. `steps/ship.md:50-53` tells the ship, on `verified`, to read `judgments/tests.md` and carry its findings. `steps/ship.md:19` says to file its `Pre-existing` lines.
- `factory pr` builds the body at `internal/tools/pr.go:127`. `testsSection` (`:432-480`) returns `ok=false` for a current `fail` (`:476-478`), and `ok=false` sets `Draft` (`:135`), which keeps the ship under `merge: self` from merging. For a current `pass` it returns the finding lines, and `carryFindings` puts them under Not checked (`:101`, `:485-514`).
- `factory done` rewrites only the item's `status:` line, through `setStatus` (`internal/tools/done.go:31`, `internal/tools/frontmatter.go:16`), and commits `docs(<ID>): done`. The spec verdict pins the item file's blob (`Engine.current`, `state.go:1551-1558`; D-036 §3). So by the time `pr` runs after `done`, the item's blob at the head no longer matches the spec verdict. The spec verdict's own Findings say the same.
- `log --outcomes` has `outcome.Rows`, one per done item (`internal/outcome/outcome.go:187-238`), with `Merge` as the first first-parent commit where the item reads done. It reads the tests verdict at that merge, current or not (`testsPassed`, `:242-245`). `outcome.Merges` (`internal/outcome/merges.go:110-145`) takes `Head` as the merge's second parent. The report is printed by `outcomesReport` (`cmd/factory/internal/cli/cli.go:731-797`), and `--json` encodes an anonymous struct (`:703-711`). Nothing there reads the adapter at a merge commit. `Engine.Show(ref, path)` reads any blob at any commit (`state.go:684`).
- `steps.Ctx` holds `MergeBy`, `Runner` and the rest (`steps/steps.go:142-170`), filled by `brief.Ctx` (`internal/brief/brief.go:598-628`). Nothing there tells a step's text which judges are observed.
- `tools/process/architecture_test.go:119` fails `make check` when an `adapter.Adapter` yaml field is not named in a view. The logical view's adapter table is where every field is named (`docs/architecture/logical-view.md:168-189`).
- The next free decision id read here is D-126 (`bin/factory next-id D`, offline: the fetch failed).

## Stages

Each stage keeps the invariants in the logical view's "For the next milestones": a verdict enters only as a file the engine reads, no new state, and nothing stored. It uses the extension points "An adapter field" and "A verdict" (`docs/architecture/logical-view.md#extension-points-in-the-model`). No new state, step or `reads` key is added.

### Stage 1: the `observe:` field and the routing (AC-1, AC-2, AC-5, AC-6)

Changes:
- `internal/adapter/adapter.go`: add `Observe []string \`yaml:"observe"\`` and `ObservableJudges = []string{"tests", "spec"}`. Add `Adapter.Observes(judge) bool`, which is true only when the judge is in `Observe` and `Runs` it. Add `checkObserve(name)`, called in `Parse` after `defaults()`. It refuses an entry that is not in `ObservableJudges` (`observe: judge "owner" cannot be observed: only tests and spec can (D-126)`) and one `Judges` does not run (`observe: judge "spec" is not run: judges does not name it`), naming the entry. `Defaults()` leaves `Observe` nil.
- `internal/state/state.go`:
  - `tested`: when `Observes("tests")`, a current `fail` (or any current verdict, `pass` included) calls `s.judged(v)` and returns `Verified`. Its only note is `the tests judge failed the branch at <short>, observed: it routes as a pass (its findings are in <path>, carried to the pull request)`, with no finding lines and no `roundsRoute`.
  - `CoversHead`/`coversRe`: add `ObservedCoversHead(verdict, code)`, which writes `at <sha>: <verdict>, observed. It covers the pushed head (its code at <code>)`. Widen `coversRe` to `: (pass|fail|owner, observed)\.` so `namesHead` reads either. `openPR` needs no other change.
  - `spec`: when `Observes("spec")`, a current `fail` or `owner` calls `s.judged(v)` and returns `usual, ""`. Its one note is `the spec judge's verdict is <verdict>, observed: it routes as a pass (in <path>)`, with no findings, no `roundsRoute` and no `e.owner`.
- `internal/tools/pr.go`, the minimum to keep stage 1 mergeable: when `Observes("tests")`, `testsSection` treats a current verdict of any value as `ok=true`, writes `ObservedCoversHead`, and returns no findings. That way the pull request is not drafted for an observed `fail`, and `namesHead` moves it on to `shipped`. The `## Observed judge` section is stage 2.
- Docs, in the same commit: the logical view's adapter table gets an `observe` row; the extension-point row "A verdict" says an observed judge routes as a pass; the process view's Judges row gets one sentence; design.md's Judges section gets one sentence; `examples/studiolo.factory.yml` gets a commented `# observe: [spec]` line; a new scenario file is added, `docs/architecture/scenarios/T-050.md`. Write `docs/decisions/D-126.md` (proposed) from the draft below.

Tests, and how they reach the system:
- AC-5: `cmd/factory/statustest/observe_test.go` `TestObserveRefused` runs the built binary's `--offline status`. It does this once with `--config` naming `observe: [owner]`, `observe: [questions]` and `observe: [nope]`, then with `judges: [tests]` + `observe: [spec]`, and once with the base's own adapter carrying `observe: [owner]` (the `bookkeeping_test.go:39` pattern). Each run must exit non-zero and stderr must name the entry. `observe: [tests]` must exit 0. There is also a unit case in `internal/adapter/adapter_test.go` `TestObserve`.
- AC-1: `internal/state/state_test.go` `TestObservedTestsJudge` uses `builtRepo` and `r.parsed("observe: [tests]\n")` through `Engine.Of`. With no verdict the item is `built`/`sf-judge-tests`. A current `pass` and a current `fail` are each `verified`/`sf-ship`. The fail's findings text is in no note. A fail at `judge_rounds` rounds is still `verified`. With an open pull request (the fake `LookupPR` the state tests use), a body that `pr` wrote with `ObservedCoversHead` reads `shipped`.
- AC-2: `internal/state/spec_test.go` `TestObservedSpecJudge`, on `specRepo` with `observe: [spec]`. A current `fail` on the base reads `ready`/`sf-plan` for T-7 and `ready`/`sf-build` for BUG-7. On a claim branch it reads `claimed`/`sf-plan`, and so does a current `owner`. The findings text is in no note. `internal/brief/spec_test.go` `TestObservedSpecFindingsInNoBrief` renders `brief.Build` for the state's next step and for `--step revise-item` by name, and checks that the finding text is in neither.
- AC-6: `internal/state/state_test.go` `TestNoObserveUnchanged` puts the same fixtures (tests `fail`, spec `fail` and `owner`) under an adapter with no `observe:` and under `observe: []`. Both read `refuted`/`sf-build`, `unready`/`sf-revise-item` and `needs-owner`, as today's `TestTestsJudge` and `TestSpecJudge` expect, with the findings in the notes.

Leaves alone: the `earlier` part, `steps/ship.md`, the pr body's new section, and `log --outcomes`.

### Stage 2: where an observed verdict's findings go (AC-3)

Changes:
- `internal/state`: add `Engine.SpecCurrent(ref, id) bool`. A spec verdict's sha holds when it is a prefix of the item file's blob at `ref`, or at the latest first-parent commit of `ref` whose item file does not read `status: done` (`git rev-list --first-parent <ref> -- <item>`, walked back from the head). Stage 3 reuses it.
- `internal/tools/pr.go`: add `observedSection(env, head, code)`, which writes one `## Observed judge: <judge>` section per observed judge, `tests` then `spec`, between `## Tests judge` and `## Not checked`. Each section holds the verdict path, `verdict`, `sha`, whether it is current (tests: `OwnWorkUnchangedSince`; spec: `SpecCurrent`), the line `observed: this verdict routed as a pass (D-126)`, and every finding line as written (`Verdict.Findings`), or `No findings listed.`. A missing verdict is one line saying so. The text has no sha of the head and no date, so `shipped.md` stays the same across runs (D-024 §2). Under observe, `carryFindings` gets no tests findings.
- `steps/ship.md` and `steps/steps.go`: add `Observed func(string) bool` to `steps.Ctx`, filled from `Adapter.Observes` in `brief.Ctx`. The skill renders it false. Wrap step 2's "carry its findings" sentence, and the `Pre-existing` filing, in `{{if not (.Observed "tests")}}`, with an else line: the tests judge is observed here, so its findings go into the pull request through `factory pr` and are neither fixed nor filed. Then `go test ./steps -update` and `make skills`.
- `internal/brief/earlier.go`: when `Observes("tests")`, each round prints only its heading line and `findings not carried: the tests judge is observed (D-126)`. The `judge-tests` brief keeps the full rounds, since the judge reads its own history to measure itself. So `earlier` takes the step name, or a `withFindings` flag that the caller sets from `st.Name != "judge-tests"`.
- Docs: scenario `T-050.md` gets the pr steps; the logical view's "A verdict" row covers the observed section; the gotcha on the spec verdict pinning a blob gets one line on `SpecCurrent`.

Tests, and how they reach the system:
- AC-3: `cmd/factory/prtest/observe_test.go` `TestObservedJudgeInPullRequest` runs the binary's `pr` on a fixture with `observe: [tests, spec]`, a current tests `fail` with an `Important` and a `Nit` line, and a spec `fail` committed before `factory done`. The body has `## Observed judge: tests` and `## Observed judge: spec`, each with its verdict and every finding. Not checked lacks the findings. The pull request is not a draft for the tests judge. `## Tests judge` holds the observed cover line. A spec verdict taken after the claim and before `done` reads current.
- AC-3, the brief half: `cmd/factory/statustest/observe_test.go` `TestObservedFindingsInNoBuildBrief` runs the binary's `brief`. On a `commented` item (an open pull request with an unanswered thread, next `sf-build`) and on the `verified` item's `sf-ship` brief, under observed tests with a current `fail`, neither brief holds a finding's text. The `judge-tests` brief (`--step judge-tests`) still does, in its earlier rounds.

Leaves alone: routing (stage 1) and `log --outcomes`.

### Stage 3: the outcomes comparison (AC-4)

Changes:
- `internal/outcome/observed.go`: add `Observed{Judge string; Failed, FailedReworked, Passed, PassedReworked int}` and `ObservedRows(e, rows) ([]Observed, error)`. For each `Row`, it reads `.claude/factory.yml` at `r.Merge` (`e.Show`) and parses it with `adapter.Parse`. An adapter that is missing or does not parse counts that row for no judge. For each judge the parsed adapter `Observes`, it takes the head (the merge's second parent, else the merge) and reads the verdict at `r.Merge`. The tests verdict counts when it is current at the head (`OwnWorkUnchangedSince(sha, head)`), the spec verdict when `SpecCurrent(head, id)` holds. A `pass` adds to Passed, a `fail` to Failed, each adding to its Reworked count when `len(r.Reworked) > 0`. Any other value (spec `owner`), or a verdict that is not current, is not counted. Judges come out in `ObservableJudges` order, and only those observed at some merge are listed.
- `cmd/factory/internal/cli/cli.go`: `outcomesReport` prints, after the VERIFIED lines, a blank line and one line per judge, `observed <judge>: failed <n> (<k> reworked), passed <n> (<k> reworked)`. `--json` adds `observed: [{judge, failed, failed_reworked, passed, passed_reworked}]`, `[]` for none. `factory retro`'s prompt takes the same text from `outcomesReport`.
- Docs: scenario 18 (`docs/architecture/scenarios/18.md`) gets a step and the test name; the logical view's Known limits gets the line on which verdict counts.

Tests, and how they reach the system:
- AC-4: `cmd/factory/mergetest/outcomes_test.go` `TestOutcomesObserved` runs the binary's `--offline log --outcomes` and `--json`. The base fixture merges four items under an adapter with `observe: [tests]`: a fail reworked, a fail clean, a pass reworked, a pass whose verdict went stale before the merge (not counted). A fifth item, failed by its verdict, merges after a commit that drops `observe:` and is not counted. It expects `observed tests: failed 2 (1 reworked), passed 1 (1 reworked)`. A spec case under `observe: [spec]`, with a fail committed before `done`, counts once.

Leaves alone: the `ITEM … TESTS` table, `Sum`, and the VERIFIED block (T-049).

## Decisions to record

### D-126 — A judge can be observed: `observe: [tests, spec]` writes its verdict, routes it as a pass, and reports it in the pull request and the outcomes

- **Date**: the build's date. **status**: proposed. Origin: T-050's item and plan. Every point is the agent's choice.
- **Context**: D-019 §5 has judges measured before more are added, and D-038 measured the spec judge on a benchmark only. A new judge, or a changed rubric (T-045, T-047), routes work from its first verdict. The Claude Code team starts a gate in observe mode before enforcing it (landscape, fourth read).
- **Decision**:
  1. The adapter gains `observe:`, a list of judge names, nil by default. Only `tests` and `spec` can be listed, because `questions` and `owner` decide rather than review and have no pass to fall back to (D-011, D-054). An entry must also be a judge `judges:` runs. `adapter.Parse` refuses any other entry and names it. That is a configuration error like a negative `judge_rounds`, not a check on work (D-001).
  2. The spec judge can be observed, since its `fail` routes only to `unready` and `sf-revise-item` (D-036 §5).
  3. An observed judge's current verdict, whatever its value (`pass`, `fail`, and a spec `owner`), routes as a `pass`: tests to `verified`, spec to the usual next. No verdict, or a stale or bad one, still owes the judge, as today. An observed `fail` does not count toward `judge_rounds` and never reaches `needs-owner`.
  4. An observed verdict's findings go into no state note and no brief but the judge's own (its `## Earlier rounds`). `factory pr` prints them under `## Observed judge: <judge>`, and a pull request is not drafted for an observed verdict. Its `## Tests judge` section names the observed verdict with a cover line `at <sha>: <verdict>, observed. It covers the pushed head (…)`, which `namesHead` reads as it reads a pass's.
  5. A spec verdict holds at a branch's head when its sha is the item file's blob there, or at the last first-parent commit where the item does not read `status: done` (`Engine.SpecCurrent`). That way the ship's `done` edit does not make it stale for the pull request or for the outcomes.
  6. `log --outcomes` counts a judge for a merged item only when the adapter at that item's merge commit observed it, using the verdict current at the merged head. It reports failed and passed, each with how many were reworked. Other values, and non-current verdicts, are not counted. An adapter at the merge that does not parse counts for no judge.
- **Consequences**: an observed judge still costs its session. A repository leaves observe mode by editing the adapter; no rule says when (the item's Out). Observed `fail` rounds stay in the verdict's history, so a judge moved from observed to enforced may count them as earlier rounds toward `judge_rounds`. That is a known limit, recorded in the logical view. The owner judge cannot be observed.
- **Supersedes**: nothing. It refines D-005 §5 ("a fail routes the item back") for observed judges.

## Verification

- Stage 1: `go test -count=1 ./internal/adapter ./internal/state ./internal/brief ./internal/tools` and `go test -count=1 ./cmd/factory/statustest -run 'TestObserve'`. Then `make check`. By hand: `bin/factory --offline --config <tmp with observe: [owner]> status` exits 1 naming `owner`. Also `go test ./tools/process` passes: the `observe` field is named in the logical view.
- Stage 2: `go test -count=1 ./steps ./internal/brief ./internal/tools` and `go test -count=1 ./cmd/factory/prtest ./cmd/factory/statustest -run 'Observed'`. Run `go test ./steps -update` and `make skills`, and check that `skills/sf-ship/SKILL.md` drifts only by the conditional's false branch. Then `make check`.
- Stage 3: `go test -count=1 ./internal/outcome ./cmd/factory/mergetest -run 'Outcomes'`. Then `make check`. By hand, `bin/factory --offline log --outcomes` on this repository prints no `observed` line, because no adapter here has observed a judge yet.
- Every stage: `bin/factory state T-050` reads what the stage expects, and `make roadmap` lists T-050.

## For the build session

- **Re-check the decision id.** D-126 was read offline (`next-id`'s fetch failed in the plan session). Run `make next-id P=D` online before writing the file, and rename it in this plan's references if it moved.
- **The cover line is load-bearing.** `namesHead` (`state.go:1101`) reads only `coversRe`. If `pr`'s observed text and `coversRe` drift, an observed open pull request stays `verified` and the ship re-runs forever. Write both from one function, as `CoversHead` is (T-023).
- **`checkObserve` must run after `defaults()`.** If it runs before, `Judges` is still nil when `judges:` is unset, and every entry reads as "not run".
- **A brief test must look for the finding's text, not the word "finding"**, because the observed note names the verdict's path on purpose.
- **`earlier` is shared by ship and judge-tests** (`steps/ship.md:12`, `steps/judge-tests.md:11`). Only the ship drops the findings.
- **`setStatus` touches only the `status:` line** (`internal/tools/frontmatter.go:16`). `SpecCurrent`'s walk back relies on `done` being its own commit (`docs(<ID>): done`). A ship that hand-edits the item alongside `done` makes the spec verdict read not current. Say so in the gotcha.
- **Gotchas to add** (`docs/gotchas.md`, "The engine reads git, not your checkout"): an observed judge's `fail` reads `verified`/usual next, with its findings only in the pull request; observed rounds still sit in the verdict history and count once the judge is enforced; the outcomes count reads the adapter at each merge commit, so an `observe:` added on a branch counts from that branch's own merge on.
- **Stale doc**: `docs/design.md`'s Judges section says "A judge never stops the line … a `fail` routes the item back" with no exception. Add the observed one in stage 1.
- The `statustest`, `prtest` and `mergetest` packages are the slow command tests (about a minute each, D-105). Use `-run` while working.

## Read first

- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#extension-points-in-the-model`
- `docs/architecture/logical-view.md#known-limits`
- `docs/architecture/process-view.md#where-new-runtime-pieces-plug-in`
- `docs/architecture/scenarios/18.md`
- `docs/architecture/scenarios/T-055.md`
- `docs/architecture/scenarios/T-047.md`
- `docs/design.md#judges-d-005`
- `docs/decisions/D-036.md`
- `docs/decisions/D-125.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
