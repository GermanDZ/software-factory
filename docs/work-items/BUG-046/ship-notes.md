# BUG-046 ship notes

Summary: a claimed item with no work and an unfinished dependency now reads `blocked` (D-206); work already started keeps its state. The tests judge passed a700b79; no branch commit outside `docs/work-items` since, so `/code-review` did not run here. Origin/main merged clean (already up to date).

Test plan: `make check` green after the merge.

Gotchas: the judge's nit on `docs/architecture/scenarios/1.md:12` (the blocked guarantee now also covers a claiming branch with no work) is left rather than fixed, since a fix outside `docs/work-items` would send the branch back to the judge for a wording change.

## Not checked


- Nit: `runner.PassPath` (`internal/runner/estimate.go:67`) prices a `blocked` item from `judge-spec` on, so a claimed branch that already holds a spec verdict and a plan, which read `planned` before, is now priced two steps high while it waits; the estimate is a floor that nothing routes on, and it is right again once the dependency is done (D-206, Consequences).
- Nit: a current owner verdict `person` on a claimed item with no work and an unfinished dependency now reads `blocked`, leaving the person's queue until the dependency is done; chosen on purpose in D-206 §5, for the owner judge to accept or supersede.
- Pre-existing: `TestLocked` (`internal/environ/locked_test.go`) failed about one run in five: its generator draws a nil env about once in 400 inputs, which `Locked` reads as the process's environment (`environ.Of`) while the property built its expected list from the nil input. Fixed in this branch's first commit, since it turned `make test` red.
