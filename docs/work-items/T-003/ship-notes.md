# T-003 ship notes

`factory file "<sentence>"` runs the `sf-item` project step and succeeds only when the engine then reads a new item on the base or on a pushed branch named after it. Tests judge passed at 9619648 with no findings. `/code-review` found six points; one is fixed (`File` now fetches before it snapshots known ids, so ids pushed meanwhile are not taken for the session's filing). The fix touches code, so the branch goes back to the tests judge before the pull request.

Test plan run: `factory gate T-003` (make check, green at 050ce89); `go test ./internal/runner ./cmd/factory` after the fix.

Gotchas: none new.

## Not checked

- `filed` returns the first new id (sorted) when several appear: a session files one item by design; a concurrent filer is out of scope.
- A failed session (`runErr`) with an item found still counts as advanced: the engine judges by what git holds, not the session's report (D-003, inception does the same).
- The front-matter id differing from the file name reports "on no branch pushed": an item whose id disagrees with its name is malformed; the message names the id.
- A session that dirties the main checkout is not detected: the engine adds no checks (D-001); the step tells the session to file from its own worktree.
- `factory file add a retry` (unquoted words) is a usage error by design (exactly one quoted sentence, D-035).
