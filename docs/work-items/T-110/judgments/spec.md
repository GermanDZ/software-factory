---
judge: spec
verdict: fail
sha: 8a9bb7cc57b985669bb1c590f3545f7876ee769f
step_hash: 39a04210de02
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2 |
| 2 one session's worth | yes | one adapter field, one change around `cmd.Run()` in `internal/runner/runner.go:1425`, two views |
| 3 scope in and out | yes | Scope: in the session's deadline; out the gate's command, git and `gh` |
| 4 no open call | yes | Notes draft the two-hour default, the terminate-then-kill end and the after tools (D-047 §3) |
| 5 within the vision | yes | the runner and the adapter contract are in vision.md's scope |

## Findings

- 1 testable from outside, AC-2: "parses with two hours" and "`timeout: 0` with no limit" are the value `adapter.Parse` fills into a struct, an implementation detail no command shows, and a test from outside cannot wait two hours to see the default; state it where a user sees it, for instance "AC-2 `factory step <ID>`'s progress output names the session's limit when it starts it: `2h0m0s` when the adapter names no `session.timeout`, and no limit with `session.timeout: 0`; an adapter with `session.timeout: -1s` or a value that is not a duration is refused with an error naming `session.timeout`", and record in the Notes where the limit is shown (progress line or the run log's start line) as the agent's choice.
