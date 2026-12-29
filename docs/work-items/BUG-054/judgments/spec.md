---
judge: spec
verdict: pass
sha: 603cfedfc50ae5de696a54e820b5e9f4c5a26e73
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 (files left in the operator's cache, the run's directory gone), AC-2 (the two caches' size when a step starts; 600 KiB each is over the cap only when both count) and AC-3 (a sandboxed session's variable, a write, the directory gone) are each reached by a fake session or gate command, as BUG-049's tests do (`cmd/factory/sessiontest/runtmp_test.go`) |
| 2 one session's worth | yes | one variable set at two named places (`internal/runner/tmp.go:85`, `internal/runner/sandbox.go:103-108`) and added to `settingsVars` (`internal/runner/runner.go:2328`), with tests and views; `trim`, `done` and `sweepCaches` already act on the whole directory |
| 3 scope in and out | yes | Scope; Not in scope (commands outside `factory run`, what the operator's cache already holds, other tools' caches, `make lint` itself) |
| 4 no open call | yes | Notes draft each call: the directory inside the run's cache, one cap with its default unchanged, the run's value over the operator's, the sandboxed session's own; the `Makefile` route is rejected with its reason |
| 5 within the vision | yes | the runner is in scope; no check or gate added (D-001), no adapter field, no new operator variable |
