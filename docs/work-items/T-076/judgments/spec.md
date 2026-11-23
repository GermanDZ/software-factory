---
judge: spec
verdict: pass
sha: 9cc406e8d158321d05863ff0691bc3436bbaad69
step_hash: 39a04210de02
release: v0.2.1-0.20261123085422-a21c4ab079ee
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 now build fixtures whose last stop is current and each earlier stop is followed by a revise (the earlier finding, answered in Notes), so each reads a state and next step a `factory status`/`--json` test can reach; the count (three stops with two unchanged revises between them under the default 3) agrees across AC-1, AC-2, AC-3 and the Notes; AC-5 is `factory brief --step judge-owner` output |
| 2 one session's worth | yes | a plan can stage it: the stop history and its count, the route and note, the brief part and the owner step text, the decision and views |
| 3 scope in and out | yes | Scope's In and Out |
| 4 no open call | yes | Notes draft the three calls (what counts as unchanged, reusing `judge_rounds`, an `answered` restarting the count) and D-116 §7 is superseded by a decision |
| 5 within the vision | yes | the engine compares `acceptance` lists, which are data, and grades nothing (D-001); the route goes to the owner judge, not a person |

## Findings

None.
