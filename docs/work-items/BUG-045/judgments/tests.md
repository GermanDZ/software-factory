---
judge: tests
verdict: pass
sha: 24656d166ced9eac62ade90f81b36364900a4d70
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/pace_test.go:677` `TestAServerErrorsItemMovedDuringTheWait` "BUG-045 AC-1: after a 429 and the wait, an item that owes no step is not run again, and the run picks the next" | `ok  	github.com/GermanDZ/software-factory/internal/runner	1.936s` (PASS); evidence: pass, On base green |
| smoke | `make smoke` | `smoke: pass` |

AC-1 is green on the base, and that is the behaviour the criterion describes: the item's Why says BUG-043's guard (`internal/runner/runner.go:862-870`) already drops `again` for any refused item whose next is no `sf-*` step, and the 429 path sets the same `again` (`runner.go:976`); the bug was the missing test. The test reaches the system: a real `Runner.Run` over a fixture origin, the fake `claude` refusing with `FAKE_STATUSES=429`, the owner parking BUG-1 on the base during `Sleep`. Its assertions read what the run produced (results BUG-1 then BUG-2, two fake sessions, one wait, the printed `the API refused BUG-1's session (429)`), not values it handed in. With the guard deleted, `again` would hold BUG-1 after the wait and the run would try BUG-1 again rather than pick BUG-2, so the results and session-count assertions would fail.

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: the diff adds no `os.Stdout`, `os.Getenv` or bare `exec.Command("gh", …)` under `internal/runner` (a comment change in `runner.go`, the shared helper in `pace_test.go`) |

## Diff checks

No decision log touched. The process view's 429 bullet and scenario T-032's step 3 now say the 429 path picks again when the item owes no step, and the scenario quotes the new test by file, function and `t.Run` name. The item's `status: in-progress` claims no more than the test shows.

## Findings

- no findings
