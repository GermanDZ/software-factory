---
judge: spec
verdict: pass
sha: 953376727839e01dada48d756d017a4995ff20f6
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-6 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | Scope |
| 4 no open call | yes | Notes |
| 5 within the vision | yes | |

The revision answers both findings of the earlier verdict. AC-6 now pins "reads as before" with a fixture (an item `pending` on the base with an old branch; a branch forked after the base's last change to the item), and the plan's `factory status --json` before/after check is evidence, not a criterion. AC-5 and a third draft decision in Notes settle the no-answer forge case (`--offline` or a failed lookup): the stale rule applies as with `forge: none`, and the note says the pull request was not checked; the item gives the reason it departs from D-048 §3. Each criterion is one outcome that a state test with a fake forge lookup, or a runner test, can reach through `factory status`/`--json`, `factory next` and `factory run`. The stale rule ("the base's last commit to the item file is not an ancestor of the branch, and no open pull request carries it") is read from git alone, adds no gate (D-001), deletes no branch (D-054 §2), and keeps the reopened-on-purpose case (AC-3). The cited code (`Engine.claim` and `preferWork` in `internal/state/state.go`, the done/parked switch) matches the item's description. The fix sits within the vision's scope (the engine and its state graph, GitHub and no forge).
