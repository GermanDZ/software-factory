# T-074 ship notes

## Not checked

- Nit: `docs/architecture/development-view.md` "Known limits" still lists an attempt whose engine re-read fails being missing from the run log (BUG-003), which d9f1e30 fixed; outside T-074's scope, left for its own item.
- Nit: the optional replay of the race at 57b7e6f (`go test -race` in a scratch worktree) was not run; the defect line was checked with `git show 57b7e6f:internal/runner/runner.go`.
