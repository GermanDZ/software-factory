---
judge: spec
verdict: pass
sha: 11e222ee6deba9c2b284ddc0fabe3d4f7baffa04
step_hash: 39a04210de02
release: v0.2.1-0.20261129121908-e6ba345dc4aa
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is a command's output and exit status, reachable on a fixture module (two packages sleeping 2s and 0.1s, and a failing one); AC-2 is timed on hardware, which no test can fix, and is marked `[tried]` with how to try it, as T-060, T-061 and T-064 AC-5 were |
| 2 one session's worth | yes | AC-1 is one small tool and a Makefile target; the speed-up is staged by the plan from the quiet measurement (Scope, Notes), and the Notes say the build lands `make test-times` alone if the measurement already meets the targets |
| 3 scope in and out | yes | Scope lists the target, the measuring stage, the "no test asserts less" guard and D-008's view updates; out: running fewer packages in `make check` or the gate, and any test that fails on elapsed time |
| 4 no open call | yes | Kind, the already-fast case and the report's form (a Go program under `tools/`, sharing with `tools/bench/report.go`) are drafted in Notes as the agent's choice; the build's change to `Makefile`, listed in the adapter's `checks` (D-117), needs a decision naming it, which the build writes from those Notes |
| 5 within the vision | yes | The factory's own development and its gate are in scope (docs/vision.md "In scope"); the item keeps timing out of the engine and out of `make check` (D-001) |

## Findings

None.
