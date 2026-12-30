---
tests: [cmd/factory-bridge/acceptance_test.go, cmd/factory-bridge/fixture_acceptance_test.go, cmd/factory-bridge/kaneo_acceptance_test.go]
---

The tests build `./cmd/factory-bridge` and run the binary, with `--once` unless said, against real `factory dashboard` processes on two fixture repositories and a fake Kaneo. The names, columns, fields, messages and requests are the plan's contract. `alpha` has `merge: owner` and a run log; `beta` has `merge: self` and none. Both hold a T-1.

- AC-1: `TestAcceptanceT151OnePass`. One pass makes two projects, each with the eight columns in order and exactly the cards expected: title, column, priority, id, state, next step, cost and wait. All eight columns hold a card. A done item with two tries is one card in Needs you naming both; `merge` as the next step is Needs you for alpha and In review or Requests for beta; a wait that began at 23:30 in New York shows the UTC day. An accepted decision has no card.
- AC-2: `TestAcceptanceT151OneCardPerItem`, three cases. (1) Each pass a new process: nothing is written when nothing changed or a commit moved no item; an item begun, a decision accepted and a cleared id each write that card alone; a person's own card, and a copy a person made, are left. (2) 230 items, over Kaneo's 100 a page. (3) A first pass cut after each of its writes in turn, with the answer lost and with the bridge killed: the next pass leaves the same board as a whole one, and the pass after writes nothing.
- AC-3: `TestAcceptanceT151DraggedCard`. Seven cards dragged, one to a column of the person's own and two to Kaneo's archived and planned lists, are back after a pass that writes only their `status`. The origin's refs and commit count, the clone's branches and tree, and the calls that could write through a fake `gh` are as before.
- AC-4: `TestAcceptanceT151NoAnswer`. The loop, at one second, outlives alpha's dashboard and then Kaneo not answering, and catches up. Then `--once` for seven ways a dashboard fails (dropped, 500, 403, a page, half an answer, a hang past `timeout`, not running) and four for Kaneo (dropped, 503, 401, 429 with no `Retry-After`): it exits 1, names the one at fault with its address, leaves those cards and moves the others, and a later pass catches up. A 429 with `Retry-After: 1` is waited for.
- AC-5: no test. It is marked `[tried]`: a person's, after the merge.
- AC-6: `TestAcceptanceT151CostNotKnown`. With no run log, and with an empty one, every card says `not known`. With the log there, each card's cost is the one `/api/state` gives, `$0.00` for an item with no session, and nothing but the costs changes.

Every test also fails when the bridge sends Kaneo a request outside the contract, asks a dashboard for anything but `GET /api/state`, or prints Kaneo's key.

For the build:

- On the base all five fail on `there is no bridge to run`, since the program is the build's to add. They were tried against a throwaway stand-in, not kept: they passed on it, and each of 21 faults put into it one at a time failed at least one.
- `fixture_acceptance_test.go` holds the package's `TestMain` and `bridgeBin`, which builds the binary once per process. The build's own tests here use them.
- The configurations set `requests_per_minute: 60000`, so the bridge must take a value above Kaneo's 100, which is the default key's limit and not every server's.
- The fake's answers follow Kaneo's source at `100a37d` (2.53.0), read again for this. Kaneo's 30 seconds without an answer is not tested, for the time it takes.
- `TestDevelopmentViewNamesEveryPackage` fails on this branch until the build names `cmd/factory-bridge` in the development view.
