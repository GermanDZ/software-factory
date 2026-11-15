---
judge: spec
verdict: fail
sha: 42e71b8333c4c2a01fd7782bb7bcf40ea6b80919
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-3, AC-5 |
| 2 one session's worth | yes | Notes: the plan splits the read-only page (AC-1 to AC-3) from the steering actions (AC-4, AC-5) |
| 3 scope in and out | yes | Scope |
| 4 no open call | no | Notes (Host/Origin guard), AC-4 |
| 5 within the vision | yes | Scope changes the vision's "dashboards" line under D-054 §4, accepted by the owner; a scope change is the owner judge's (D-054 §2) |

## Findings

- 1 testable from outside, AC-1: "the session running now ... from the run log's open entry" names a source that does not exist; the runner writes one line per attempt only when it ends (`internal/runner/runner.go`, `record`, `Entry` with `seconds` and `outcome`), so nothing marks a session as started; rewrite AC-1 to state the new outcome from outside, e.g. "`factory run` and `factory step` append a start line (item, step, model, time) to the run log before the session starts, and the dashboard names the session whose start line has no ending line as running now; none when every start has ended", and add the runner change to Scope.
- 1 testable from outside, AC-3: the burn cannot be computed as written; `ccusage blocks --json` (the usage command T-032 reads, `internal/runner/pace.go`, `Block`) gives 5-hour blocks, not a current hour, and it counts every Claude session on the machine, the factory's own `claude -p` sessions included, so showing it apart from the run log and summing double-counts the factory; rewrite AC-3 to define interactive cost as the usage command's cost minus the run log's cost over the same window, the sum as the usage command's cost, and the windows as the hour and 24 hours for the run log against `hourly_usd`/`daily_usd`, and the active 5-hour block and the last 7 days against `block_usd`/`weekly_usd` for the account (T-032 AC-3), with `FACTORY_USAGE_COMMAND` named as how a test feeds it.
- 4 no open call, Notes (Owner question, safety) and the ACs: the guard that keeps another site from posting to the page with the owner's git and `gh` credentials is left as an owner question and is in no criterion, so the build may skip it and no test reaches it; it is not a D-054 §2 case once guarded, so record the recommendation as a draft decision (agent's choice) and add a criterion, e.g. "AC-6 `factory dashboard` listens on `127.0.0.1` only, and a request that would write (AC-4, AC-5) whose `Host` is not `127.0.0.1:<port>` or whose `Origin` is present and not `http://127.0.0.1:<port>` is answered 403 and pushes, commits and files nothing".
- 1 testable from outside, AC-5: "an issue once the inbox item lands, D-054 §3" is a criterion on an item not yet filed, which no test of this item can reach; drop the clause from AC-5 (keep "files an item as `factory file` does") and leave the switch to an issue to the inbox item, as the Notes' draft decision already says.
- 1 testable from outside, AC-5: "while paused, `factory run` starts no session ... after resume it goes on with the next item" does not say whether a run started before the pause, or started while paused, waits or exits, or when it reads the paused state; rewrite to say it, e.g. "before each session `factory run` reads the paused state from `origin/main` after a fetch; while paused it starts no session, prints that the run is paused, writes a wait line with reason `paused` (T-032 AC-5) and waits; once resume is on `origin/main` it goes on with the next item".
- 4 no open call, AC-4: overruling says a new decision supersedes the old one but not what the new decision says or who writes it (the dashboard from a reason the person types, or a session); state it in AC-4 or a Notes draft decision, e.g. "the page takes a sentence; the dashboard writes `D-NNN` (id from `factory next-id D`) with that sentence as its Decision, `status: accepted`, `Accepted by` the owner via the dashboard, and `Supersedes` the overruled one, whose status becomes `superseded`, on one branch and pull request".
