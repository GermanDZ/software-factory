# T-117 ship notes

## Not checked

- Important: 15 of the 20 added cases are skipped by `make judge-eval`. Their commits come after T-056, so their trees hold `evals/judges/`, and `prepare` (`tools/judgeeval/main.go`) skips such a case (D-114 §3). So the next report runs, in `tune`, five incidents against three controls. Left because the item scopes out running the report and the case format, and D-114 §3 leaves taking the cases out of the clone to a later item. The README and D-212's Consequences state the runnable counts. That later item makes the 30 cases count.
- Nit: `TestJudgeEvalIncidents` checks each added case's `Pull request:` line against the first-parent merge that brought its commit in, but checks no incident's `BUG item:` line against D-127's blame. Re-running the blame on every `make check` would tie the test to each fix's history; the trace is written in each case's body and in T-117's Notes.
