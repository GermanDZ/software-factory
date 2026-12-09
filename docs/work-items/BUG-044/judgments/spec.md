---
judge: spec
verdict: fail
sha: 5fc526d8a57bafb750ca69789595c03186e74b2d
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2 |
| 2 one session's worth | yes | one branch in `internal/runner/runner.go`'s attempt loop and its tests |
| 3 scope in and out | yes | Scope: refused sessions in, `session.timeout` (T-110) out |
| 4 no open call | no | Notes' draft decision |
| 5 within the vision | yes | |

## Findings

- 4 no open call, Notes' draft decision: "never ran is an API error with zero turns" matches none of the refusals the item counts. The run log (`.git/factory/runs.jsonl`) holds 46 refused sessions (judge-spec 28, judge-tests 15, ship 3), and every one has `turns: 1` and no cost; `runner.IsRefused` (`internal/runner/report.go:86-93`, D-051) already reads a refusal as "at most one turn and at no cost", because the CLI reports `num_turns: 1` for a session the API refused. The one line with `api_error: 429` has 4 turns and a claim and push, so that session did run. A fix built to this draft would never skip a tool on a real refusal, and the build would have to reopen the call. Rewrite the draft: "never ran" is a session that ended in an `*APIError` (an `api_error_status` in its result) and reported at most one turn and zero cost, the same test `IsRefused` applies. A session with more turns or any cost ran, and D-047 §3 applies to it.
- 1 testable from outside, AC-1: "refuses before any turn" is not something a test can set up, because a refused session reports one turn. Say what the fake session returns and what the log line shows: "AC-1 A ship step whose session ends with an `api_error_status` after at most one turn and at no cost runs none of its after tools (`gate`, `pr`, `merge`): its run log line has an empty `tools` list, and the item's branch and pull request are unchanged."
- 1 testable from outside, AC-2: "as D-047 §3 says" points at a decision and names no observable outcome. Name one: "AC-2 A ship step whose session ends in an error after more than one turn, or at a cost, still runs its after tools: its run log line lists `gate` (and `pr` and `merge` as far as they ran)." Add a case for an `api_error` session that did work (the logged 429 with 4 turns) so the line between AC-1 and AC-2 is covered.
