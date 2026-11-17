---
judge: spec
verdict: fail
sha: c7465e78e46b7840b4dc1a95804926dbe20349f9
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | Notes, Scope (offline / failed lookup) |
| 5 within the vision | yes | |

The rule itself is sound and read from git alone: the cited lines (`state.go:270` claim, `:299` preferWork, `:449-460` the done/parked switch) match the code, AC-1 to AC-3 are each one outcome a state test with a fake `LookupPR` and a runner test can reach, and the three draft decisions close the main calls.

## Findings

- 1 testable from outside, AC-4: "`factory status --json` on this repository's own items reads the same states and nexts as at the base" has no fixed reference a test can reach: "as at the base" can be read as "as the base's item files say" or "as the binary built from the base reads", and this repository's items change with every merge, so no test pins it; replace that half with a fixture outcome, e.g. "a pushed branch that forked after the base's last change to the item, or an item `pending` on the base with an old branch, reads the same state and next as before the change", or move the self-check to the plan's evidence and keep AC-4 to the `forge: none` case.
- 4 no open call, Scope/Notes: the rule turns on "no open pull request carries the branch", but the item does not say what happens with a forge when the forge was not asked (`--offline`) or the lookup failed, which D-048 §3 decided explicitly for its own case ("the engine does not guess"); "offline reads beyond what --offline already says" leaves the build to choose between the base's `done`/`parked` and today's branch reading; add a draft decision (agent's choice) to Notes naming which one wins when the forge gave no answer, e.g. "with no answer from the forge the stale rule applies as with `forge: none`, and the note says the pull request was not checked", and an AC or a line in AC-1 for it.
