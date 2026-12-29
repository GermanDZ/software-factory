# T-135 ship notes

Summary: `make lint` now runs `go tool deadcode -test ./...` from the `go.mod` pin and fails on any reported function; `items.FilesAt` and `evalcase.ReadArm` (the two it reported) are removed. The tests judge passed 228b472. No commit of the branch outside `docs/work-items` follows that verdict, and `git merge origin/main` was a no-op, so `/code-review` and the acceptance reviewer did not run.

Test plan: `make lint` (gofmt, vet, staticcheck, deadcode) passes. The full `make check` did not finish within the ship session's 10-minute foreground limit, so the runner's `gate` is its record. The judge's run of `tools/process` passed both criteria.

Gotchas: a full `make check` takes longer than a session's foreground limit on a loaded machine; rely on the runner's gate.

## Not checked

- Important: the full `make check` was not completed in this session (time limit); the runner's `gate` runs it.
