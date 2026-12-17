---
repository: self
commit: eac96ff549aaa89084644fbd142ceac86f6b22ca
item: BUG-011
kind: incident
answer_key: "`Engine.Of` (`internal/state/state.go`) sends an item whose `status: done` is only on its branch back to before ship only when the forge was asked and answered with no pull request, so with the forge not asked or its lookup failed the item reads done with no next step while its pull request may still be open."
---

The tests judge passed BUG-011 at this commit, the `sha:` of its passing tests verdict, and it merged. BUG-021 is the incident, traced by T-117 at origin/main 4e0b30f8.

BUG item: BUG-021
Pull request: #57

BUG-021's fix, 8b621cb8, changes one line of code: the `case it.Status == "done" && !noForge && asked && pr == nil && !baseDone` arm of `Engine.Of`. `git blame 8b621cb8^ -- internal/state/state.go` gives it to f129b5d3, BUG-011's build, so BUG-011 holds every line the fix changes (D-127).
