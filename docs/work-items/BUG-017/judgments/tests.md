---
judge: tests
verdict: pass
sha: 8f255a00f71546adbf7a7eeef3349d55f0abd6aa
---

## Criteria

AC-1 is read as D-098 (accepted by the owner judge) reads it. The 18:43 and 08:05 in the item are the wall-clock times at which the test failed. On `Runner.Now`, a 6:40pm or 8am reset read at 18:43 or 08:05 is stale under T-032's unchanged `staleReset`. So the test pins `Runner.Now` at 2026-11-10 18:20 and 08:16 Madrid and expects 18:40 that day and 08:00 the next. It also pins 18:43 and 08:05 and expects no reset and the first back-off. The date is fixed in the past, so the result does not depend on when the test runs, and both fail on the base: read against the wall clock (19:30 on 2026-11-18 here), the reset becomes 2026-11-19 instead of the expected date or none.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/pace_test.go:200` (`BUG-017 AC-1: the reset is the next … after a session started on Runner.Now at …`, both 6:40pm and 8am), `internal/runner/pace_test.go:241` (`BUG-017 AC-1: a session started on Runner.Now at 18:43 / 08:05 Madrid reads its reset as stale and waits the back-off`) | `ok  github.com/GermanDZ/software-factory/internal/runner 6.304s` (`go test -count=1 ./internal/runner -run TestFactoryRunWaitsOnA429`); On base: red, failed assertions (`pace_test.go:202`, `:252`: reset 2026-11-19 read against the wall clock) |
| AC-2 | `internal/runner/pace_test.go:205` (`BUG-017 AC-2: the first entry carries the 429 and a reset strictly after the session's start and less than 24 hours after it, then a wait and BUG-1's same step advanced`) | `ok  github.com/GermanDZ/software-factory/internal/runner 6.304s`; On base: red, failed assertion (`pace_test.go:212`: reset 2026-11-19 not within 24h of the 2026-11-10 start) |
| smoke | `make smoke` | `smoke: pass` |

The tests run the real `Runner.Run` with a fake `claude` that prints the 429 result and exits 1. Their assertions read the run log the runner wrote (`readEntries`, `runLog`). The reset is computed by `parseReset` from the session's text against the injected start, so the expected value is not handed in. The change in `internal/runner/runner.go:361,390` is one argument plus `startNow := r.now()`. The entry's `Time` stays on the wall clock, as D-098 §1 says. `docs/architecture/process-view.md` and `docs/gotchas.md` are updated to match. D-098 is a new file and edits no decision log. The item's `status: in-progress` does not claim more than the tests show.

## Findings

- Nit: docs/gotchas.md:158: the edited line runs two sentences together ("so the fake clock starts at the real now A 429's reset…"), so the period is missing; add `.` after "real now".
