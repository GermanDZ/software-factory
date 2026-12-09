# T-108: ship notes

## Summary

`undo` in `internal/tools/claim.go` now reports each git failure on the push-failure path, and the message says what was kept, with git's reason. The tests judge passed 16b5ccc. No commit outside `docs/work-items` has come since, so `/code-review` was not run again. `make check` is green after merging origin/main (already up to date). The pull request template does not exist, so none is filled.

Test plan: `make check TEST_P=8 TEST_PARALLEL=8`.

Gotchas: AC-2's test relies on the files ref backend (see Not checked).

## Owed checks

None: no criterion is `[tried]`.

## Not checked

- Pre-existing: the setStatus and commit failure paths (`internal/tools/claim.go` around :169 and :181) still discard undo's result, so a cleanup that fails there is not reported; the item's scope leaves them, and its notes name a later item for them.
- Nit: when the worktree step fails, `branch -D` fails too, because the worktree still has the branch checked out. The message gives both of git's reasons, and git's deletion reason names the worktree, so the shared cause can be read from it; left as it is.
- Nit: a `worktree remove --force` that fails partway may have deleted some files, yet the message says "kept". The criterion asks for "kept" with git's reason, and git's reason says what failed.
- Nit: the kept-branch and kept-worktree wording gives no remedy. The criteria fix the cleanup clause only, and the push-failure wording otherwise stays as BUG-030 left it.
- Nit: AC-2's test makes `branch -D` fail with a `refs/heads/<branch>.lock` file, which only the files ref backend honours. Under reftable the deletion would succeed and the test would fail. Today's git defaults to files.
- Nit: scenario 12 does not quote the two AC-3 subtests, because their names are built with `"…"+name+"…"` and `tools/process/scenarios_test.go` matches literal names only.
- Review rule R-3 (helper prefix): `undoRepo` in `claimundo_test.go` follows the package's convention for the part after `claim` (`pushGit` in `claimpush_test.go`), so the rule holds.
