---
repository: self
commit: 523a1635c30543b1a30c57bd6a45087bad14802c
item: BUG-026
kind: incident
answer_key: "`factory run` (`internal/runner/runner.go`) picks an item, and at `--max` names the item it left through `nextPick`, without reading the started lines another live run in the same clone wrote, so two runs start paid sessions on one item in one worktree."
---

The tests judge passed BUG-026 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-039 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-039
Pull request: #238

BUG-039's fixes, 8f78d94b and b783c111, change 9 lines of `internal/runner/runner.go` and `internal/runner/start.go` that an earlier item wrote: `git blame` at each fix's parent gives 5 to 6c9de594 (BUG-026's build: `endAtMax` and `nextPick`), 2 to T-032 and 2 to T-090. BUG-026 holds most (D-127).
