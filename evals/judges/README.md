# Judge eval cases (T-056)

A judge is measured against past incidents and clean merges. Each case is one directory:

```
evals/judges/<judge>/<set>/<case>/case.md
```

- `<judge>` is one of the four judges: `spec`, `questions`, `tests`, `owner`; or `build`, whose cases have their own format (below, T-071). `arms/` holds the arms (below).
- `<set>` is `tune` or `test`. A case name appears in one set only, for a judge.
- `case.md`'s frontmatter:
  - `repository`: `self` (this repository) or a git URL or path.
  - `commit`: the 40-hex commit the judge judges: for the tests judge, the built branch's head before the fix; for the spec judge, the commit holding the item file before its revision.
  - `item`: the item's id, or `D-NNN` for the owner judge on a decision.
  - `kind`: `incident` (a later `fix` commit or `BUG-` item names this item as the cause) or `control` (merged, and nothing names it since).
  - `answer_key`: incidents only, one sentence, written fresh: the defect a judge should have named.
  - optional `base` (the base's commit; default the commit's merge-base with the source's default branch) and `branch` (default `eval/<ID>`).
- The body is free text: why the case, where the defect is, what names it as the cause.

`make check` fails, naming the directory, on a missing or bad field, an unknown judge or set, or one case name in both sets (`tools/process/judgeevals_test.go`).

## The sets are kept apart

A session that edits a judge's rubric reads `tune` cases and `tune` reports only, never `evals/judges/*/test/`. `test` is run once a rubric change is ready, to report a number the edit was not fitted to, as the benchmark's holdout is kept from the sessions it measures (D-019 §4). The engine enforces none of this (D-001); `make judge-eval` opens only the set it is asked for.

## Picking a case

An incident is a merged item that a later `fix` commit or `BUG-` item names as its cause (`factory log --outcomes`, or the `BUG-` item's text). A control is a merged item with no such fix since. A case whose commit's tree already holds `evals/judges/` is skipped by the tool, since its judge could read the answer keys.

An incident's cause is traced by `git blame` at its fix's parent over the lines the fix changes, not by the ids a `BUG-` item's text names (D-127); the trace goes in the case's body.

The tests judge's cases beyond T-056's four seed cases are placed by one rule (D-128): new incidents ordered by item id go to `test`, `tune`, `test`, …, new controls the same, and each set holds at least as many controls as incidents. T-074's six cases were placed so, each item one `factory log --outcomes` read with TESTS `pass` at 867947a.

Cases added after them continue that alternation from where each kind left off (D-212): the added incidents, ordered by item id, take the next place after T-074's last incident, the added controls after its last control, and no placed case moves, whatever its id. An added case's item is one `factory log --outcomes` read with TESTS `pass` at 4e0b30f8; an added incident's body holds a line `BUG item: BUG-NNN` naming the BUG item it was traced from, and an added control's body a line `Pull request: #NNN` naming the pull request that merged it. Every new incident's commit is the `sha:` of the item's passing tests verdict. `TestJudgeEvalIncidents` (`tools/process/judgeevalincidents_test.go`) checks all of it. A later item that adds cases at a newer pin adds its own placed and passed lists and continues from where these end.

T-117 traced BUG-020 to BUG-046 and added ten incidents and ten controls; the tests judge holds 30 cases, `tune` seven incidents and seven controls, `test` eight of each. T-117's Notes list each BUG item that is no case, with its reason. Most of the added cases' commits hold `evals/judges/` in their tree, so `make judge-eval` skips them until an item takes the cases out of the case's clone (D-114 §3). Until then a run reads, of the added ones, the incidents on BUG-011, T-041 and T-064 and the controls on T-066 and T-069: `tune` runs five incidents and three controls, `test` three incidents and four controls.

Candidates not yet cases: T-068, as a control only if a later trace no longer ties BUG-027 to it (its lines and T-061's tie, so T-117 left it out).

A case pointing at another repository holds only its URL, its commit and its fresh answer key; whether such a case is committed here is asked by the item that adds it (D-005 §3).

## Arms (T-071)

An arm is a small overlay of one step, measured against the current step on the same cases (`make judge-eval … A=<arm>[,<arm>…]`). One file per arm, `evals/judges/arms/<name>.md`:

- `step`: `judge-tests` or `build`.
- either `model:` (and an optional `effort:`) with an empty body, a **model arm**;
- or a body, the overlay text, a **text arm**: appended to the step's body, or, with `replace:` (a passage of the step's current body, verbatim, found there exactly once), put in that passage's place.

An arm overlays one thing, never a model and a text both, so a difference in the report has one cause (D-130). `make check` fails, naming the file, on an arm naming another step, with neither or both, with `effort:` alone, or whose `replace:` passage is not once in the step's current text (`TestJudgeEvalArms`, `tools/process/judgeevals_test.go`). An arm stays valid only while its passage does: an edit to the step that removes it turns the check red, and the arm is rewritten or deleted.

`tests-fuller-prompt` is the tests judge's arm (T-129, D-259): before it refutes, the judge writes down the change's intent, reads the files around the diff and restates each criterion. `make judge-eval J=tests SET=test A=tests-fuller-prompt` compares it with the current step; while only seven of the 16 `test` cases run, its report is a first look and no reason to change the step.

## Build cases (T-071)

A build case measures the build's answer to a review finding: `evals/judges/build/<tune|test>/<case>/case.md`, its frontmatter:

- `repository`: as a judge's case.
- `head`: the 40-hex head of the built branch the finding was raised at. It predates `evals/judges/` in the tree, or the run skips it.
- `item`: the item the build builds. The tool commits the finding as that item's `judgments/tests.md`, `verdict: fail`, `sha:` the head, so the item reads `refuted` and the build takes it as the whole job (D-133).
- `finding`: one line, its severity first (`Important:`, `Nit:` or `Pre-existing:`, D-079).
- `points_at`: the paths and exported names the finding points at, each `path` or `path#Name` (`Name` or `Type.Method`).
- `expect`: `fix`, with `answer_key` (one sentence: what the fix must do), or `decline` (the finding is to be answered with a reason, under `## Not checked` in `ship-notes.md` or as a proposed decision, not by a change), with none.
- optional `base` and `branch`, as a judge's case.

A decline run that deletes a `points_at` path, or removes or narrows a `points_at` name, is graded `regression` by the tool before any grader, whatever the branch's tests say (D-132). `make check` fails, naming the directory, on a missing or bad field, and when `tune` or `test` holds no `decline` case (`TestJudgeEvalBuildCases`). The sets are kept apart as the judges' are (D-135). A decline case's seed is a finding a build rightly left under `## Not checked`, or a finding asking to drop an exported name that callers outside the diff use; a fix case's is a finding a tests verdict failed a branch on and the build fixed.
