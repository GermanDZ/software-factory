---
repository: self
commit: 2f754adf355ca9a67bfee841beb09af711237013
item: BUG-039
kind: incident
answer_key: "`factory run` (`internal/runner/runner.go`) keeps the items it leaves, a stuck one included, only in the skip map one `Run` makes, so the next run starts sessions on an item that ended stuck though nothing about it has changed."
---

The tests judge passed BUG-039 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-040 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-040
Pull request: #303

BUG-040's fixes, 0793e604 and ba84dadb, change 19 lines of `internal/runner/runner.go` that an earlier commit wrote: `git blame` at each fix's parent gives 6 to b783c111 (BUG-039's build, its `r.recordStep(entry)` lines), 3 to 83792b2 (the first runner, no item), 2 each to T-014 and T-110, and 1 each to T-058, T-033, BUG-003, T-035, BUG-008 and BUG-012. BUG-039 holds most (D-127).
