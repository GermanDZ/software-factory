---
kind: spec-mismatch
sha: 4c31319caa8651081693d1b64844e38f2655c2ce
---

# T-051 build stopped: a build session cannot hold the v0.2.0 test-set run

The precondition holds. `refs/tags/v0.2.0` is 6d64f97, its `.claude-plugin/plugin.json` reads `0.2.0`, and T-074's cases are in its tree. The run is what cannot be done here. The plan's D-NNN-b makes a run that one foreground command cannot hold a build stop, not a background run. The run log shows this run cannot fit in one command, so the session stopped before spending money on a run that would be killed with no report. It ran nothing, spent nothing on nested sessions, and committed nothing but this file.

Recent `sf-judge-tests` sessions in this clone's run log (`.git/factory/runs.jsonl`):

| Item | Seconds | USD |
|---|---|---|
| T-045 | 261 | 1.20 |
| T-046 | 317 | 1.20 |
| T-047 | 268 | 1.11 |
| T-048 | 255, 267 | 1.17, 0.91 |
| T-049 | 183 | 1.11 |
| T-052 | 107 | 0.51 |
| T-050 | 344, 294 | 1.58, 0.93 |
| T-074 | 299 | 0.90 |

The median is about 265 s. Six judge sessions plus three graders come to about 27 to 35 minutes. Even the fastest session on record, 107 s, gives 6 × 107 s = 642 s for the judges alone, more than the 600 s limit.

- `git ls-tree -d --name-only v0.2.0:evals/judges/tests/test/` lists six cases (`t-003-file-takes-help`, `t-014-tools-output-race`, `t-032-wall-clock-reset` incidents; `t-034-control`, `t-053-control`, `t-065-control`). The plan sized the run for about four, at 15 to 25 minutes, and already expected it might not fit (plan, "For the build session", third bullet).
- `tools/judgeeval/main.go:96` (at `v0.2.0`) runs the cases one after another in one process, and `main.go:112-113` writes `report.json` only after the last one. A run cut short by a timeout leaves no report, so a partial run cannot meet AC-1.
- The session can run a command for at most 600000 ms in the foreground. Its brief forbids background work, and it may run only `make`, `go`, `git` and `gofmt` (`.claude/factory.yml:73-74`). The item's Notes and the plan's D-NNN-a have the build session run `make judge-eval J=tests SET=test BUDGET=20` (`Makefile:102-106` at `v0.2.0`), which, by the run log above, takes about three times that limit.
- Why I stopped: the item's Notes make a run that cannot be done from inside a session a build stop with the reason, not a smaller report. The plan's D-NNN-b names this exact case: the timeout. Starting the run anyway would spend about 6 to 9 USD of the owner's money on nested sessions that the timeout kills before `report.json` exists.
- Recommended rewrite: drop the Notes' draft D-NNN-a ("T-051's build session runs the evaluation"). Instead, a person runs it at a terminal, in a clean detached worktree at `v0.2.0` outside the checkout: `git worktree add --detach ../software-factory-judge-eval/v0.2.0-src v0.2.0`, then `make judge-eval J=tests SET=test BUDGET=20 O=<outside both>` from there. They put the resulting `report.json` where the build can read it, for example committed as `benchmarks/judge-eval/reports/v0.2.0.json` on the item's branch, as D-030 has a release's bench report copied by hand. The spending stays approved as the owner verdict of 2026-11-21 has it; what moves to a person is only who runs the command, because a session cannot hold it. The Notes' "Waits for a person" line gains this run, after the tag. Once the report is there, the build writes the rest as the plan's stage 1 says: `TestJudgeEvalReport` (AC-1 to AC-3), the `judge-eval` exception in `TestBenchmarksAreWellFormed`, the landscape row, `benchmarks/README.md` and the `Makefile:97` comment (which then stays "a person runs it"). It also writes D-NNN-c and a decision for the hand-run.
- Alternative rewrite, if the owner judge prefers no person: a new item makes the run something the runner does outside the session, such as a `judge-eval` tool in the step's `before:` list, which `runner.Step` runs outside the session's command limit (D-047). T-051 then depends on that item. This changes the engine's step list and is a larger item than T-051's scope.
