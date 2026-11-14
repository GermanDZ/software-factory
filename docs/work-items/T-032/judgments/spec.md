---
judge: spec
verdict: fail
sha: bfe365c168f1234d22f1fb90edaa21970f64af9a
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-3 |
| 2 one session's worth | yes | Notes, "Size": the plan stages pacing (AC-1, AC-2, AC-3, AC-5) before estimates (AC-4) |
| 3 scope in and out | yes | Scope, "Not in scope" |
| 4 no open call | no | AC-2, AC-3, AC-4 |
| 5 within the vision | yes | the out-of-scope "schedules" line is narrowed in the shipping commit (Notes), under D-054 §5, which the owner accepted; the run log stays in the git dir, so ccusage's numbers stay on the machine |

Not owner: the two owner questions in Notes are D-054 §2's to the owner judge (a scope line D-054 §5 already accepted; local, aggregated usage numbers that are never committed or sent), not a person's.

## Findings

- 4 no open call, AC-2: the only place a 429 names its reset is the result's text (the saved sessions read `"api_error":"usage_limit_reached","result":"You've hit your 5-hour limit · resets 6:40pm (Europe/Madrid)"`; there is no reset field), and D-049 explicitly rejected "reading the reset time out of the result text (the CLI's wording, not a field, so it breaks silently)"; the item amends D-049 only for waiting, not for this. Add a draft decision (agent's choice) superseding that rejection: the reset is read from the result's `resets <h:mm am/pm> (<IANA zone>)` wording as the next such time in that zone, only when `api_error_status` is 429, and wording that does not parse falls to the fixed back-off draft decision, so the break is a slower wait, never a stop.
- 1 testable from outside, AC-2: "a reset time (the session's result or its error names one)" does not say what input a test feeds. Restate it with the observable input: "When a session ends with `api_error_status` 429 and a result reading `… resets 6:40pm (Europe/Madrid)`, the run log entry records 18:40 in that zone (the next one after the session's time) as its reset, …"; and add the no-reset case the Notes draft as a clause of AC-2 ("a 429 with no reset it can read waits the back-off and runs the step again; the run never stops on a 429").
- 4 no open call, AC-3: "when the active 5-hour block or the week's total is at or above the limit … prints … when the block or week resets": `ccusage blocks --json` reports 5-hour blocks (start, end, cost, tokens) but no week and no week's reset, and the account's weekly reset is not on the machine. Record in Notes which week is summed (for example the last 7 days of blocks, rolling) and what reset time is printed (for example the time the oldest counted block ages out of the 7 days), or drop the weekly limit from AC-3 and leave the weekly stop to AC-2's 429 (whose result names its reset, as the 2026-11-14 stop did).
- 1 testable from outside, AC-3: the limit's unit and field names are left open ("`block_usd`, `weekly_usd`, or tokens"), so no test can set one. Name the fields in the criterion (for example `budget: {block_usd: N, weekly_usd: N, usage_command: "..."}`) or state AC-3 against "the adapter's block limit" with the field fixed in a Notes draft decision; say in the same note whether an environment variable overrides it, instead of leaving it to the plan.
- 4 no open call, AC-4: "the steps its state still has ahead" is not one path: the graph branches (a plan may or may not reach `questioned`, a spec fail goes to `unready` and `revise-item`, a tests fail to `refuted` and a rebuild, a ship may send back). Add to the median draft decision which path is summed (for example the pass path only, from the item's state to done, for its kind) and whether a branch's observed send-back rate is added; otherwise the plan and the build each pick one.
