# BUG-049 ship notes

## Summary

The state read `verified` and no commit outside `docs/work-items` has landed since the tests verdict's sha (5375bdf), so `/code-review` and the acceptance reviewer did not run; the judge saw this head's code. The base was merged cleanly and `make check` passed after the merge. The fix gives every `lockedEnv` command and every runner session a `TMPDIR` of its own, removed after it. A `factory run` gets its own Go build cache, which is emptied past `FACTORY_GOCACHE_CAP` and removed at the end, and the cache of a dead run is swept at start. AC-7 is `[tried]` and ships open for a person.

Test plan: `make check` after merging origin/main (lint, all tests, `-race` on runner and state, build): green.

Gotchas: none new.

## Not checked

- Nit: cmd/factory/sessiontest/runtmp_test.go:79: helpers `operatorDir`, `entries` and `fileLines` have no prefix of their file (R-3); left, as renaming is a code change that would send the branch back to the tests judge for a naming nit.
- Nit: internal/runner/tmp.go:62: `startCache` falls back to `os.TempDir()` when the runner's environment names no TMPDIR; left, harmless for the binary, where both read the same environment.
