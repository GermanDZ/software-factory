---
judge: spec
verdict: fail
sha: 612d077ae913450c3d927ae2188ab2a37f127949
step_hash: 39a04210de02
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | Scope (`factory step`), no criterion |
| 2 one session's worth | yes | `runner.Running` and `alive` (`internal/runner/start.go`) already read open start lines and live pids; `pick` gains one filter |
| 3 scope in and out | no | Scope names `factory step`; the criteria cover only `factory run` |
| 4 no open call | yes | Notes draft "the pid alone decides" (agent's choice) |
| 5 within the vision | yes | |

AC-1 and AC-2 are reachable from outside: a fixture run log with an open start line whose pid is live (the test's own process) or dead, then `factory run`'s output and whether a session started.

## Findings

- 1 testable from outside / 3 scope in and out, Scope line "`factory run` and `factory step` read the run log's open `started` lines": `factory step <ID>` on a held item has no criterion, and its behaviour lives only in the Notes ("`factory step <ID>` says who holds it"), so a build can leave it untested or skip it; add "AC-3 With the run log's last line for item X a `started` line whose pid is a live process, `factory step X` says X is held by that pid and starts no session", or drop `factory step` from the Scope and say so under Not in scope.
