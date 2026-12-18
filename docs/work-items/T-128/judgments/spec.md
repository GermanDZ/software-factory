---
judge: spec
verdict: pass
sha: cccac40a1cc003d0d62a58117e0a2a887472b672
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4: each is a report's rows, a case repository's commits and files, or the report's labels, reachable with the sessions faked as the Scope says |
| 2 one session's worth | yes | a tool beside `tools/bench` and ten pinned cases; a plan can stage the case builder (AC-2, AC-3) apart from the report and arms (AC-1, AC-4) |
| 3 scope in and out | yes | Scope: the tool and ten cases in; a real run, the owner's, out |
| 4 no open call | yes | Notes: the draft decision on cases proved by `cmd/factory` tests; the rest are plan-level calls |
| 5 within the vision | yes | vision In scope, "Running this repository's own development through the factory"; the success measures already read from a pinned benchmark (T-016) |

## Findings

None.

## For the plan

Three calls the plan should make and record, none of which blocks it. First, each `cmd/factory/*test` package has its own `helpers_test.go`, so a held-out test file may not compile against a replayed result whose helpers changed; say whether the held-out set carries the merge's helper files with it, and how a test that does not compile counts in AC-1's pass count. Second, `TestBenchmarksAreWellFormed` fails any `benchmarks/<name>/` without `brief.md` and an executable `holdout/run`, so `B=replay` either fits that contract or the contract changes in the same build. Third, `make judge-eval` names its arms `A=`, where AC-4 says `ARM=`; pick one and say why. Like `tools/bench`, the case's working repository should push only to a bare origin in the output directory, never to this repository's forge.
