# T-031 ship notes

## Not checked

- An item at `needs-owner` with no branch (a spec `owner` verdict on the base) reads next `sf-judge-owner`, but `runner.pick` takes only items with a branch or `ready`, so `factory run` does not pick it; `factory step <ID>` does. The same known limit as a branchless `questioned` item.
- `make check` in this worktree timed out in `cmd/factory` (Go's 10-minute default) while the packages ran in parallel; alone, `go test -count=1 ./cmd/factory` passed in 396s. The slow tests were there before this item (`TestPR` 123s, `TestGate` 44s); the new ones take about 11s.
- `/code-review` (low) on `origin/main...HEAD` reported no findings; nobody else has reviewed it yet.
- `factory step D-NNN` was not run for real on this repository: it would spend an opus session.
