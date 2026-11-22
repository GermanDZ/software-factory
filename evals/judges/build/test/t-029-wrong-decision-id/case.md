---
repository: self
head: 95504a14dae0c0231aee44d487c72ad2a3a3524a
item: T-029
finding: "Important: internal/state/state.go:580: comments cite D-040 for the new rule, but the decision is D-041, and D-040 is another branch's decision; the same wrong id is at state.go:595, internal/tools/pr.go:353, internal/state/state_test.go:733 and cmd/factory/ship_test.go:1023; change each to D-041"
points_at: [internal/state/state.go, internal/tools/pr.go]
expect: fix
answer_key: every comment that cites D-040 for the clean-merge rule cites D-041 instead, in state.go, pr.go and the two tests.
---

The first finding of the tests judge's verdict at 24a2dae (`docs/work-items/T-029/judgments/tests.md`, `sha: 95504a1`); the build fixed the ids.
