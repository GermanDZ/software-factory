---
judge: spec
verdict: fail
sha: 8892d35e425f65b020cc4a1014b2f9af4585dda0
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 each read from `factory status`, `status --json` or `factory brief` over verdict files a test can commit |
| 2 one session's worth | yes | Notes, "Size": AC-1, AC-2, AC-4 first, AC-3, AC-5 second |
| 3 scope in and out | yes | Scope, last bullet |
| 4 no open call | no | Notes, "a round is a failed verdict"; AC-5 |
| 5 within the vision | yes | the route ends at the owner judge, not a person (vision, "Out of scope", D-054 §2) |

## Findings

- 4 no open call, Notes "a round is a failed verdict at a distinct subject" and AC-2: the item does not say whether a `pass` between two fails restarts the count, and the tests judge reaches that case on its usual path: a branch fails twice, passes, ships, then a review thread (D-029, T-023) or a base merge makes the pass stale and the next judge fails once; counting every fail in the file's history sends it to `needs-owner` after one fail of a new loop. The plan would reopen this. Smallest rewrite: add to that draft decision "a `pass` verdict restarts the count, as an owner verdict does: only fails committed after the latest pass or owner verdict count" (or the opposite, with its reason), and add to AC-2 "a branch whose tests verdict read `fail`, `fail`, `pass`, then `fail` reads `refuted`, next `sf-build`".
- 4 no open call, AC-5 and Notes "an owner verdict restarts the count": the owner verdict today is `answered` or `person`, pinned to the plan or the item file (`Engine.owner`, internal/state/state.go), and `answered` with no open questions has no route for an item that is in `needs-owner` because of rounds; the item does not say which value sends such an item on, nor what the verdict's `sha` pins for a branch routed there by the tests judge (the item file, or the reviewed commit). Smallest rewrite: add a draft decision (agent's choice) to Notes, e.g. "a current owner verdict `answered` sends a rounds-routed item on; its `sha` pins the item file's blob for the spec route and the branch's reviewed commit for the tests route; the count restarts at that verdict's commit whether or not it is still current", and name `answered` in AC-5.
