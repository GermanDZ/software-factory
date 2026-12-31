# T-153 ship notes

## Summary

The bridge now shows the board in Kaneo's four columns and Backlog, assigns what waits on a person to the account `kaneo.assignee` names, labels Backlog's cards, and writes each field of a card through a route the released Kaneo 2.53.0 has (D-290, D-291).

At the ship, `origin/main` merged cleanly (it brought only decisions and T-154's item) and the tests verdict at 0e75a36 holds for this head. No commit of the branch outside `docs/work-items` follows that verdict, so `/code-review` was not run again, and no acceptance reviewer runs where the tests judge does.

The verdict's one Nit, the garbled comment on `Assignee` (`internal/bridge/config.go:33`), is left: it changes no behaviour, and a change to it would send the branch back to the tests judge.

## Test plan

- The tests judge's run at 0e75a36: AC-1 to AC-6 pass and are red on the base, `make smoke` passes.
- The build's trial on a real Kaneo 2.53.0, below.
- The gate and the smoke at the shipped head are the runner's, after this session.

Gotchas: the fake Kaneo agrees only with what its writer read; try a changed request on the release (`docs/gotchas.md#testing-an-adapter-or-a-fake-forge`).

## Owed checks

- AC-7: on the operator's board, delete the four empty columns the guide names (`docs/bridge.md`, "A board made before T-153"), and say whether My tasks shows what waits on you, and nothing else, without opening a card.

## Tried on a real Kaneo

The release 2.53.0 (tag `v2.53.0`, `784f16f`) with PostgreSQL 16.16, by the recipe in `docs/gotchas.md#testing-an-adapter-or-a-fake-forge`, and answers of a dashboard's shape served to the bridge:

- A board filled by the bridge of `origin/main`, then one pass of this one with an assignee: each card in its new place, three names given back, eight columns still, the assignee and labels right. A second pass changed no card and added no line to a card's history. My tasks listed the two that waited and nothing else.
- Waits ended and begun, labels swapped, `Done` deleted and made again as final.
- An unknown account, and a bridge whose own account is a Member: one line, exit 1, the cards written.
- 156 labels on one page of cards: read over two pages, and a pass with nothing changed left them as they were.
- A listed person's move to Backlog asked for the parking once and went back; their card in To Do was one request over two passes, their card in Backlog none.

## Not checked

- Important: when Kaneo refuses one field of a card, a title for one, the fields after it, the assignment and the label of that card are not written in that pass, nor in a later one while it is refused. Left: a refused card was given up the same way before, the bridge names it on every pass and exits 1, and Kaneo refuses such a new card whole anyway.
- Important: an assignment a person makes after the pass listed the cards, and before it reaches that card, can be replaced. Left: every field is written from the board as it was read (D-278 §3), reading each card again would double the requests, and the window is long only on a first pass. The guide says so.
- Nit: a card that a decision already made keeps for a question does not get the issue's link in its description, which stays as it was. The reply is copied to the card with its link where `relay_from` is set.
