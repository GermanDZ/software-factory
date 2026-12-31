# T-149 ship notes

## Summary

With `discussions: true` in the adapter, a trusted comment on an item's or a decision's open GitHub issue becomes a `reply-owed` row. `sf-discuss` writes one reply (answer, question or proposal), `factory discuss` posts it, and `factory run` answers before any other work and holds an item while its discussion is open. It is off by default, and this branch does not turn it on here.

The tests judge passed the branch at 2440f55. A second ship then merged origin/main, which had gained `factory-bridge` (T-151). That merge had one conflict, in `internal/dashboard/view.go`, resolved by keeping both sides. The gate then failed: the bridge's test wants a column for every state and knew none of the three discussion states, which are never a card's row. The test now skips them, and a card waiting on a discussion says `To answer:` with the issue's link. The tests judge then passed the branch with these commits at f66fc76. origin/main holds nothing newer and no commit outside `docs/work-items` follows that verdict, so this ship ran no `/code-review` and no acceptance reviewer. The verdict's four findings are all `Nit` (the same four as the first round's) and are left unfixed: each is in a view, a comment, test helper names or the cost of a retry after a refused post, none breaks a criterion, and a fix outside `docs/work-items` would cost another tests round. None is `Pre-existing`, so nothing was filed.

## Test plan

- The tests judge's runs at 2440f55 and f66fc76: the evidence rows for AC-1 to AC-4 and AC-6, `make smoke`, and the `steps`, `tools/process` and `internal/adapter` tests, all passing (`judgments/tests.md`).
- `make check` through the base's `tools/gate/gate.sh`, run after the merge's conflict and the bridge fix.

## Owed checks

- AC-5 `[tried]`: after the merge, turn discussions on in this repository's adapter (a pull request of its own, the owner's to merge, D-254), comment on a real item's issue with something ambiguous, answer what comes back, and check that each reply takes the whole thread into account and the last one proposes the exact change.

Gotchas: a session resumed after the forge refused a post writes the same reply again, although the file is still in the discussion's worktree and the next step would post it with no session.

## Not checked

- Nit: the plan's check by hand against this repository's real issues (the listing's time under 10 seconds, and a real thread in a brief) was not run, since a session holds no `gh` credentials. AC-5's try covers it.
- Nit: two `factory` processes of one clone that take the same reply within the same moment can still collide: the hold is read again right before the discussion's worktree is replaced, but between that read and the other's start line (one `git worktree add`) nothing locks it. Items have the same window (BUG-039).
- Nit: the step by hand, `factory step <ID> --step discuss`, answers the lowest-numbered issue that owes a reply; an id with several takes one call each.
- Nit: an `asked` discussion on a decision that is not `proposed` or `judged` gets no card on `factory-bridge`'s board: the dashboard lists it in the queue with no item row, and the bridge makes cards from items.
- Nit: when the dashboard cannot read the discussions, a card that waited on one leaves "Needs you" until a later pass reads them; the bridge prints the dashboard's note and does not hold the card.
