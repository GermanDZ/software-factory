## Not checked

- Important: the line at `--max` picks with the run's skip set, as the item's Scope says, so an item that stuck in this run is not named and a run whose only work left is stuck items prints `no item needs a session`, though a new run (empty skips) would retry them. AC-2 requires that output for two stuck items; changing it is a revision of the item, not this build.
- Nit: on a paused base the `--max` line still says `run again to go on`; a new run would wait for resume first. The extra pick fetches but does not read the pause file.
- Nit: `factory run --max 0` (or negative) now prints `--max 0 steps run; <ID> next …` with no step run; the CLI does not validate `--max`, which is outside this item's scope.
- Nit: the runner change (bdb7914) and its process-view update (ccf24c8) are separate commits; both are on this branch and merge together.
