---
judge: spec
verdict: pass
sha: 6fba9eea4e0b6160730784cf06d477eca779e909
step_hash: 39a04210de02
release: v0.2.1-0.20261206112256-123946df34f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 loads an adapter and reads its limit or its error; AC-2 and AC-3 run `factory run` on a fixture and read the first session, the printed waits line and the exit; AC-4 is marked `[tried]` with how to try it, on this repository's live queue after the merge |
| 2 one session's worth | yes | one adapter field, one branch in the runner's pick (`internal/runner/runner.go:908-924`), one decision and the views; the count reads rows `state.Engine.All` already derives (`internal/state/state.go:1925-1952`) |
| 3 scope in and out | yes | Scope's Changes and "Not part of this item" (no waiting on the queue, no row ages, no status, dashboard or inbox change) |
| 4 no open call | yes | Notes draft each call: in-flight items go on, `try` and `needs-person` rows count together and `needs-owner` does not, "adds to the queue" is `items.Item.Tried()`, the run ends rather than waits, decisions picked as today, the key's place; and what the build's decision must say against D-001 |
| 5 within the vision | yes | the vision keeps `factory run` pacing itself to the adapter's budgets in scope; this is one more adapter limit on which item a run starts, `status`, `next`, `brief` and `step` unchanged, and the line goes on with items that add no try, as the out-of-scope line on stopping for a human asks |

## Findings

None.
