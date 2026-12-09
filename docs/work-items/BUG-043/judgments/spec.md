---
judge: spec
verdict: pass
sha: 2ecb1f85bfde3bad199e0ece3cebab2720ec1356
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 are a fake session's api_error_status and `factory run`'s log, waits and end |
| 2 one session's worth | yes | one branch in `Runner.Run` (`internal/runner/runner.go:929-963`) and its tests |
| 3 scope in and out | yes | Scope names 500 and above in, the 429 path and its reset out; AC-1 and AC-3 now cover every 5xx and the stop |
| 4 no open call | yes | Notes' draft decision says only 5xx refusals count, the 5xx back-off is its own counter with no block-end cap, and what resets it |
| 5 within the vision | yes | unattended runs that outlast a passing API outage |

The earlier findings are all addressed: AC-1 names every status of 500 and above, AC-3 names the five-in-a-row stop, the draft decision settles the counter and the back-off, and the Why cites the current lines. AC-1's "the back-off it uses for a 429 that names no reset" reads with the Notes as the same first, doubling and max, on a counter of its own without the 429's cap at a block's end.
