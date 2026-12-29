---
judge: spec
verdict: pass
sha: fc22d90831f01df3ef11469a7f2440e29b78a418
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 reads `go test -list` output; AC-2 is `make test`'s result and the seed files named; AC-3 is `make fuzz`'s exit code and output, and `make check`'s recipe |
| 2 one session's worth | yes | five targets in four packages, one `tools/process` test, one Makefile target |
| 3 scope in and out | yes | Scope names what is in; "Not in scope" leaves out the gate, `adapter.ParseRefs`, the pull request lookup and the dashboard's `parseVerdict` |
| 4 no open call | yes | Notes draft the two calls (seeds in the gate, not the fuzzer; properties beyond no-panic are the build's) and the D-117 decision the `checks:` paths need |
| 5 within the vision | yes | the engine's own tests; no scope or measure changes |

## Findings

None. A note for the build, not a finding: the Why's line numbers have drifted since filing (`items.Parse` is at `internal/items/items.go:337`, `adapter.Parse` at `internal/adapter/adapter.go:768`, `Verdict.Findings` at `internal/state/state.go:1520`); every function it names exists, so read them by name.
