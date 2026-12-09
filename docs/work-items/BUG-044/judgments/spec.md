---
judge: spec
verdict: fail
sha: 194d6940c1f1a04456fbc0a6fa6f443143779b6e
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 name what the fake session returns and what the run log line's `tools` list shows; ship has no before tools (`steps/ship.md:11`), so AC-1's empty list is reachable |
| 2 one session's worth | yes | one branch before `r.runTools(id, st.After)` in `internal/runner/runner.go` and its tests |
| 3 scope in and out | yes | Scope: refused sessions in, `session.timeout` (T-110) out |
| 4 no open call | no | Scope and Notes' draft decision: "the same test `runner.IsRefused` applies" |
| 5 within the vision | yes | |

## Findings

- 4 no open call, Scope and Notes' draft decision: both say the rule (an `*APIError` with at most one turn and zero cost) is "the test `runner.IsRefused` already applies", but it is not. `IsRefused` (`internal/runner/report.go:86-93`) returns true for any entry with an `api_error` that did not advance or send back, whatever its turns and cost; the turns-and-cost test is only its fallback for lines written before the field, and D-051 §2 says a refused session that did work (T-014's four-turn 403) "is caught by the field from now on". So `IsRefused` reads AC-3's 4-turn 429 as refused, and a build that reuses it, as the item tells it to, skips the tools AC-3 says must run; the build would have to reopen which test applies. Rewrite Scope to "it ended in an `*APIError` and reported at most one turn and zero cost" without the `IsRefused` clause, and in the draft decision replace "the same test `IsRefused` applies" with "narrower than `runner.IsRefused`, which counts any `api_error` line as refused for `factory log` (D-051 §2); this test reads the session's turns and cost, so a session that worked before the API refused it still runs its after tools". While there, make Why's "47 sessions" agree with Notes' 46, or say what the 47th is.
