# T-056 ship notes

Summary: shipped from a verified head. The base merged cleanly (T-072 only); `make check` is green after it. No commit outside `docs/work-items` since the tests verdict at a9a0099, so no `/code-review` and no acceptance reviewer ran here. Test plan: `make check`. Gotchas: the eval's clone takes its adapter from the case's base, and the report's `step_hash` comes from `factory brief --json`, not from the verdict. The forge was unreachable here (no credentials), so `factory state` printed "pull request lookup failed".

## Not checked

- Important: no real `make judge-eval J=tests SET=tune` or `SET=test` was run; it spends money (the item's Out), like `make bench`. The tool ran by hand on the real `tune` set with a stand-in `claude` that writes nothing: both seed cases cloned, their item read `built` at the case's base, `brief.json` gave `step_hash`, `release`, `model` and `effort`, and each case was reported `error: no verdict`, as expected with that stand-in.
- Nit: the grader's judgement (`tools/judgeeval/grade.md`) is untested against a real model; only its file contract (`named: yes | no`) is tested with a stand-in.
- Nit: `docs/landscape.md`'s "Judge calibration" row stays `behind` until a real report exists, as the plan says; the item says the row changes "once a report exists".
- Nit: `TestJudgeEvalMergedCase` checks the fork-point base on a `--no-ff` merge; a fast-forwarded item, whose commits sit on the default branch's first-parent line, gets the commit itself as its base unless its case names `base:`. None of the seed's cases is fast-forwarded.
- Nit: the questions and owner judges' flagging verdicts (D-113 §4) are reached by no real case; the seed covers the tests judge only, as the item allows.
- Nit: the code review ran at low effort, over the Go changes outside tests; its one finding (an uncapped grader once the budget was spent) is fixed with a test.
- Nit: tools/judgeeval/judgeeval_test.go:299: AC-2 names `make judge-eval J=<judge> SET=<set>`, but its test calls `judgeEval` in-process; the Makefile target is reached only on its refusals (AC-3's test), so a mistake in the flags it forwards (`-evals`, `-out`, `-budget`, `-factory`) would go unseen. Left: a fix is a code change and would send the branch back to the judge for a nit.
