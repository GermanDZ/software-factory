---
judge: spec
verdict: fail
sha: 01caa75033874041992f98219b64b2ab9e2de014
step_hash: 95d10e9d3084
release: v0.4.2-0.20261230191958-b92d0e8db9ca
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | a plan can split it: the pass against a fake Kaneo, failures and costs, the guide and views |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-1 against the Kaneo note: which items get a card |
| 5 within the vision | yes | D-272's consequences have this item say so at the hosted dashboard line |

## Findings

- 1 testable from outside, AC-1: every card must carry "how long it has waited", but the engine gives `waiting_since` only on needs-person and try rows, nil on every other (`internal/state/state.go:152`, held by T-089 AC-2's test), so for a ready, building or done item, or a proposed decision, no test can say what the card should show; "waiting on someone" may also be read as qualifying the items or only the decisions. Rewrite the end as: "carrying its id, exact state, next step and cost, and, when it waits on a person, the date it began to wait, as `/api/state` gives it", and say which decisions get a card (for example, each decision row `/api/state` lists).
- 4 no open call, AC-1 and the Notes on Kaneo's limits: AC-1 asks for a card for each item, while the note lets the plan leave out items done long ago; a plan that does so fails AC-1. Settle it as a draft decision in the Notes and put the rule in AC-1, for example "a card for each item that is not done, and for each done within the last N days or with a try waiting", and say what becomes of a card whose item passes that age.
- 1 testable from outside, AC-1: a done item with a `[tried]` criterion waiting is a done row in `items` and one or more `try` entries under the same id in `queue` (`internal/dashboard/view.go`, `readView`), and AC-2 allows one card per id, so "the column its state maps to" does not say whether it sits in Done or Needs you. Add to AC-1: "an item with a try waiting is one card, in Needs you, naming each criterion to try".

## Beside the verdict

Not a reason for the fail: AC-5 asks for a week's run after the merge, and the vision's measure wants each try row closed under 7 days from the merge (D-162), so this row will pass it. D-162 only has such a row read, never acted on; a shorter try, such as five days, would avoid it.
