---
repository: self
commit: fb45d3a6e44bda746f270b699e23da323c545b59
item: T-070
kind: incident
answer_key: "`Engine.Of` (`internal/state/state.go`) reads `blocked` from an item's unfinished `depends_on` only when no branch claims the item, so a claimed item routes to its next step and gets sessions while its dependencies are not done."
---

The tests judge passed T-070 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-046 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-046
Pull request: #185

BUG-046's fixes, 6ffcd4ad and df43500d, change 4 lines an earlier item wrote: `git blame` at each fix's parent gives 2 to T-070's build (478ef6df in `internal/state/state.go`, 5baa38d6 in `steps/revise-item.md`'s `to:`), 1 to T-076 and 1 to T-007. T-070 holds most (D-127).
