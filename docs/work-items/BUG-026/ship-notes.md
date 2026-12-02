## Summary

`factory run` now prints one line when it ends at `--max`, naming the limit, the next item and its next step (or `no item needs a session`). Verified head: the tests judge passed 523a163; no commits outside `docs/work-items` since its verdict, so `/code-review` was not run and the acceptance reviewer was not started. The base merge was already up to date (the fetch failed offline, so origin/main is the local ref).

## Test plan

`make check` green at this head (lint, every test, build).

Gotchas: the line at `--max` uses the run's skip set, so stuck items are not named (see Not checked).

## Not checked

- Important: the line at `--max` picks with the run's skip set, as the item's Scope says, so an item that stuck in this run is not named and a run whose only work left is stuck items prints `no item needs a session`, though a new run (empty skips) would retry them. AC-2 requires that output for two stuck items; changing it is a revision of the item, not this build.
- Nit: on a paused base the `--max` line still says `run again to go on`; a new run would wait for resume first. The extra pick fetches but does not read the pause file.
- Nit: `factory run --max 0` (or negative) now prints `--max 0 steps run; <ID> next …` with no step run; the CLI does not validate `--max`, which is outside this item's scope.
- Nit: the runner change (bdb7914) and its process-view update (ccf24c8) are separate commits; both are on this branch and merge together.
