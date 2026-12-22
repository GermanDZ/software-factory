# BUG-052 ship notes

## Not checked

- Important (the review's; read from the code, not reproduced): a `git log` that fails on a pull request's commits, as in a treeless partial clone whose lazy fetch fails or a damaged object store, ends `factory log --outcomes` with git's error and no table. Left: the report's other git reads end it the same way, a clone git cannot read is worth an error rather than a silently low number, and AC-3 is about a commit the clone does not hold, which is handled.
- Nit: the item's table (29 of 32, 12 of 13, 72 of 72) was not recomputed with the new count. It needs `gh` on three repositories, which this session may not run.
- Pre-existing: the forge gives the first 100 commits of a pull request, so one with more under-counts its later commits (D-025, D-249).
