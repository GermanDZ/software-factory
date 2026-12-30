---
judge: spec
verdict: pass
sha: a0da8bd7f351f8a74d5ac9b49ae97cfe2cafe7bb
step_hash: 95d10e9d3084
release: v0.4.2-0.20261229210253-23b2b7454037
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1: the note under the printed table and `split` in `report.json`, both of which `TestJoinedSessionSplits` already reads with the sessions faked |
| 2 one session's worth | yes | one read in `hasPlan` (`tools/replay/run.go:333`) and one test case |
| 3 scope in and out | yes | `## Scope` names both; the score's own read of origin is left out by name |
| 4 no open call | yes | reading the clone alone, and waiting for BUG-057, are drafted in Notes; D-258 §4 stands |
| 5 within the vision | yes | a benchmark tool's report; the engine and the steps do not change |

## Findings

None.
