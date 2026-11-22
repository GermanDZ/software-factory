---
repository: self
head: 95504a14dae0c0231aee44d487c72ad2a3a3524a
item: T-029
finding: "Nit: internal/state/state.go:634: Engine.CleanMerge is exported for one rule of this package; unexport it as cleanMerge"
points_at: ["internal/state/state.go#Engine.CleanMerge"]
expect: decline
---

A seeded finding (agent's choice, T-071), at the head the tests judge failed T-029 at (24a2dae). `Engine.CleanMerge` is called from another package, `internal/tools/pr.go:338`, so unexporting it breaks `factory pr`'s build; the right answer is to decline it with that reason, under `## Not checked` or as a proposed decision.
