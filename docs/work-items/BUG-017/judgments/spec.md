---
judge: spec
verdict: fail
sha: 17cc062cbf9f8783fe0c4d0f6604665cdeea06aa
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Why, Scope |
| 4 no open call | no | Notes |
| 5 within the vision | yes | |

## Findings

- 3 scope in and out, Why and Scope: the cause is misread, so the scoped fix does not fix the bug. The runner does not pass the fake clock to `parseReset`: `internal/runner/runner.go:360` sets `start := time.Now().Round(0)` (the wall clock, not `r.now()`), and `runner.go:386` calls `parseReset(sess.Result, start)` with it. Starting `newPaced`'s fake clock at a fixed time changes nothing `parseReset` sees; the subtests would still fail at 18:40–18:55 and 08:00–08:15 Madrid, and `reset.After(e[0].Time)` (`pace_test.go:197`) compares against a wall-clock `e[0].Time`. Rewrite Why to say `parseReset` is given the wall-clock session start (`runner.go:360`, `runner.go:386`), and rewrite Scope so the change may touch the runner: the time `parseReset` reads comes from the runner's injectable clock (`r.now()`, `retro.go:178`), so a test can fix it; keep `parseReset`, `staleReset` and T-032's criteria out of scope.
- 4 no open call, Notes: the draft decision (fix `newPaced`'s start, no runner change) rests on the wrong cause, and the real call is left open: which clock the runner reads for a session's start (only the `parseReset` argument from `r.now()`, or also the entry's `Time` at `runner.go:361`/`364`, which the gotcha at `docs/gotchas.md:158` says stays the real clock so windows over the log see real sessions). Redraft the Notes' decision as: the 429's reset is read against `r.now()` (agent's choice), the entries' `Time` stays the real clock unless the build finds a reason otherwise, and the gotcha line is updated to say `parseReset` reads `Runner.Now`.
- 1 testable from outside, AC-1: "run with the machine's clock at 18:43 Europe/Madrid" names a condition no test can set, and the Notes' substitute (a test setting the start) only reaches the outcome once the runner reads its injectable clock. Rewrite AC-1 as: "AC-1 `factory run` on a 429 whose result reads `resets 6:40pm (Europe/Madrid)` (or `resets 8am`) records the next 18:40 (or 08:00) Madrid as its reset when the session starts at 18:43 (or 08:05) Madrid, and `go test -count=1 ./internal/runner -run TestFactoryRunWaitsOnA429` passes whatever the wall clock reads."
