---
judge: spec
verdict: pass
sha: 5783f87467aba5b9e9014beea80a4386846c9b86
step_hash: 39a04210de02
release: v0.2.1-0.20261130195052-2fda2f79fb7a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 reach `factory sweep`'s output, exit code and a fixture's worktrees and local and origin refs; AC-3 now names `--max 3` for the two-step run, so the three lines follow from `for steps < max` (`internal/runner/runner.go:673`) and the `no item needs a session` break (`:713`); AC-4 reaches the output, the run log and the adapter file; AC-5 is `[tried]` on this repository's own clone and origin, which no fixture holds |
| 2 one session's worth | yes | a plan can stage it: `factory sweep` (AC-1, AC-2), then `commands.sweep` in `factory run`'s round, this repository's adapter and the views (AC-3, AC-4) |
| 3 scope in and out | yes | Changes now name origin `docs/<ID>-file` branches (AC-1, AC-5); "Does not change" leaves out `factory step`, unmerged and parked items, worktrees outside the worktrees directory, scratch trees, the merge tool and kaze's adapter |
| 4 no open call | yes | the origin deletion is answered by the owner judge (`judgments/owner.md`) and drafted as a decision in Notes; swept-whole-or-kept-whole, origin filing branches, a git failure after the checks, command not tool override, never stopping the run, never forcing, every round, and what "merged" means are each drafted (agent's choice) |
| 5 within the vision | yes | an opt-in adapter command and a deterministic tool; it grades nothing and adds no gate (D-001, D-007, D-018) |

## Findings

None. Every finding of the earlier verdict (`sha: d850f4e`) is addressed: AC-3 names its `--max`, origin filing branches are in scope, AC-2 states the whole-or-none rule, and the owner question is answered in Notes.
