---
judge: spec
verdict: fail
sha: 31bc19823f893641a229133bd80accd0b46422b9
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are a fake session's api_error_status and `factory run`'s log and exit |
| 2 one session's worth | yes | one branch in `Runner.Run` (`internal/runner/runner.go:929-963`) and its tests |
| 3 scope in and out | no | Scope vs AC-1; Notes' five-in-a-row stop |
| 4 no open call | no | Notes' draft decision |
| 5 within the vision | yes | |

## Findings

- 3 scope in and out, AC-1 and Notes: the Scope puts every status 500 and above on the back-off path, and the Notes make the run stop after five refusals in a row, but AC-1 names only 529 and 503 and no criterion names the stop, so a build can pass every criterion while a 500 still ends the run and a failing API loops for good; rewrite AC-1 as "a session refused with API status 500 or above (500, 503, 529) ..." and add "AC-3 After five sessions in a row refused with a status of 500 or above, `factory run` stops and its log says the API refused five sessions in a row and names the last status."
- 4 no open call, Notes' draft decision: "five refusals with no session in between" leaves open whether a 429 counts toward the five and whether a 5xx shares the 429's doubling and its cap at the block's end (`internal/runner/runner.go:933-944`), which touches the 429 path the Scope leaves out; state in the draft that only 5xx refusals count toward the five, and whether the 5xx back-off is its own or the 429's (and so whether a 429 between two 5xx resets it).
- 3 scope in and out, Why: the cited lines are stale (the 429 path is `internal/runner/runner.go:929-956`, the stop `958-963`); update them so the build reads the right code.
