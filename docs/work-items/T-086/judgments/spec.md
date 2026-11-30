---
judge: spec
verdict: pass
sha: 045b32a41941b7d142071e8164fe30b61d51cb61
step_hash: 39a04210de02
release: v0.2.1-0.20261130095228-9d4a66f2e1d3
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 count the git processes a command starts, through a logging `git` wrapper first on `PATH`, against a constant read at 9d4a66f (which exists); AC-3 is a timing target, marked `[tried]` with how to try it, as D-152 §2 requires |
| 2 one session's worth | yes | kind feature, so a plan splits it into T-085's stages 3 (fixtures from `gitfixture.Copy`) and 4 (repeated git starts within a command), each one build |
| 3 scope in and out | yes | Scope names the packages and the commands; leaves out running fewer packages (D-105) and any test on elapsed time (D-152 §2) |
| 4 no open call | yes | Notes record the kind, counting starts rather than seconds, the threshold of half, which commands, how to count, and what the plan does when a command cannot reach half without breaking "An engine is a snapshot" (`docs/architecture/process-view.md:239`): it names the reachable count, and breaking the invariant is a decision first |
| 5 within the vision | yes | a faster gate for the factory's own sessions; nothing changes the vision's scope or measures |

## Notes for the plan

The baseline 9d4a66f already includes T-062's halving of `status` and `next`, so AC-1 asks for a second halving. If the plan's profile shows a command cannot reach half, the item's Notes say the plan names the count it can reach and why. AC-1 or AC-2 then has to be rewritten to that count before the build, so the tests judge does not fail a criterion the plan has already said cannot be met.
