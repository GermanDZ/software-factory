---
judge: tests
verdict: pass
sha: af583dc140e8fb9b70a43259b6535c77f1ffb5a7
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/apierror_test.go:272` (`TestTheRunLogNamesTheAPIError`) | `--- PASS: TestTheRunLogNamesTheAPIError (2.35s)`; `ok github.com/GermanDZ/software-factory/internal/runner 2.525s`. On base: red (does not build, `Entry.APIStatus` is new). Runs `runner.Step` with a fake `claude` and reads the real run log line: `"api_error":429/403` on a stuck attempt and on an advanced one, absent on an attempt that had none and on a session that ended well. |
| AC-2 | `cmd/factory/logrefused_test.go:56` (`TestLogRefused`) | `--- PASS: TestLogRefused (0.77s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 1.133s`. On base: red (does not build). Runs the built binary over a real log; T-1 reads STEPS 1, FIRST 1, RETRIES 0, REFUSED 1, COST $1.10, SECONDS 302 in the written, reversed and three shuffled line orders. On base every attempt-2 entry counted as a retry, so the assertion would fail there too. |
| AC-3 | `cmd/factory/logrefused_test.go:108` | Pass (same run). On base: red (does not build). Bare `exit status 1` entries with ≤1 turn and $0 go to REFUSED (OLD-1: STEPS 1, RETRIES 0, REFUSED 3). Entries with 4 turns/$0.52, 1 turn/$0.01, or other error text count as before (OLD-2: STEPS 1, FIRST 0, RETRIES 2, REFUSED 0). |
| AC-4 | `cmd/factory/logrefused_test.go:135` | Pass (same run). On base: red (does not build). `factory log --json` gives every row `refused` (T-1 2, BUG-2 0, T-5 1), and the table's total row reads REFUSED 3, the rows' sum. `--json` still prints no totals object (D-013 §5, accepted). The build reads "the total" as `runner.Totals` and records that in the proposed D-051 §4 and in ship-notes, which keeps the accepted decision. |
| AC-5 | `cmd/factory/logrefused_test.go:168` | Pass (same run). On base: red (does not build). This criterion describes base behaviour on purpose: T-004's sample log keeps STEPS, FIRST and RETRIES as they were (`TestLogReportsPerItem`'s numbers), and only the new REFUSED column and `refused` field, both 0, are new. |
| smoke | `make smoke` | `smoke: pass` |

Whole packages: `go test -count=1 ./internal/runner ./cmd/factory ./tools/... ./steps` all `ok`.

## Findings

- no findings
