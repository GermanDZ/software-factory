---
judge: spec
verdict: pass
sha: b6caea6d67d29da87771ba3e4a78ec280279c938
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 each name a command (`factory claim`, `gate`, `pr`, `status --json`) and what it prints, pushes or opens, on a fixture repository with a fake forge |
| 2 one session's worth | yes | a feature with a plan; Notes name three stages (adapter key and per-item base, then claim/gate/pr, then status and done) |
| 3 scope in and out | yes | Scope lists the key, the commands and the unchanged no-field path; "Not in scope" excludes several groups per item, the group's pull request into the default branch, and issue trackers |
| 4 no open call | yes | Notes draft the done rule, where the item file lives, sweep, refusal over fallback and the group ref push; the dependent-on-a-group-item rule has a default and is left to the plan to record |
| 5 within the vision | yes | the adapter contract and the state graph are in scope (vision "In scope"); pushing a branch to the item's own remote is what claim already does, so no D-005 §3 case |

## Notes for the plan

The plan should pin AC-4's "a ref outside `ref`'s form" to a concrete check (D-010 §5's resolution under `refs/remotes/`, after `CheckRef`), and record as a decision whether a `depends_on` on a group item counts done from the group's branch or only from the default branch.
