# BUG-052 ship notes

## Summary

`factory log --outcomes` now counts a pull request as merged as opened when no commit after it opened changed the work: a commit that is not a merge and touches a file outside `items_dir` (D-249). A commit the clone does not hold counts as a change. `--json` keeps `commits_after_opening` and adds `work_commits_after_opening`.

At ship, origin/main was already in the branch, and the branch has no commit outside `docs/work-items` since the tests verdict at 368ba6b, so no `/code-review` or acceptance reviewer ran again.

Test plan: `make check` at 9ae9ed6 passed (tests, `-race` on `internal/runner` and `internal/state`, build).

Owed checks: None. No criterion is marked `[tried]`, and each is covered by a test over a real git clone.

Gotchas: on a loaded machine `make check` can run past the Bash tool's 600 s limit, so wait for it before ending the session.

## Not checked

- Important (the review's; read from the code, not reproduced): a `git log` that fails on a pull request's commits, as in a treeless partial clone whose lazy fetch fails or a damaged object store, ends `factory log --outcomes` with git's error and no table. Left: the report's other git reads end it the same way, a clone git cannot read is worth an error rather than a silently low number, and AC-3 is about a commit the clone does not hold, which is handled.
- Nit: the item's table (29 of 32, 12 of 13, 72 of 72) was not recomputed with the new count. It needs `gh` on three repositories, which this session may not run.
- Pre-existing: the forge gives the first 100 commits of a pull request, so one with more under-counts its later commits (D-025, D-249).
