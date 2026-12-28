---
judge: spec
verdict: fail
sha: f1005f54c05c48f31e992a63766f18c900325359
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1: a static overlay cannot hold a case's intent, files or criteria. AC-2 holds: its `[tried]` mark is right, since a real run spends money and is a person's (D-129; T-082 AC-5 is the precedent), and the report's shape is already tested with faked sessions (T-071) |
| 2 one session's worth | yes | one arm file; the run is a person's |
| 3 scope in and out | yes | Scope: one arm in, another vendor's judge out |
| 4 no open call | no | Notes line 1, AC-2: the set the comparison rests on runs 7 cases, not 16 |
| 5 within the vision | yes | M3, the tests judge measured against the bugs that mattered |

## Findings

- 4 no open call, Notes line 1 and AC-2: the item waits for T-117 because "on six cases no arm can be told from another", but `make judge-eval J=tests SET=test` today runs 7 of the 16 `test` cases (3 incidents, 4 controls); the other 9 are skipped because their commits' trees hold `evals/judges/` (`tools/judgeeval/main.go:244-250`, D-114 §3), and no item found takes the cases out of the clone, so the paid run would compare the arms on 3 incidents and could not show a gain of 5 to 6 points; record the call in Notes as a draft decision, either (recommended) file the item that takes `evals/judges/` out of a case's clone and add its id to `depends_on`, or run on the 7 cases and say in Notes and AC-2 that the report gives a first look and settles nothing.
- 1 testable from outside, AC-1: an arm is one fixed text appended to `steps/judge-tests.md` or put in place of one passage of it (`tools/judgeeval/evalcase/arm.go`, `Apply`), the same for every case, so it cannot itself add "the change's intent, the files around the diff and the criteria restated"; reword to what the text tells the judge, for example "`evals/judges/arms/<name>.md` is a text arm of `judge-tests` that tells the judge, before it tries to refute a criterion, to write down the change's intent from the item and plan, to read the files around the diff and not only its hunks, and to restate each criterion in its own words; `TestJudgeEvalArms` passes with it", and name the arm so AC-2 can give the whole command with `A=<name>`.

## For the rewrite

What the person needs for AC-2's try, none of it a finding: `BUDGET` defaults to 20 USD and bounds every arm's sessions together (D-134). The `v0.2.0` run of six cases with no arm cost $6.57 (T-116's Notes), so 16 cases under two arms would pass the default, and the cases left would be skipped. T-147, which D-251 says a comparison should not span, is done, so both arms start from the text after it.
