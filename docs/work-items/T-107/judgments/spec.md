---
judge: spec
verdict: fail
sha: 5204fecb5523306a381d2a096182d39b1f5a76f0
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope |
| 4 no open call | no | Scope, Notes |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, AC-1: it does not say which run is checked (the claim that lost the push race, or a later rerun) nor what output counts as naming the holder, and "not only a suggestion to run claim again" reads as a change to the push-failure message, which Scope leaves out; rewrite as one outcome, e.g. "AC-1 In a `--single-branch` clone, `factory claim <ID>` run when the origin already holds the item's branch prints `claimed: <branch>` naming that branch, and makes no branch, worktree or push of its own."
- 3 scope in and out, Scope: "the engine's branch reading" is in scope but no criterion covers it (e.g. `factory status` or `factory state <ID>` in a `--single-branch` clone reading the item as claimed); either add an AC-2 for it or move it to what the item leaves out.
- 4 no open call, Scope: how claim reaches the origin's item branches is left open (fetch an explicit refspec into `refs/remotes/<remote>/`, ask with `git ls-remote` as D-173 already does after a failed push, or widen the clone's `remote.<name>.fetch` config, which changes the user's clone for good); draft the choice in a Notes section as the agent's choice, naming that claim does not rewrite the clone's git config unless that is the call.
