---
judge: spec
verdict: fail
sha: b61464a290d6f075b01051dc4053179a1607697e
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 are a run log entry's field and `factory log`'s table and `--json` over a given log |
| 2 one session's worth | yes | one field in `Entry`, one count in `Report`/`Totals`, one column |
| 3 scope in and out | yes | Scope names the entry field, the report, the column, and leaves out old lines, `--outcomes`, the runner and `factory status` |
| 4 no open call | no | Notes, first draft decision; AC-2 |
| 5 within the vision | yes | the run log and its report are in scope; the first-attempt number stays a harness number (D-019 §3) |

## Findings

- 4 no open call, Notes (first draft decision) and AC-2: the Notes have the builder "group a step's attempts as consecutive entries of one item and step whose attempt numbers rise from 1", which makes `runner.Report` depend on the log's line order, and D-013 §2 (accepted) says "the fold depends on no line order, so lines interleaved by parallel workers report the same"; the item neither keeps that rule nor says it supersedes it, so the plan, the build or the tests judge would reopen it. Smallest rewrite: in that Note, say how a step's attempts are grouped without line order (for example: entries of one item and step ordered by `time`, a new group starting at each attempt 1), and add "D-013 §2 holds" to the Note; or, if the order is meant to matter, draft in the Notes a decision that amends D-013 §2 and name it under Related. Either way, add one clause to AC-2 or a new AC-n that the same log with its lines shuffled gives the same counts, if D-013 §2 is kept.
