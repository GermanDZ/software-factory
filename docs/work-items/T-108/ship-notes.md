# T-108: ship notes

## Not checked

- Pre-existing: the setStatus and commit failure paths (`internal/tools/claim.go` around :169 and :181) still discard undo's result, so a cleanup that fails there is not reported; the item's scope leaves them, and its notes name a later item for them.
- Nit: when the worktree step fails, `branch -D` fails too, because the worktree still has the branch checked out. The message gives both of git's reasons, and git's deletion reason names the worktree, so the shared cause can be read from it; left as it is.
- Nit: a `worktree remove --force` that fails partway may have deleted some files, yet the message says "kept". The criterion asks for "kept" with git's reason, and git's reason says what failed.
- Nit: the kept-branch and kept-worktree wording gives no remedy. The criteria fix the cleanup clause only, and the push-failure wording otherwise stays as BUG-030 left it.
- Nit: AC-2's test makes `branch -D` fail with a `refs/heads/<branch>.lock` file, which only the files ref backend honours. Under reftable the deletion would succeed and the test would fail. Today's git defaults to files.
- Nit: scenario 12 does not quote the two AC-3 subtests, because their names are built with `"…"+name+"…"` and `tools/process/scenarios_test.go` matches literal names only.
- Review rule R-3 (helper prefix): `undoRepo` in `claimundo_test.go` follows the package's convention for the part after `claim` (`pushGit` in `claimpush_test.go`), so the rule holds.
