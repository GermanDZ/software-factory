---
judge: spec
verdict: fail
sha: e604e53c30d90922517909d8a7cde5d998ba802e
step_hash: 39a04210de02
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope |
| 4 no open call | no | AC-1, AC-2 |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, AC-1: the outcome a user sees when the forge refuses is not stated, only "nothing is merged"; today a failed `gh pr merge` returns an error (non-zero exit), while the tool's contract (`internal/tools/merge.go:16`, "a pull request it does not merge is not a failure: it says why and exits 0") says otherwise, so a test cannot tell which output is right; add the line it prints and the exit code, e.g. "…refuses, and `factory merge` prints `merge: the pull request's head moved past <sha>; not merged`, exits 0, and nothing is merged".
- 4 no open call, AC-1: whether a forge refusal is a "not merged" answer (exit 0) or an error is a call a build would reopen; state it in AC-1 as above, or draft it in Notes as the agent's choice.
- 3 scope in and out, Scope: the item does not say which merge paths it covers; `factory merge` also merges a decision's pull request (`internal/tools/merge.go:111-140`, which already compares the head to the clone's ref) and fast-forwards under `forge: none` (`mergeNoForge`); add to Scope whether the base fetch and `--match-head-commit` apply to the decision path and to `forge: none`, e.g. "In scope: the item and decision pull requests under a forge, and the fetch before the state under `forge: none` too" or name them out.
- 4 no open call, AC-2: what `factory merge` does when the fetch fails (no network, no remote) is not said; add to AC-2 or Notes whether it stops with an error and merges nothing, or reads the clone's refs as they are and goes on, e.g. "a fetch that fails stops it with the fetch's error and nothing is merged".
