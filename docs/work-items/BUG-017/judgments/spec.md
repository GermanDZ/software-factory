---
judge: spec
verdict: pass
sha: 542706ec0f66aa851276c35f036a8f620823cc8a
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2: the named test, run at any wall-clock time, and the run log's first entry |
| 2 one session's worth | yes | one argument in `runner.go:386`, the 429 test's start, one gotcha line |
| 3 scope in and out | yes | Scope: runner's `parseReset` argument and the 429 test in; `parseReset`, `staleReset`, T-032's criteria, other pacing tests, entries' `Time` out |
| 4 no open call | yes | Notes: draft decision (reset read against `r.now()`, entries' `Time` stays real, gotcha updated); the `pace_test.go:197` comparison is left to the build with both choices named |
| 5 within the vision | yes | a test-reliability fix to M2's runner pacing |
