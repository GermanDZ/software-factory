---
judge: tests
verdict: pass
sha: f51e3215cbc9ced4dc529504fa9494f3e35607eb
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/apierror_test.go:272` (`TestTheRunLogNamesTheAPIError`) | `--- PASS: TestTheRunLogNamesTheAPIError (2.88s)`; `ok github.com/GermanDZ/software-factory/internal/runner 3.146s`. On base: red (does not build, `Entry.APIStatus` is new; without the field no line could carry `"api_error"`, so the assertion would fail too). Runs `runner.Step` with a fake `claude` and reads the real run log line: `"api_error":429` and `403` on a stuck attempt, 429 on an advanced one, absent on an attempt that had none. The subtest "none when the session ended well" (exit 0, `is_error` false) keeps the log agreeing with what the runner did, a choice D-051 §1 (proposed) records; `claude -p` prints `null` there in practice (gotchas, BUG-012). |
| AC-2 | `cmd/factory/logrefused_test.go:56` (`TestLogRefused`) | `--- PASS: TestLogRefused/BUG-013_AC-2:… (0.52s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 1.290s`. On base: red (does not build). Runs the built binary over a real log: T-1 reads STEPS 1, FIRST 1, RETRIES 0, REFUSED 1, COST $1.10, SECONDS 302 in the written, reversed and three shuffled orders; on base every attempt-2 entry counted as a retry, so the assertion would fail there too. |
| AC-3 | `cmd/factory/logrefused_test.go:108` | `--- PASS: TestLogRefused/BUG-013_AC-3:… (0.06s)`. On base: red (does not build; the base counts OLD-1's attempts 2 and 3 as retries, so the assertion would fail). Bare `exit status 1` with ≤1 turn and $0 goes to REFUSED (OLD-1: STEPS 1, RETRIES 0, REFUSED 3); 4 turns/$0.52 and 1 turn/$0.01 count as before (OLD-2: STEPS 1, FIRST 0, RETRIES 2, REFUSED 0). |
| AC-4 | `cmd/factory/logrefused_test.go:135` | `--- PASS: TestLogRefused/BUG-013_AC-4:… (0.15s)`. On base: red (does not build; no `refused` key existed). `--json` gives every row `refused` (T-1 2, BUG-2 0, T-5 1); the table's total row reads REFUSED 3, the rows' sum. `--json` keeps no totals object (D-013 §5, accepted); "the total" is read as `runner.Totals`, recorded in proposed D-051 §4. |
| AC-5 | `cmd/factory/logrefused_test.go:168` | `--- PASS: TestLogRefused/BUG-013_AC-5:… (0.08s)`. On base: red (does not build). The criterion describes base behaviour on purpose: T-004's sample log keeps `TestLogReportsPerItem`'s STEPS, FIRST and RETRIES; only the REFUSED column and `refused` field, both 0, are new and would fail on base. |
| smoke | `make smoke` | `smoke: pass` (at f51e321; gate.md's `## Smoke` reads pass at 6190a66, and HEAD differs from it only in `docs/work-items/BUG-013/gate.{md,log}`) |

Whole packages: `factory evidence BUG-013` ran `./internal/runner` and `./cmd/factory` ok at f51e321; `go test -count=1 ./tools/process ./steps` ok (scenarios 3, 13 and 19 name the new tests, D-051 is new and appended, D-013 unchanged). Since the last verdict (af583dc) the branch only merged `origin/main` and moved its scenario lines into `scenarios/{3,13,19}.md`; the code under review is unchanged.

## Findings

- no findings
