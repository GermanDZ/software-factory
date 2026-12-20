# BUG-051 ship notes

## Summary

The 429-wait test formats its expectation in Madrid's zone, and a new test re-runs the zone-reading runner tests under `TZ=UTC` (D-242). The tests judge passed at 08760ef with no findings. No commit outside `docs/work-items` since that verdict, so `/code-review` and the reviewer agent did not run.

## Test plan

`make check` after merging origin/main (already up to date): green.

Gotchas: a new zone-reading test in `internal/runner` must be added to `zoneTests`.

## Owed checks

None: no criterion is `[tried]`.

## Not checked

- Nit: nothing checks that `zoneTests` (`internal/runner/zone_test.go`) is complete. A new test in `internal/runner` that builds a time in `time.Local` or formats with `MST` is re-run under `TZ=UTC` only once someone adds it to the list; the gotcha says so. A scan of the package's sources for those uses was left out: two of the uses sit in helpers (`studyRepo`, `walkRepo`) several tests call, so a scan would need call-graph reading to name the tests, and the item's scope asks for a named list. Re-running the whole package under UTC instead would double its time in every gate.
- Nit: while the UTC child runs, `internal/runner` runs the child's tests beside its own, up to twice the package's `-test.parallel`; the two children run one after another, never at once.
