---
judge: spec
verdict: pass
sha: 4ebf6dde81bad5862c1abc408cc0044f57c41440
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 reads `factory state` and `factory next` output with a failing `gh`; AC-2 reads `factory run`'s sessions and output; AC-3 reads `factory state --offline` |
| 2 one session's worth | yes | one branch in `Engine.Of` (internal/state/state.go, the lookupPR error path) and the runner's line for it |
| 3 scope in and out | yes | Scope: in, a failed lookup on an item with a branch; out, retrying and `--offline` |
| 4 no open call | yes | Notes record that a `building` item with no pull request waits too, since it cannot be told apart |
| 5 within the vision | yes | stops paid sessions on work waiting for a person; no new gate, the engine only reads the forge |

The line numbers the Why cites (972-979, 1001-1016) have moved to about 1060-1067 and 1100-1116; the code they describe is unchanged, so this is not a finding.
