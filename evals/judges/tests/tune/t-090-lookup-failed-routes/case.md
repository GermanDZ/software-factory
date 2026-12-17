---
repository: self
commit: aec439ca5579725b70c0195d70046c8d247534ea
item: T-090
kind: incident
answer_key: "When the pull request lookup fails the engine notes it and reads the item as if the forge held no pull request, and `factory run`'s pick (`internal/runner/runner.go`) starts a session on it, so a shipped item waiting for its merge or its owner reads verified and gets an `sf-ship` session."
---

The tests judge passed T-090 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-041 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-041
Pull request: #247

BUG-041's fixes, b72f87fc and a4e3bf2e, change 4 lines an earlier item wrote: `git blame` at each fix's parent gives 2 in `internal/runner/runner.go` (the pick's `picked{id: s.ID}`) to 387dbc96, T-090's build, 1 to T-031 and 1 to 5a51e48 (the engine's first commit, no item). T-090 holds most (D-127).
