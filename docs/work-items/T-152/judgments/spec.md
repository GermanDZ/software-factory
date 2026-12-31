---
judge: spec
verdict: fail
sha: 0da1e37a6b4817877ad2042b7993a23761978319
step_hash: 95d10e9d3084
release: v0.4.2-0.20261230230407-335b42dfc84e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1: decision cards with no issue, and what counts as a reply; AC-6 where discussions are off |
| 2 one session's worth | yes | large, but a plan can split it: the relay, the dashboard's routes, starting the step |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-5: budgets and a stuck reply; AC-3: a paid `factory file` |
| 5 within the vision | yes | D-272, accepted by the owner, covers the two-way bridge |

## Findings

- 4 no open call, AC-5: the Notes say a started step keeps to the adapter's budgets "as `factory run` does", but AC-5's list of when none starts leaves the budget out, and `factory step` does not read it: the hourly, daily and account limits are checked only in `Run`'s loop (`internal/runner/runner.go:1095` to `:1135`). Built to AC-5, the bridge would spend past them. Add to AC-5: "and none while the adapter's budgets or usage limits leave no room for it".
- 4 no open call, AC-5: nothing says what happens after a started step fails. The reply is still owed, so each later pass would start another paid session on the same comment; `factory run` avoids this by leaving a stuck reply until a new comment (D-277 §5, `internal/runner/discuss.go:89`), and `factory step` does not. Add to AC-5: "a step that ended stuck is not started again until a new comment, and the card says so".
- 4 no open call, AC-3 against AC-6: with no `inbox:`, `/request` runs `factory file` (`internal/dashboard/steer.go`, `request`), a paid session that needs a model login and writes a line in the clone's run log. AC-3 has the bridge call it for every repository, while AC-6 says that by default it starts no step, and the guide says a clone that receives a copied log must run none (`docs/bridge.md`, The clones). The Notes settle only how a pass waits for it, not whether it may start. Draft the decision in the Notes and put its result in AC-3, for example: "where the inbox is off, only for a repository whose configuration lets the bridge start sessions; elsewhere the card says the request was not made, and why".
- 1 testable from outside, AC-6: where the adapter has no `discussions: true`, which is the default and this repository today, no run ever answers, so "waits for the next `factory run`" is false and "that run's reply reaches the card" cannot happen. Begin AC-6 with "with discussions on in its adapter", and add what the card says when they are off, for example: "with discussions off, the comment is relayed and the card says no session will answer it". `/api/state` has no field for this today, so say in the Notes that the plan adds one or reads it another way.
- 1 testable from outside, AC-1: the first sentence covers a decision's card, but the second opens an issue only for "the card's item". A proposed decision usually has no issue, so a comment on its card has no stated outcome. Rewrite as "When the card's item or decision has no open issue, the bridge opens one marked as its discussion, so the inbox files nothing for it", and say the same in Scope.
- 1 testable from outside, AC-1: "each reply on that issue" does not say whose. The issue also holds comments the owner writes on GitHub, comments by people who are not trusted, and the factory's own `factory:covered` and `factory:shipped` markers; a test cannot tell which must appear on the card. Rewrite as "each reply of the factory in the answer form (`factory: answer`, `question`, `proposal` or `applied`) appears once on the card", and say in Scope whether the owner's own GitHub comments are shown there too.

## Beside the verdict

Not a reason for the fail: where the bridge starts the steps and no `factory run` is active, a change agreed under `merge: self` stays an open pull request, since only a run's pass or `factory merge <ID>` merges it (D-282 §1). The Notes could say so.
