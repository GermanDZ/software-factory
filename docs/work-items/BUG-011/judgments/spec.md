---
judge: spec
verdict: fail
sha: 021af76b5ac96b646ab63ac368e3f56824b12ca2
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | Notes, second draft decision; AC-1 |
| 5 within the vision | yes | |

## Findings

- 4 no open call, Notes second draft decision: it says `factory done`'s commit moves the head so a tests verdict from before it no longer covers it and the item reads built, and that "`sf-ship` then re-runs the judge"; both are wrong in the code. `OwnWorkUnchangedSince` (`internal/state/state.go:892`) ignores commits that touch only `items_dir` (`OnlyItemsChangedSince`, and the `:(exclude)` diff at line 912), so a `factory done` plus `ship-notes.md` commit leaves the item verified; and built's next is `sf-judge-tests` (`nextStep` line 56, `next()` line 1043), not `sf-ship`, which never runs the tests judge. A build that follows the note expects built, then has to pick between AC-1's `sf-ship` and the graph's `sf-judge-tests`, and that choice is not written down anywhere. Smallest rewrite: replace the note with "the tests verdict keeps its coverage rule: `factory done` and `ship-notes.md` touch only `items_dir`, so a verdict that covered the head before ship still covers it and the item reads verified, next `sf-ship`; if the branch's own work changed since the verdict, it reads built, next `sf-judge-tests` as today."
- 1 testable from outside, AC-1: "with next `sf-ship`" is stated unconditionally, but the state before ship that the second Note names is verified only when a passing tests verdict covers the head; with the tests judge on and no current verdict, the item reads built with next `sf-judge-tests`, so a test with that fixture can't hold the criterion as written. Smallest rewrite: add to AC-1's condition "and a passing tests verdict covers its head (commits since it touch only the items directory)", or change "with next `sf-ship`" to "in the state it read before ship (verified with next `sf-ship`, or built with next `sf-judge-tests` when no current tests verdict covers the head)".
