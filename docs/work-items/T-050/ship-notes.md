# T-050 ship notes

## Summary

Observe mode (`observe: [tests, spec]`, D-126): an observed judge's current verdict routes as a pass, its findings go to the pull request's `## Observed judge: <judge>`, and `log --outcomes` reports how it held. The base merged cleanly (already up to date); `make check` is green. The tests judge passed this head (9e32666, verdict at 0b7e1d6) and no commit outside `docs/work-items` has landed since, so `/code-review` and the acceptance reviewer did not run. Round 1's Important finding (inception and kaze `observe` line) and its Pre-existing smoke finding were fixed in 9e32666; the smoke one needs no item.

## Test plan

`make check` (lint, every test, build) after merging origin/main.

Gotchas: the spec verdict reads current past `done` only through `Engine.SpecCurrent`; a ship that hand-edits the item beside its done commit makes it read not current.

## Not checked

- Nit: `internal/outcome/observed.go`: `ObservedRows` reads which judges were observed from the adapter at each merge, but where the verdict lives (`items_dir`) and what counts as work (`bookkeeping`) from today's adapter, so a repository that moved `items_dir` since an older merge counts that merge for no judge. Left: no repository here has moved `items_dir`, and the T-049 VERIFIED table it sits beside reads the same way (D-125 §3).
- Nit: AC-3's brief half is tested through `brief.Build` for the ship's and the build's step (`--step build`) on a `verified` item, not on a `commented` item with a review thread as the plan suggested; the threads part never reads a verdict, so the build's brief text is the same either way.
