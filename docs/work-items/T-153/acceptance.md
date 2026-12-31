---
tests: [cmd/factory-bridge/board_acceptance_test.go, cmd/factory-bridge/kaneo_acceptance_test.go, cmd/factory-bridge/steer_fixture_acceptance_test.go]
---

The tests are in `cmd/factory-bridge/board_acceptance_test.go`. They run the built `factory-bridge --once` against real `factory dashboard` processes on fixture repositories, or an answer of the same shape served, and a fake Kaneo, and read each card's place, State, Next step, assignee and labels. The other two files are the shared fakes, extended.

- AC-1: `TestAcceptanceT153FourColumnsAndBacklog`, three cases. (1) `alpha` and `beta` in new projects: Kaneo's four columns by name and slug, no request to a column's route, each card's place, and a second pass that writes nothing. (2) Every state of D-288 §2 and one the bridge does not know, each with no wait and with every kind of wait, under both values of `merge`: the state alone decides, but for a `done` row that waits. A row no longer listed goes to Done. (3) Columns a person deleted are made again with Kaneo's names, Done as final; one they made again themselves is used.
- AC-2: `TestAcceptanceT153WaitsAreAssigned`, five cases. (1) The real repositories: who is assigned, what My tasks would list, and a decision accepted. (2) Every kind of wait, in every place, and its end; another's assignment kept, waiting or not; the assignee cleared before a move and set after one. (3) No account named, or an empty one: no assignee is written or cleared. Only blanks: exit 2. (4) A refused account: one line and one request for each repository, exit 1, all else written. (5) A pass cut short after each of its writes, assignments and labels included, is finished by the next.
- AC-3: `TestAcceptanceT153DoneToTry`, two cases. (1) `alpha`'s T-5 with two tries open, then one, then none, by records on the base. (2) With a discussion that waits, alone or beside a try, `person` or `owner`; tries in the queue's order.
- AC-4: `TestAcceptanceT153BacklogLabels`, four cases. (1) `alpha`'s blocked and parked items, one unblocked on the base, a person's label kept. (2) Each state's label; swaps; the bridge's three names on its own cards alone and exactly so written; a workspace label's own colour kept; a label already gone when it is detached. (3) 330 labels on two pages of cards. (4) A refused label costs neither the card nor its move.
- AC-5: `TestAcceptanceT153WhereTheBoardAsks`, two cases. (1) Over three passes: a card in To Do is one request; one in Backlog for ten days, or in any other column, none, until moved to To Do. A `ready` item's card moved to Backlog is one pull request and goes back until the merge. A claimed item and an unlisted account are answered on the card. Blocked items' cards ask nothing, also once unblocked, even after a person dragged one away and back. (2) With nobody listed nothing is asked.
- AC-6: `TestAcceptanceT153ABoardMadeBefore`: a project as the old bridge left it, once with its names and once with some a person's. Each card's new place, the same cards, people's own cards untouched, the names given back, eight columns still, and a second pass that writes nothing.
- AC-7 is a person's try: no test.

For the build:

- On the base every case fails by its assertions. Where `assignee` is configured, that is today's bridge exiting 2 on the unknown key.
- The tests were tried against a throwaway stand-in, not kept: they passed on it, also under `-race`, and each of 36 faults put into it one at a time failed at least one, one of them only after AC-6 was tightened.
- The fake Kaneo now answers `PATCH /task/{id}` with 400, as 2.53.0 does. So most of T-151's and T-152's tests, and some of `bridge_test.go`, fail from this commit until the build changes the bridge's requests and their old column names. With only names, slugs and a done item's State and Next step changed, all of them passed on the stand-in.
- In those tests' `card`, a card in Backlog has the Column `planned`, the status itself.
- What the fakes gained was read in Kaneo's source at `v2.53.0`, and the plan's session ran it. `PUT /column/reorder` is still there, since Kaneo has it; AC-1 and AC-6 fail when it is used.
- Not tested: the wording of the guide and the scenarios, and Kaneo's roles beyond the two refusals.
