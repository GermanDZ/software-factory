---
judge: spec
verdict: fail
sha: 22010bb890721f207037eb62bbe2edb986a4ef36
step_hash: 39a04210de02
release: v0.2.1-0.20261122182420-54c13180d79d
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4 |
| 2 one session's worth | yes | four criteria; a plan can stage arm format and cases (AC-1, AC-2), the run and report (AC-3), the decline grading (AC-4) |
| 3 scope in and out | yes | `## Scope` In and Out |
| 4 no open call | no | AC-2, AC-3, Notes |
| 5 within the vision | yes | M3 verification (vision.md:68); the engine reads no report (vision.md:39) |

## Findings

- 1 testable from outside, AC-4: the Notes make the regression rule the grader session's rubric (`tools/judgeeval/grade.md`) and have the stand-in test fix the grader's inputs, so no test reaches "a run whose diff deletes or narrows code, a test or an exported name the finding points at is graded `regression`": the stand-in grader writes whatever the test gives it, and the test proves only the counting; the smallest rewrite is to add a `points_at:` field to AC-2's build case (the paths and exported names the finding points at) and state AC-4 as the tool's own grade: on a `decline` case, a diff that deletes a `points_at:` file or removes or narrows a `points_at:` name is graded `regression` before any grader session runs, and a test with a stand-in build session reaches one diff of each kind; record the choice (tool decides the regression, the grader only judges `fix` against the answer key) as a draft decision in Notes, replacing the third draft.
- 4 no open call, AC-2 and AC-3: how a build case hands its finding to the build session is not recorded: as a refuted tests verdict (`judgments/tests.md` at the head, the route `steps/build.md:33-41` takes), or as a `/code-review` finding (`steps/build.md:70-79`), and with which item and plan the session builds; a later plan or build would reopen it; add a draft decision to Notes naming the route (for example: the tool commits the finding as a `judgments/tests.md` with `verdict: fail` at the case's head, so the item reads `refuted`) and have AC-2 name the case's `item`.
- 4 no open call, AC-3: `BUDGET` (Makefile:97, 20 USD by default) is per run today, and with (arms + 1) x cases sessions the item does not say whether it bounds the whole run or each arm, nor what the report says for an arm whose cases were not run when it is spent; add a draft decision to Notes (for example: BUDGET bounds the whole run, cases run baseline-first per case so arms stay comparable, and a case not run is named in the report for every arm, apart from failed).
