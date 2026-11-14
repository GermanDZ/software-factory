# T-031 ship notes

Summary: the gate passed at 5cc0a45 (make check and smoke). The tests judge passed df8aa37 with no findings; no commit outside `docs/work-items` since its verdict, so ship ran no `/code-review` and no reviewer. Test plan: `factory gate T-031`, `factory evidence T-031`.

Gotchas: `cmd/factory` tests take about 4 minutes in a full `make check`; run with a long timeout.

## Not checked

- An item at `needs-owner` with no branch (a spec `owner` verdict on the base) reads next `sf-judge-owner`, but `runner.pick` takes only items with a branch or `ready`, so `factory run` does not pick it; `factory step <ID>` does. The same known limit as a branchless `questioned` item.
- `make check` in this worktree timed out in `cmd/factory` (Go's 10-minute default) while the packages ran in parallel; alone, `go test -count=1 ./cmd/factory` passed in 396s. The slow tests were there before this item (`TestPR` 123s, `TestGate` 44s); the new ones take about 11s.
- `/code-review` (low) on `origin/main...HEAD` reported no findings; nobody else has reviewed it yet.
- `factory step D-NNN` was not run for real on this repository: it would spend an opus session.
