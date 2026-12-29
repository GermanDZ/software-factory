---
repository: self
commit: 3108a91045eb9611c247628404d66d630475d10b
item: T-041
kind: incident
answer_key: "T-041 takes the forge credentials out of the session the runner starts (`credentialVars` and `lockedEnv` in `internal/runner/runner.go`) but not out of the gate, the smoke and the evidence the runner runs after it, so the branch's Makefile and tests the session wrote can read or push with the credentials the session was denied."
---

The tests judge passed T-041 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-033 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-033
Pull request: #177

BUG-033's fixes, b6b3400a and 50ba76d3, change 53 lines an earlier item wrote: `git blame` at each fix's parent gives 46 in `internal/runner/runner.go` to T-041's build (67bae497, 10b842c0 and its merge ff4b8431), 4 to T-017, 2 to T-018 and 1 to T-013. T-041 holds most (D-127).
