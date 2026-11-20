# BUG-016 ship notes

## Summary

The gate passed at 3055a0e (`make check`, smoke pass). The tests judge's pass at bfa8928 holds for this head: no commit outside `docs/work-items` since its verdict, so `/code-review` did not run. T-038 AC-2's test now checks the pilot as its `docs(T-038)` commit filed it (D-108).

Test plan: `factory gate BUG-016` (`make check`, `make smoke`); `factory evidence BUG-016`.

Gotchas: the full gate takes over ten minutes; run it with a long timeout.

## Not checked

- Nit: the old test required the pilot's file to be added by exactly one commit in the whole history (`git log --diff-filter=A -- <rel>`); `pilotFiled` checks only the docs(T-038) commit that filed it. A later delete and re-add of T-057's file belongs to T-057's own history, which D-108 says a done item's test does not hold.
- Nit: tools/process/bugbunny_test.go:167: the BUG-016 AC-3 subtest runs `pilotFiled` on the clone, not `TestBugbunnySimIsTheFirstAdoptTarget` itself (its `factory status --json` half still reads `root`), so the automated test covers the criterion's "go test … passes on a clone" only through the shared helper; the judge verified the full test on such a clone by hand.
