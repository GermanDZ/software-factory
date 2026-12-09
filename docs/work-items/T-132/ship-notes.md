## Not checked

- Important: the open queue on a `merge: self` repository leaves out shipped items that online `factory next` would take first. The board reads offline by D-191 §3 (AC-4 forbids a forge call), so no item reads `shipped`; the queue is `factory --offline next`'s order, as `make roadmap` reads, and AC-3's test compares with `--offline next`. Recorded in D-191 §6; a forge read would break AC-4.
- Nit: a done day is the last commit adding a `+status: done` line anywhere in the item file, not only in its frontmatter; a body line reading exactly `status: done` would date it. Only items done now are counted, so this can move a date, never make an item done.
- Nit: a merged row's `#N` is the pull request of the commit that set `status: done`; where `factory done` lands by its own pull request, that is the done PR, not the work PR.
- Nit: `--diff-merges=first-parent` needs git 2.31; the engine already needs 2.38 (`merge-tree --write-tree`), so no older git runs it.
