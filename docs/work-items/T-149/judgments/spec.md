---
judge: spec
verdict: fail
sha: 06bae97b71e06d2877d1ff249c78d28f17c36921
step_hash: 95d10e9d3084
release: v0.4.2-0.20261230191958-b92d0e8db9ca
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, and AC-4 with it: the factory's own marker comments are trusted and not in the answer form |
| 2 one session's worth | yes | large, but the Notes name the split: the rows first, then the step |
| 3 scope in and out | no | AC-2 lets `factory: applied` be posted; Scope leaves applying to T-150 |
| 4 no open call | no | AC-2 and AC-4: which of two rows `factory step <ID>` runs; AC-4 and AC-6: whether a waiting discussion counts in `person_queue` |
| 5 within the vision | yes | the engine, the runner and GitHub as a forge are in scope; the hold is the runner's pacing, not a gate |

## Findings

- 1 testable from outside, AC-1 and AC-4: read literally, the outcome is wrong for the factory's own comments. The inbox posts `factory:covered <ID>` ("Filed as …", `internal/runner/inbox.go:211`, `:236`) and `factory pr` posts `factory:shipped <ID>` ("Shipped in …", `internal/tools/forge.go:87`) with the operator's account, so both are trusted and neither is in the answer form. Every open issue that ends on one would owe a paid reply nobody asked for, and a shipped comment after a `factory: question` would lift AC-4's hold. Add to AC-1: "a comment the factory posted with its own marker (`factory:covered`, `factory:shipped`) is no one's comment: it owes no reply and does not change what the comment before it owes, and an issue with no other trusted comment has no row". Say in the Notes how a person's comment that carries the marker and also asks something is read, since D-272 §1 has a person link a decision's issue with that marker.
- 3 scope in and out, AC-2: it accepts "one of the four forms", which includes `factory: applied`, while Scope gives this item `answer`, `question` and `proposal` and leaves applying to T-150. As written, a session could tell the owner a change was applied when nothing was. Rewrite as "whose first line is not `factory: answer`, `factory: question` or `factory: proposal`", and say in Scope that `applied` is read as an answer form here but posted only from T-150.
- 4 no open call, AC-2 and AC-4: one id can have two rows with a session step each, the item's own and `sf-discuss`, and the item does not say which one `factory step <ID>` runs. AC-2 says "on that row", AC-4 says "`factory step <ID>` by hand still runs", and `brief.Build` takes a bare id's step from the item's own state. Name the command in AC-2 (for example `factory step <ID> --step` with the discuss step, the bare id staying the item's own step), and draft the call in the Notes.
- 4 no open call, AC-4 and AC-6: a discussion waiting on the owner is a third kind of row that waits on a person, and the item does not say whether it counts toward the adapter's `person_queue` (`state.WaitsOnPerson` counts `try` and `needs-person`, D-164 §2) or in the vision's 1-in-5 measure. AC-6 says only that the queue does not hold a reply back. Draft the decision in the Notes, as D-088 did for `try` rows, and state its visible result in AC-4: whether an open question makes `factory run` hold a ready item with a `[tried]` criterion.
