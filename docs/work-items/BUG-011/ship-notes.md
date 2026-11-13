## Summary

With a forge, a branch saying `done` with no pull request now reads as before ship (verified, or built when no verdict covers the head), so the runner no longer logs such a ship as advanced. The tests judge passed eac96ff with no findings; no branch commits outside `docs/work-items` since, so `/code-review` and the acceptance reviewer were not run again here.

Test plan: `factory gate BUG-011` (make check and smoke pass at cdddf10); `factory state` reads verified.

Gotchas: a dependency on an item done only on its branch still reads done (see Not checked).

## Not checked

- A dependent of an item done only on its branch still reads that dependency as done (`Of` reads `dep.Status` from the overlaid branch item): this predates BUG-011, which already treated a dependency with an open pull request as done; making dependencies follow the derived state is a later item.
- A branch whose latest pull request merged (an earlier stage on a reused branch) and that then says `done` with no new pull request still reads done: how a merged or closed pull request releases its branch is out of BUG-011's scope.
- A pull request closed unmerged behind a `done` branch still reads done: the item's scope keeps it as the owner's release (D-048 §3); sending it back to ship is a later item.
- A failed pull request lookup, or `--offline`, keeps reading a `done` branch with no open pull request as done, so a ship reread during a forge outage can still log `advanced`: the engine does not guess what the forge did not answer (D-048 §3, gotchas.md).
- A filing branch that files an item already `status: done`, before its filing pull request is open, now reads the item not done with the "no pull request" note: no process files a done item, so it was left.
- The binary test of AC-3 is at the engine (`internal/state`), not `factory status --all`: the derivation is the same code, and the binary's listing of a done item is covered by existing status tests.
