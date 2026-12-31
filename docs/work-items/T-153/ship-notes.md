# T-153 ship notes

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

AC-7 is the owner's try, after the merge.
