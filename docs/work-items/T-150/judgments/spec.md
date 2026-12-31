---
judge: spec
verdict: fail
sha: 53ea39ac775387f79c45b9d81c191467b0bd76c0
step_hash: 95d10e9d3084
release: v0.4.2-0.20261230230407-335b42dfc84e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2: the next step it names is not the one the engine gives where a spec judge runs |
| 2 one session's worth | yes | large, but a plan can split it by where the item stands |
| 3 scope in and out | yes | the four places are D-272 §4's; what is left out is listed |
| 4 no open call | no | AC-2: an open pull request with an unnamed criterion reads shipped; a change to built work that adds no criterion is not covered |
| 5 within the vision | yes | the edits and merges are the runner's, on GitHub; D-272 is accepted by the owner |

## Findings

- 1 testable from outside, AC-2: "an item with a plan and no work then reads next `sf-plan`" is false where the spec judge runs, this repository included. The agreed edit changes the item's blob, so the spec verdict is stale, and once the plan is gone `Engine.spec` (`internal/state/state.go:1903`) gives `sf-judge-spec`, with `observe: [spec]` too, since the stale case comes before the observed one. Rewrite as "then reads `claimed`, with no plan in force: next `sf-judge-spec` where the spec judge runs, else `sf-plan`".
- 4 no open call, AC-2 and the Notes' draft on a changed criterion's number: a new number makes the item read `building` only while no pull request is open. With one open, `Engine.openPR` (`internal/state/state.go:1694`) takes an unnamed criterion for a stage of several and reads `shipped`, next `sf-ship` under `merge: self`, which runs the gate again and may merge the item without the agreed criterion. Add to AC-2 "with its pull request open or not", and draft in the Notes how that item is kept from reading `shipped` (for example the engine tells a criterion added after the pull request opened from a stage still owed, or the pull request is released), since the number alone does not do it.
- 4 no open call, AC-2: it covers built work only when a criterion changed. An agreed change to the scope or notes alone, a criterion removed, or a changed `[tried]` criterion (left out of `Missing`, `it.Untried()`) leaves every criterion named and the tests verdict current, because `OwnWorkUnchangedSince` ignores `items_dir`, so the item ships the old work after a `factory: applied`. Say in AC-2 what such an item reads next, for example "an item with work and any agreed change to its criteria or scope reads next `sf-build`", or name the changes that need no build, and draft the call in the Notes.
