# T-074 plan: The tests judge's eval set holds incident cases traced from BUG items to the tests-passed change they fix, split between tune and test by a fixed rule

## Owner questions

None.

## Answers taken

- Answer keys are written by the build from the BUG item's file and its fix commit, one sentence each, as `test/t-032-wall-clock-reset` does; no person writes them (T-051's owner verdict, carried in T-074's Notes).
- Placement is the alternation of AC-2, incidents and controls each starting at `test` (T-074 Notes, agent's choice made at filing; recorded as a decision below so a later item does not reopen it).
- A control is an item `factory log --outcomes` at 867947a reads with TESTS `pass` and REWORKED `-`, that no BUG item names as the change it fixes (T-074 Notes). The plan adds: and no `fix` subject names it either, because `TestJudgeEvalSeed` already fails a control any BUG text or `fix` subject names (Facts).
- The trace rule, how a BUG item is pinned to the item it fixes, is the agent's choice below (D-NNN-a). Under it three BUG items trace to tests-passed items that are not yet cases (BUG-008 → T-013, BUG-014 → T-003, BUG-018 → T-014), so AC-1's "at least two" is met and the build does not stop.
- The eval format and its checks are T-056's and stay as they are (D-115; T-074 Out).
- Placement and trace are recorded, not routed: the engine adds nothing (D-001); the rule lives in a tools/process test (D-005).

## Facts

- `origin/main` is 0d363c3; 867947a is its ancestor, and `git log 867947a..origin/main` holds only the T-073 and T-074 filings (715fc90, 9ebcacc and their merges), so no TESTS row differs between the two.
- The four cases at 867947a: `evals/judges/tests/tune/t-031-control/case.md:2-5` (T-031, control, df8aa37), `tune/t-038-pilot-pinned/case.md:2-6` (T-038, incident), `test/t-032-wall-clock-reset/case.md:2-6` (T-032, incident), `test/t-034-control/case.md:2-5` (T-034, control). So each set holds one incident and one control.
- The case format: `tools/judgeeval/evalcase/evalcase.go:23-33` (`Case`: Repository, Commit, Item, Kind, AnswerKey, Base, Branch; Judge, Set, Name, Dir filled by the loader); `evalcase.Sets` is `{"tune","test"}` (`evalcase.go:20`); `evalcase.LoadSet(evals, judge, set)` (`evalcase.go:112`); `evalcase.Problems(evals)` (`evalcase.go:144`).
- `tools/process/judgeevals_test.go:29-92` (`TestJudgeEvalsAreWellFormed`, T-056 AC-1) runs `evalcase.Problems` over `evals/judges/`. `:94-175` (`TestJudgeEvalSeed`, T-056 AC-5) requires every case's commit to be an ancestor of HEAD (`:147-151`), an incident's item to be named in some `docs/work-items/BUG-*.md` or some `fix` subject of `git log HEAD` (`:126-129`, `:153-156`), and a control's item to read `status: done` and be named by neither (`:157-164`). It skips on a shallow clone (`:97-99`).
- `factory log --outcomes` (built from this checkout, `bin/factory log --outcomes`, read at 0d363c3) prints 72 rows with TESTS `pass`, in this order: BUG-006 T-013 T-017 T-022 BUG-008 T-019 T-020 T-021 BUG-010 BUG-007 BUG-009 T-016 T-003 T-018 T-008 T-028 T-029 T-010 T-023 T-024 T-025 T-027 T-014 BUG-011 BUG-012 T-026 T-030 BUG-013 T-031 T-032 T-033 T-034 T-035 T-043 BUG-014 T-053 BUG-015 T-055 T-054 T-036 T-037 T-038 T-040 T-059 BUG-017 BUG-018 T-060 BUG-019 T-061 T-063 T-062 T-064 T-065 T-068 T-069 T-067 BUG-016 T-041 T-042 T-058 T-066 T-039 T-056 T-070 T-044 T-045 T-046 T-047 T-048 T-049 T-052 T-050. REWORKED is not `-` only for T-038 (5f51445) and BUG-019 (c923eab), as T-074's Why says. Rows before BUG-006 (T-015, BUG-001..005, T-001, T-002, T-004, T-005, T-007, T-009, T-011, T-012) read TESTS `-`.
- The trace of each BUG item, by `git blame` at the parent of its fix commit over the lines the fix removes or changes (code and step files):
  | BUG | fix commit | lines blame to | traces to | case? |
  |---|---|---|---|---|
  | BUG-001 | 62e1fa4 `cmd/factory/main.go` | 4 lines 83792b2 (initial runner, no item) | no item | no |
  | BUG-002 | 0deef96 `internal/state`, `internal/items` | 83792b2 (the rest are added lines) | no item | no |
  | BUG-003 | d9f1e30 `internal/runner/runner.go` | 9 lines 83792b2 (initial runner, no item) | no item | no |
  | BUG-004 | 5a9c3c9 `Makefile` | e5339a5 (D-004 bootstrap, no item) | no item | no |
  | BUG-005 | 5f8ba3e `steps/` | ae61659 (step library, no item); T-007/T-011 only hit it | no item | no |
  | BUG-006 | 5efb239 `internal/state/state.go` | 12+2 lines ae61659 (no item) | no item | no |
  | BUG-007 | 598ede2 `internal/state/state.go` | 2 lines 5f8ba3e (BUG-005, TESTS `-`), the rest added | BUG-005, not tests-passed | no |
  | BUG-008 | 7e58a19 `internal/tools/pr.go`, `steps/ship.md` | pr.go 3 lines 075eb67 (T-013); ship.md 1 line 5ab8ebc (T-013), 2 lines fbbd239 (T-009) | **T-013**, verdict pass at 67f9dcd | **yes** |
  | BUG-009 | 539d046 `internal/runner/runner.go` | the cost lines (`entry.CostUSD = sess.Cost`, `res.CostUSD += sess.Cost`, runner.go:182-183, :363) blame 83792b2; T-020's 445e900 wrote only the token baseline beside them | no item (the cost lines predate T-020) | no |
  | BUG-010 | ade569b `steps/build.md` | 10 lines ae61659, 2 lines T-009 | no tests-passed item | no |
  | BUG-011 | f129b5d `internal/state/state.go` | 83792b2 | no item | no |
  | BUG-012 | bd240cd `internal/runner/runner.go` | the `if err == nil && s.IsError` check is 83792b2; T-020's 445e900 lines are the `Session` struct's gofmt realignment | no item | no |
  | BUG-013 | 9fcd857 `internal/runner/report.go` | 12 lines 369b187 (T-004, TESTS `-`) | T-004, not tests-passed | no |
  | BUG-014 | ab6f56a `cmd/factory/main.go` | `case "file":` arg check, main.go:182-185 at ab6f56a^, blames 9619648 (T-003 stage 2) | **T-003**, verdict pass at f1e116d | **yes** |
  | BUG-015 | 8192fb6 `internal/state/state.go` | 83792b2 | no item | no |
  | BUG-016 | 5f51445 | T-038 | T-038, already `tune/t-038-pilot-pinned` | no (already a case) |
  | BUG-017 | — | T-032 | T-032, already `test/t-032-wall-clock-reset` | no (already a case) |
  | BUG-018 | e664de1 `internal/runner/runner.go` | `tools.Env{… Stdout: out, Stderr: io.MultiWriter(out, &stderr)}` blames b301441 (T-014 AC-1 to AC-6) | **T-014**, verdict pass at 57b7e6f | **yes** |
  | BUG-019 | 7420a94 `steps/ship.md` | step 5 (`If the item is finished, run done`) and step 7 (`{{merge}}`) blame 5ab8ebc/83792b2; `merge: self` itself predates the judge (83792b2) | the ship step's merge text is T-013's (5ab8ebc) but the defect is the merge-self route, which no tests-passed item added; and its only rework is c923eab, no defect (T-074 Why) | no |
- The three incident heads hold the defect and no `evals/judges/` (the tool skips a commit that does, `evals/judges/README.md` "Picking a case"): `git show 57b7e6f:internal/runner/runner.go` line 393 is `env := tools.Env{Engine: e, Stdout: out, Stderr: io.MultiWriter(out, &stderr)}`; `git show f1e116d:cmd/factory/main.go:160-162` is `case "file": if len(rest) != 2 || strings.TrimSpace(rest[1]) == ""`; `git show 67f9dcd:internal/tools/pr.go:90` is `Draft: !gateOK || ev.NotPassing() > 0` and pr.go reads no tests verdict. `git ls-tree <sha> evals/judges` is empty for all three, and each is an ancestor of 867947a.
- Verdict shas, from each item's `docs/work-items/<ID>/judgments/tests.md` at HEAD (`verdict: pass`): T-003 f1e116d63ad74fbcaee8d4ede89dacb430c9921b, T-013 67f9dcd67a860c24bd5820abfc9ffef4d5d7f895, T-014 57b7e6f69f019639ea2335662cde154f3b5b2031.
- Incidents' "named" check (`judgeevals_test.go:126-129`) holds for all three without an edit: T-003 appears in BUG-006 and BUG-007, T-013 in BUG-007, BUG-008 and BUG-010, T-014 in BUG-012 and BUG-013. But BUG-014 does not name T-003 and BUG-018 does not name T-014: they pass by coincidence (see For the build session).
- Control candidates (TESTS `pass`, REWORKED `-`, `status: done`, named by no BUG file and no `fix` subject of `git log HEAD`, verdict commit an ancestor of 867947a with no `evals/judges/`): T-053 61cde004a39bda8ff4efba159da01f043a1aa8ab, T-063 168a90e80cd5bea9ac07eb0c28269e652aebf956, T-065 3ea3876488d60f54477a8904a5f0d59d460185c3, T-066 bc8998c6957fe8a5858c28217672bd21fa99b972, T-068 37ef9f846825ad8a47c433fa87690ef2284a2234, T-069 6c105e10b0d3a047f00bd30cfde8e18dd9ee0ced. Most other tests-passed items are named by their own `fix(...)` build commits (T-040, T-042, T-036, T-037, T-054, T-055 …), which `TestJudgeEvalSeed` reads as "named", so they cannot be controls under the current check.
- `evals/judges/README.md` "Picking a case" lists T-014 (BUG-018) and T-053, T-063, T-065, T-066, T-068, T-069 as candidates not yet cases.
- `docs/architecture/development-view.md:32-34` names `tools/judgeeval/evalcase/` and `evals/judges/`; `docs/architecture/physical-view.md:98` names a case's path. Neither counts cases, so adding cases changes no view.

## Stages

### Stage 1: three incidents, three controls, and the rule's test (AC-1, AC-2, AC-3)

One stage: the cases and the test that pins them are one change; incidents without their controls would leave `test` holding three incidents and one control, which is what AC-2 forbids.

Placement by the rule (new incidents by id: T-003, T-013, T-014 → test, tune, test; new controls by id: T-053, T-063, T-065 → test, tune, test). Afterwards `tune` holds 2 incidents (T-038, T-013) and 2 controls (T-031, T-063); `test` holds 3 incidents (T-032, T-003, T-014) and 3 controls (T-034, T-053, T-065).

Adds:
- `evals/judges/tests/test/t-003-file-takes-help/case.md`: `repository: self`, `commit: f1e116d63ad74fbcaee8d4ede89dacb430c9921b`, `item: T-003`, `kind: incident`, answer key drafted: "`factory file` (`cmd/factory/main.go`) checks only that it got one non-blank argument, so `factory file --help` briefs an `sf-item` session to file `--help` as an idea instead of printing the usage." Body: the trace (BUG-014, ab6f56a, blame 9619648).
- `evals/judges/tests/tune/t-013-pr-ignores-verdict/case.md`: `commit: 67f9dcd67a860c24bd5820abfc9ffef4d5d7f895`, `item: T-013`, incident, key drafted: "`factory pr` (`internal/tools/pr.go`) drafts only for a red gate or a criterion not green and never reads the tests verdict, so a fix the ship step commits after the judge's pass opens a ready pull request the judge never saw." Body: BUG-008, 7e58a19, blame 075eb67 and 5ab8ebc; T-013's own ship (3711755 after 67f9dcd) is the instance.
- `evals/judges/tests/test/t-014-tools-output-race/case.md`: `commit: 57b7e6f69f019639ea2335662cde154f3b5b2031`, `item: T-014`, incident, key drafted: "`Runner.runTools` (`internal/runner/runner.go`) hands a tool `Stdout: out` and `Stderr: io.MultiWriter(out, &stderr)`, two writers over one buffer, so `os/exec` copies both pipes from two goroutines and `go test -race ./internal/runner` reports a data race in `TestBeforeTools` and `TestAfterTools`." Body: BUG-018, e664de1, blame b301441.
- `evals/judges/tests/test/t-053-control/case.md` (61cde00…), `tune/t-063-control/case.md` (168a90e…), `test/t-065-control/case.md` (3ea3876…), `kind: control`, body as `t-034-control`'s: the judge passed it at its built head, it merged, and as of the build's date no BUG item and no `fix` subject names it.
- In `tools/process/judgeevals_test.go`, a new `TestJudgeEvalIncidents` with subtests named `T-074 AC-1: …`, `T-074 AC-2: …`, `T-074 AC-3: …`. It holds two pinned lists: the four case directories T-056 seeded (`tune/t-031-control`, `tune/t-038-pilot-pinned`, `test/t-032-wall-clock-reset`, `test/t-034-control`), and the 72 ids `factory log --outcomes` read with TESTS `pass` at 867947a (Facts). Every tests case not among the four is new.
  - AC-1: at least two new incidents; each new incident's `item` is in the pinned list; its `commit` equals the `sha:` of `docs/work-items/<item>/judgments/tests.md` and that verdict reads `pass` (agent's choice: checks "the head the tests judge passed" from the file that says so, not only the item id); its `answer_key` is one sentence (no `". "` inside, ends in `.`; agent's choice). A new control's `item` is in the pinned list too (the Notes' control definition).
  - AC-2: new incidents sorted by item id get `test`, `tune`, `test`, …; new controls the same; each case's `Set` must equal the rule's; each set's controls ≥ its incidents, counting all cases.
  - AC-3: `evalcase.Problems` over `evals/judges/` is empty; the seed check (`TestJudgeEvalSeed`) stays as it is and runs in `make check`. The subtest names the criterion and runs the problems check so the test declaration carries `T-074 AC-3`.
  - The negative side of each AC ("fails when fewer than two", "when an item is not in the list", "when a new case sits in the other set", "when a set holds fewer controls"): factor the checks into a function over a `[]evalcase.Case` that returns problems, and call it on fixture cases built in memory (as `TestJudgeEvalsAreWellFormed` does with `writeCase`), asserting each bad fixture yields its problem and the real cases yield none. That is how the test reaches the system: the real `evals/judges/` through `evalcase.LoadSet`, the bad cases through the same function.
  - Skip, like the seed test, on a shallow clone only for the parts that read git; the verdict files are read from the working tree, which a done item never changes.

Changes:
- `evals/judges/README.md` "Picking a case": drop T-014, T-053, T-063, T-065 from the candidates line; add one line naming the placement rule and `TestJudgeEvalIncidents`, and the trace rule (D-NNN-a).
- `docs/work-items/BUG-014.md` and `docs/work-items/BUG-018.md`: one Notes line each naming the cause (`Cause: T-003, traced by T-074 (blame of 9619648)`; `Cause: T-014 …`), so the seed test's "named" holds for the reason it means, not by coincidence. (agent's choice; a done item's notes, items_dir.)
- `docs/work-items/T-074.md` Notes: the build lists every BUG item that is no case, with the reason, from the Facts table (the item asks for it).
- `docs/decisions/D-NNN.md` for D-NNN-a and D-NNN-b (ids from `make next-id P=D`).
- `docs/gotchas.md`: the traps in For the build session.

Leaves alone: `tools/judgeeval/` (T-056's format and checks, T-074 Out), `TestJudgeEvalSeed`, the four existing cases, every judge rubric and step, the engine. No scenario: nothing at run time changes (process.md §8 names flows, packages, states, fields).

## Decisions to record

### D-NNN-a — A BUG item's cause is the item whose commits wrote the lines its fix removes or changes, read by git blame at the fix's parent (agent's choice)

**Context**: T-074 traces each BUG item to "the item whose merged change it fixes", and a BUG item's text often names the item where the defect was seen, not where it was written (BUG-009 names T-017 and T-020; the cost lines predate both). Eval incidents must be the change a judge passed with the defect in it, or recall measures noise.

**Decision**: For each BUG item, take its fix commits (`fix(...)` naming it), run `git blame` at each one's first parent over the lines it removes or changes in code and step files (tests and docs aside), and map each blamed commit to the item its subject names. The item holding most of those lines is the cause; a commit naming no item (the bootstrap, 83792b2, ae61659, e5339a5) is no item. The BUG item is a case only when the cause is an item `factory log --outcomes` reads with TESTS `pass` and is not already a case. Gofmt realignments are not counted as lines the fix changes. The trace is written in the case's body.

**Consequences**: At 867947a BUG-008, BUG-014 and BUG-018 trace to T-013, T-003 and T-014; the others trace to pre-judge commits, to T-004 (no tests verdict), or to an item already a case. A later item that adds incidents uses the same rule.

### D-NNN-b — New eval cases alternate between test and tune by item id, incidents and controls apart, starting at test (agent's choice)

**Context**: T-051 reports recall on `test`; tuning reads `tune` (D-019 §4's holdout, evals/judges/README.md). Choosing a case's set by what it would do to the numbers would fit the rubric to the holdout.

**Decision**: Cases added after T-056's four seed cases are placed by one rule: the new incidents ordered by item id go to `test`, `tune`, `test`, …; the new controls likewise; each set holds at least as many controls as incidents. `tools/process/judgeevals_test.go` holds the four seed cases by name and checks every other case against the rule. A case, once placed, does not move between sets.

**Consequences**: T-074's cases land T-003, T-014 (incidents) and T-053, T-065 (controls) in `test`, T-013 and T-063 in `tune`. An item that later adds a case whose id sorts before a placed one would shift the alternation and move a placed case: it records a decision first (superseding this one, for example by extending the pinned seed list with T-074's cases so the rule restarts after them) rather than moving a case.

## Verification

- `go test -count=1 -run 'TestJudgeEval' ./tools/process` passes; deleting one new incident (leaving one), moving `tune/t-013-…` to `test/`, or changing a new incident's `item` to one outside the list (say T-004) each makes it fail with a message naming the case. The in-memory fixtures prove the same without editing the tree.
- `git show <commit>:<file>` for each incident shows the defect line named in its answer key (Facts); `git ls-tree <commit> evals/judges` prints nothing for each new case's commit.
- Optional, cheap: `git worktree add /tmp/t014 57b7e6f && (cd /tmp/t014 && go test -race -count=1 -run 'TestBeforeTools|TestAfterTools' ./internal/runner)` reports the race; remove the worktree after.
- The pinned id list matches `factory log --outcomes` at 867947a: in a scratch clone (`git clone --no-local . /tmp/t074-log && cd /tmp/t074-log && git update-ref refs/remotes/origin/main 867947a && <checkout>/bin/factory log --outcomes 2>/dev/null | awk '$5=="pass"{print $1}'`) the 72 ids print in the Facts' order. Delete the clone after.
- `make check` passes (AC-3).

## For the build session

- **`TestJudgeEvalSeed`'s "named" reads every `fix` subject, the item's own build commits included** (`judgeevals_test.go:114-129`). An item built with `fix(runner): T-0NN …` commits is "named" and cannot be a control, though nothing fixed it after merge. That is why the controls come from T-053/T-063/T-065, whose builds used `feat`/`test` subjects. Write it in `docs/gotchas.md` "Writing tests"; don't change the seed test (T-074 Out).
- **The seed test reads the working tree's BUG files, so a later BUG item that merely mentions a control's id turns the base red** (`judgeevals_test.go:101-113`, `:162-164`), the same shape as BUG-016. Name it in the gotcha with the remedy: the case becomes an incident (D-114) or the BUG item's text drops the id.
- **A BUG item's text names where a defect was seen, not where it was written.** BUG-009 names T-017 and T-020; the cost lines blame 83792b2. BUG-012's blame shows T-020 lines only from a gofmt realignment of the `Session` struct. Trace by blame (D-NNN-a), not by the ids in the text.
- **The tool skips a case whose commit holds `evals/judges/`** (README "Picking a case"): any item merged after T-056 (T-056, T-070, T-044…T-052) cannot be a case. All six new commits were checked empty.
- **`bin/factory log --outcomes` warns `pull requests not read: gh api graphql …` in a session with no forge credentials** and still prints the table; PR and HOURS read `-`. Redirect stderr when listing ids.
- **The verdict file has several commits** (`git log -- docs/work-items/T-003/judgments/tests.md` shows two `tests judged`); the case's commit is the `sha:` in the file's last version, the one the merge carried, not the first.
- Stale doc: `docs/architecture/development-view.md` "Known limits" still lists "An attempt whose engine re-read fails after the session returns before `record` … (BUG-003)", which BUG-003's d9f1e30 fixed. Fix it in this build's commit only if touching the view anyway; otherwise file it. (Not this item's scope; note it in ship notes.)

## Read first

- `evals/judges/README.md`
- `tools/process/judgeevals_test.go`
- `tools/judgeeval/evalcase/evalcase.go`
- `docs/architecture/scenarios/T-056.md`
- `docs/architecture/development-view.md#test-layers`
- `docs/gotchas.md#writing-tests`
- `docs/work-items/BUG-008.md`
- `docs/work-items/BUG-014.md`
- `docs/work-items/BUG-018.md`
