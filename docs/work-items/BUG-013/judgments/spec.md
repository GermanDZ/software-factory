---
judge: spec
verdict: pass
sha: 82b68f83e3e2600901ee35b2229c5e930216e9a8
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is a field of the run log entry a session's result with `api_error_status` writes; AC-2 to AC-5 are `factory log`'s table and `--json` over a given run log, AC-2 with its lines shuffled |
| 2 one session's worth | yes | one field on `Entry` (`internal/runner/runner.go`), one count and a grouping in `Report`/`Totals` (`internal/runner/report.go`), one column and one JSON key |
| 3 scope in and out | yes | Scope names the entry field, the report, the column and `refused`; leaves out rewriting old lines, `--outcomes`, the runner's retry behaviour and `factory status` |
| 4 no open call | yes | Notes draft both calls (the first unrefused attempt is the step's first, grouped by `time` then `attempt` so D-013 §2 holds; refusal read from a field, with AC-3's shape as the fallback for old lines); the field's name is left to the build, and AC-1 does not depend on it |
| 5 within the vision | yes | the run log and its report are in scope; the first-attempt number stays a harness number (D-019 §3) |

## Findings

None. The previous fail (grouping by line order against D-013 §2) is fixed: the Notes group by `time` and `attempt`, say D-013 §2 holds, and AC-2 adds the shuffled-lines clause. No item and step in this repository's run log starts with an attempt above 1, so the grouping rule covers the log as it is.
