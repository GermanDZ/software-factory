---
judge: spec
verdict: fail
sha: c50eaa51e5f5532de5bf64301a4e7fa6b98e6339
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2 |
| 2 one session's worth | yes | a plan splits it into the adapter field, the renderer and template, and the details section, as the Notes say |
| 3 scope in and out | yes | Scope: changes, not changed, not in scope |
| 4 no open call | yes | Notes draft the adapter field, the words per state, the id placement and the details section; the D-191 supersede is named |
| 5 within the vision | yes | the board is the engine's reader (vision "In scope"); nothing it adds grades or gates |

## Findings

- 1 testable from outside, AC-2: the fixture names an item in the state `shipped`, but `factory board` reads offline (D-191 §3, kept unchanged by the item's Scope) and offline no pull request is looked up, so no item reads `shipped` (D-191 §6; `internal/state/state.go` returns `Shipped` only for a branch with an open pull request found by the lookup), and the same holds for `commented` and `conflicted`; a test cannot place a shipped item on the board, so "waiting to be merged" is unreachable as written. Smallest rewrite: drop `shipped` from AC-2's fixture list (keep done, building, verified, ready, blocked, needs-person, parked) and say in the Notes' words table that shipped, commented and conflicted are listed for completeness but read offline as their branch's work (built or verified, "being checked"); or, if "waiting to be merged" must be shown, name in AC-2 a state the offline reading can reach and the words it gets.
