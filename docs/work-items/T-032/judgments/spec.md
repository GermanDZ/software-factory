---
judge: spec
verdict: pass
sha: 8a3961736195b01f81383699a525ffd4432452f0
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 each name the input a test feeds (the adapter's `budget:` fields, run log entries by `time` and `cost_usd`, a result with `api_error_status` 429 and its `resets …` text, a `usage_command` or `FACTORY_USAGE_COMMAND` output) and the outcome it reads (what `factory run` prints and whether it starts a session, the run log's wait line, `factory status --json`, `factory log`) |
| 2 one session's worth | yes | Notes, "Size": the plan stages pacing and waits (AC-1, AC-2, AC-3, AC-5) before estimates (AC-4) |
| 3 scope in and out | yes | Scope, "Not in scope": the dashboard, parallel runs (D-053), the per-session cap, `factory step` |
| 4 no open call | yes | the previous verdict's open calls are now draft decisions in Notes: the 429 reset read from the result's text (superseding D-049's rejection, 429 only), the back-off, the fields and environment overrides of AC-3, the rolling local week, the pass path summed for AC-4 |
| 5 within the vision | yes | the out-of-scope "schedules" line is narrowed by the shipping commit (Notes, owner question), under D-054 §5, which the owner accepted; ccusage's numbers stay aggregated and on the machine |

Not owner: the two owner questions in Notes are the owner judge's under D-054 §2 (a scope line D-054 §5 already accepted; local, aggregated usage numbers never committed or sent), not a person's. The plan should carry them as questions for `sf-judge-questions`.
