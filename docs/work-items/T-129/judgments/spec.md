---
judge: spec
verdict: pass
sha: d74815065d7af88f52607086adf04a30782af9b2
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1: a named file whose text a test can read, checked as an arm by `TestJudgeEvalArms` (`tools/process/judgeevals_test.go:189`). AC-2: `[tried]` is right, since the run spends money and is a person's (D-129), and it gives the whole command |
| 2 one session's worth | yes | one arm file; the run is a person's |
| 3 scope in and out | yes | Scope: one text arm and its run in; the clone's change, more cases, the step itself and another vendor's judge out |
| 4 no open call | yes | Notes line 1 drafts the call to run now on 7 of the 16 `test` cases as a first look; the count was checked again against the cases' commits: 3 incidents and 4 controls hold no `evals/judges/` |
| 5 within the vision | yes | M3, the tests judge measured against the bugs that mattered |

## Findings

- no findings
