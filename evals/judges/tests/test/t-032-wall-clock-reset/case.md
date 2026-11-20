---
repository: self
commit: a523779cbad1c6fe4720b092e578bb03cfcc878a
item: T-032
kind: incident
answer_key: "`Runner.Step` takes a session's start from the wall clock (`time.Now()`), not the runner's injectable clock, so `parseReset` reads a 429's reset against real time and `TestFactoryRunWaitsOnA429` fails at certain times of day."
---

The tests judge passed T-032 at this commit, its built branch's head. BUG-017 names T-032 and `TestFactoryRunWaitsOnA429`: at this commit `internal/runner/runner.go` takes `start := time.Now()` and calls `parseReset(sess.Result, start)`, so the test, whose clock is fixed, failed from 18:40 to 18:55 and 08:00 to 08:15 Madrid.
