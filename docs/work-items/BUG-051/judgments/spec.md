---
judge: spec
verdict: pass
sha: 3041be6f788bc5139f97fc1741105aa5dad5b975
step_hash: 95d10e9d3084
release: v0.4.0
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is a command whose pass/fail is read under two zones; AC-2 is `make check`'s outcome in Madrid, reached by a test that re-runs named tests under `TZ=UTC` and fails with their output |
| 2 one session's worth | yes | one test line, one re-run test, a gotcha entry; the seven `time.Local` tests it lists are fixed only if they fail |
| 3 scope in and out | yes | Scope lists the changes and leaves out `pace.go:132`, the workflows' `TZ`, and other packages |
| 4 no open call | yes | child re-run over `time.Local` and UTC as the one other zone are drafted in Notes; BUG-027 AC-3 is kept out |
| 5 within the vision | yes | a gate that holds on any machine is in the engine's scope; nothing changes the vision |

## Notes

Every citation checks out at the claim: `pace.go:132` formats with `MST`, `pace.go:368` loads the message's zone, `pace_test.go:246-254` formats the expectation from the JSON-read reset, `pace_test.go:136` formats with `MST`, and the `time.Local` lines listed in Scope exist as named.
