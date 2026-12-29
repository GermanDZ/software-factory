# Ship notes: T-134

## Summary

The development view's `Package dependencies` section holds one allowed-imports table, and a test in `tools/process` compares it with `go list` for every package of the module (AC-1 unlisted import fails, AC-2 listed-but-unmade import fails). The tests judge passed at 7885f5c with no findings; no commit outside `docs/work-items` since, so `/code-review` and the acceptance reviewer did not run. Base merge was a no-op (up to date).

## Test plan

- `make check` (TEST_P=8 TEST_PARALLEL=8): green, including `tools/process`.

Gotchas: none new.

## Not checked

- Nit: none left; the tests verdict listed no findings.
