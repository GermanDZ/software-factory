## Summary

Ship of T-132 (`factory board`). Origin/main merged clean (already up to date). The item read `verified` at ad477ff and no commit outside `docs/work-items` has landed since, so `/code-review` and the acceptance reviewer did not run; the tests judge's pass (no findings) holds for this head.

Test plan: `make check TEST_P=8 TEST_PARALLEL=8` green except `tools/testtimes`, a timing test that failed once under the load of the parallel run (quick package measured 8.9s against slow 2.3s) and passed alone on rerun (`go test -count=1 ./tools/testtimes`); `make lint build` green. AC-5 is `[tried]` and stays open for a person after the merge.

Gotchas: `tools/testtimes` is load-sensitive when run inside a full `make check` at `TEST_P=8`.

No pull request template exists in the repository.

## Owed checks

- AC-5 [tried]: run `bin/factory --fetch board --out /tmp/board.html`, open it in light and dark and compare with `make roadmap`.

## Not checked

- Important: the open queue on a `merge: self` repository leaves out shipped items that online `factory next` would take first. The board reads offline by D-191 §3 (AC-4 forbids a forge call), so no item reads `shipped`; the queue is `factory --offline next`'s order, as `make roadmap` reads, and AC-3's test compares with `--offline next`. Recorded in D-191 §6; a forge read would break AC-4.
- Nit: a done day is the last commit adding a `+status: done` line anywhere in the item file, not only in its frontmatter; a body line reading exactly `status: done` would date it. Only items done now are counted, so this can move a date, never make an item done.
- Nit: a merged row's `#N` is the pull request of the commit that set `status: done`; where `factory done` lands by its own pull request, that is the done PR, not the work PR.
- Nit: `--diff-merges=first-parent` needs git 2.31; the engine already needs 2.38 (`merge-tree --write-tree`), so no older git runs it.
