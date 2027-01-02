## Summary

`docs/bridge.md` now names T-155 AC-1 where it named the week of T-151 AC-5, and has a short section on adding a repository to a board already running. The note in `docs/architecture/scenarios/T-151.md` says T-151 AC-5 was not run as written. No code changes.

The tests judge passed the branch at fe336c6 with no findings. The branch has no commit of its own outside `docs/work-items` since then, so neither `/code-review` nor the acceptance reviewer ran at ship.

AC-1 and AC-2 are `[tried]` and stay open: they are the owner's looks at the board, after the merge.

## Test plan

- Merged `origin/main` cleanly; the runner's `gate` is the run at the shipped head.
- The tests judge ran `make smoke` and `go test -count=1 ./tools/process` at fe336c6, both passing, and checked the new section against `internal/bridge`.

## Owed checks

- AC-1 [tried]: three looks at Kaneo's My tasks with this repository alone on the board.
- AC-2 [tried]: after AC-1, three more looks with kaze-webapp on the board, or a note that it is dropped and why.
