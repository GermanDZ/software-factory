---
judge: spec
verdict: pass
sha: 36b8e2b60160ba0a8995d5b240e0d6e091be6616
step_hash: 39a04210de02
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3: a fixture run log with an open `started` line whose pid is live (the test's own process) or dead, then `factory run`'s or `factory step`'s output and whether a session started |
| 2 one session's worth | yes | `runner.Running` and `alive` (`internal/runner/start.go`) already read open start lines and live pids; `pick` and `Step` each gain one check |
| 3 scope in and out | yes | Scope names `factory run` and `factory step`, both now with criteria; two clones or machines are out |
| 4 no open call | yes | Notes draft "the pid alone decides" (agent's choice), including a reused pid |
| 5 within the vision | yes | |

The previous finding (no criterion for `factory step`) is met by AC-3.
