---
repository: self
commit: 61ece66530f04c24c11ae1fff69ae66d5593e4bc
item: T-046
kind: incident
answer_key: "`pushFiled` (`internal/runner/runner.go`) takes every id the engine reads after an item step's session and did not read before it as the session's filing, so an item a person creates meanwhile in another worktree of the same clone is pushed and given a pull request."
---

The tests judge passed T-046 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-020 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-020
Pull request: #188

BUG-020's fixes, 2ee5dd6d and 442339d4, change 13 lines an earlier item wrote: `git blame` at each fix's parent gives 12 in `internal/runner/runner.go` (`pushFiled` and its `known` test) to e8b2657c, T-046's build, and 1 to T-041. T-046 holds most (D-127).
