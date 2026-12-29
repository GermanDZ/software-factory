# T-117 ship notes

## Summary

The tests judge's evaluation set gains ten incidents traced from BUG-020..BUG-046 by D-127's blame and ten controls, placed by D-212's continued alternation; `TestJudgeEvalIncidents` is extended to the new pin and the README states the placement rule and the two body lines. The tests judge passed this head (868c003, verdict 9345d68). No commit outside `docs/work-items` since that verdict, so `/code-review` did not run here.

Test plan: `make check` after merging origin/main (already up to date).

Gotchas: `make judge-eval` skips 15 of the 20 added cases until a later item takes the cases out of the clone (D-114 §3).

## Not checked

- Important: 15 of the 20 added cases are skipped by `make judge-eval`. Their commits come after T-056, so their trees hold `evals/judges/`, and `prepare` (`tools/judgeeval/main.go`) skips such a case (D-114 §3). So the next report runs, in `tune`, five incidents against three controls. Left because the item scopes out running the report and the case format, and D-114 §3 leaves taking the cases out of the clone to a later item. The README and D-212's Consequences state the runnable counts. That later item makes the 30 cases count.
- Nit: `TestJudgeEvalIncidents` checks each added case's `Pull request:` line against the first-parent merge that brought its commit in, but checks no incident's `BUG item:` line against D-127's blame. Re-running the blame on every `make check` would tie the test to each fix's history; the trace is written in each case's body and in T-117's Notes.
