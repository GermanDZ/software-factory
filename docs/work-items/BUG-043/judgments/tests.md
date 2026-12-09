---
judge: tests
verdict: pass
sha: 0a15a0acaa151eabf07d8bccb782b953f5f903a5
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/pace_test.go:557` `TestFactoryRunWaitsOutAServerError` (500, 503, 529; a 499 not waited), `internal/runner/pace_test.go:673` `TestAServerErrorsItemMovedDuringTheWait` | `ok github.com/GermanDZ/software-factory/internal/runner 8.236s`; On base red (the base stops on the first 500: `run stopped: the API refused BUG-1's session (500)`) |
| AC-2 | `internal/runner/pace_test.go:603` `TestFactoryRunStillStopsOnARefusedLogin` | `ok github.com/GermanDZ/software-factory/internal/runner 8.236s`; On base red: the `401` and `403` subtests describe the base's own stop (the criterion says "still"), the `503 401` and `529 500 403` subtests fail on the base, which stops at the 5xx before reaching the login refusal |
| AC-3 | `internal/runner/pace_test.go:633` `TestFactoryRunStopsAfterFiveServerErrors` (five in a row; a 429 among them; a session that runs resets) | `ok github.com/GermanDZ/software-factory/internal/runner 8.236s`; On base red (`want the last 529`, got the first 500's stop) |
| smoke | `make smoke` | `smoke: pass` |

Whole package: `ok github.com/GermanDZ/software-factory/internal/runner 74.441s`.

Each test runs `Runner.Run` over a real bare origin and clone with a fake `claude` printing the refused result shape (`api_error_status`), and asserts on the run log's waits (`runs.jsonl`), the session count the fake recorded, the returned `*APIError` and the progress output: all produced by the code, none handed in. The waits asserted (15 m, 30 m, 1 h, 2 h) are the 429 no-reset back-off's sequence (`backoffFirst`, doubling), as AC-1 asks; D-198 §1 records its own counter. Both `ToolError` returns (`runner.go:382`, `runner.go:442`) start no session, so keeping the 5xx count on them matches D-198 §3.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: a 5xx refusal of a held ship skips the item, untested (628a2a0) | left |
| Pre-existing: on a 429 the refused item re-ran without picking; the 5xx guard covers it, only the 5xx case tested (628a2a0) | left |
| Nit: a refused session at `--max` or `--budget` still waits its back-off (628a2a0) | left |
| Nit: an unreadable item after a 5xx waits one back-off before the stop (628a2a0) | left |
| Nit: the five-in-a-row stop is a progress line, not a `runs.jsonl` line (628a2a0) | left |
| Nit: untested block-end cap absence, held item between 5xx, before tool's failure keeping the count (628a2a0) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: the diff adds only `r.logf` output and no `os.Stdout`, `os.Getenv` or `exec.Command` under `internal/runner` |

Decisions: D-198 is new and accepted by the owner judge; D-049 is narrowed, not edited. Docs: the process view, scenario 11, a new scenario BUG-043 and the gotcha were updated with the change. The item's `status: in-progress` says no more than the tests show.

## Findings

- no findings
