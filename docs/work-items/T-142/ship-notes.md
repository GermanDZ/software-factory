# T-142 ship notes

Summary: no code change. The fix landed on main in df43500d (BUG-046); AC-1 confirmed at this head: `go test ./internal/environ -count=20` passes, and `make check` is green after merging origin/main (already up to date). The tests judge passed at 4498968 and no commits outside `docs/work-items` came since, so `/code-review` and the acceptance reviewer did not run.

Test plan: `go test ./internal/environ -count=20`; `make check`.

Gotchas: none.

## Owed checks

None: no criterion is `[tried]`; nothing changes what a user sees.

## Not checked

None.
