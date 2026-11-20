# T-067 ship notes

## Summary

The tests judge passed 55fe3e8 with no findings; no commit outside `docs/work-items` since, so `/code-review` did not run here. Gate passes at the head, smoke passes. Test plan: `make check` through `factory gate`. Gotchas: the brief goldens are origin/main's output at 2047821 (see Not checked).

## Measured

`factory --offline status --all` on this repository (159 remote-tracking refs, 2026-11-19), with a logging `git` first on `PATH` and `/usr/bin/time -p`:

| binary | git processes | `git diff --name-only <base>...<branch>` | wall time | output |
|---|---|---|---|---|
| `origin/main` 2047821 | 328 | 312 | 2.78 s | |
| this branch | 91 | 76 | 0.92 s | byte for byte the same |

The 76 diffs left are branches whose copy of their item is not the base's current blob, mostly merged filing branches whose item the base moved on since (D-106, Consequences).

## Not checked

- Nit: `cmd/factory/statustest/branchblob_test.go` compares a brief whole only until T-067 is done in the history, then up to its `## The step` (`bbDone`); reason: the goldens are origin/main's output at 2047821, and a later step-text change would otherwise fail a test it cannot regenerate.
- Nit: the 76 remaining diffs (merged branches whose item the base changed after the merge) are not taken by this item; a later one can compare against the merge-base's blob or prune merged branches, which the item put out of scope.
