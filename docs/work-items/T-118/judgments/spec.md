---
judge: spec
verdict: pass
sha: b8baa71e9136496735ff90a8453d724f46762053
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..6 each name one printed line, file or exit a command test (cmd/factory/statustest/decisions_test.go's form) can assert; the blind text in AC-1 is asserted by the absence of status, `Accepted by` and verdict |
| 2 one session's worth | yes | three flags on `factory decisions` over the existing reader `state.Engine.OwnerCalls` (internal/state/judged.go:34) plus a first-version read of each decision |
| 3 scope in and out | yes | Scope: the three flags and the sheet's form in; routing out |
| 4 no open call | yes | seed and blind text drafted in Notes; the plan can settle the small leftovers (an existing sheet at `--out` overwritten or refused, AC-4's output when b is 0) |
| 5 within the vision | yes | a read-only report by string equality; the engine grades nothing and routes nothing differently (D-001, D-170) |

## Findings

None; every finding of the last verdict is answered (AC-1..6, Notes).
