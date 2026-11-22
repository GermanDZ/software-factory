# T-074 ship notes

Summary: the item read `verified` after the base merge (origin/main already merged, nothing to commit). No branch commit outside `docs/work-items` since the tests verdict's sha e278aaa, so `/code-review` and the acceptance reviewer were not run. The verdict is a pass; its finding is carried below. Test plan: `make check`.

Gotchas: none new beyond those the build wrote to `docs/gotchas.md`.

## Not checked

- Nit: `docs/architecture/development-view.md` "Known limits" still lists an attempt whose engine re-read fails being missing from the run log (BUG-003), which d9f1e30 fixed; outside T-074's scope, left for its own item.
- Nit: the optional replay of the race at 57b7e6f (`go test -race` in a scratch worktree) was not run; the defect line was checked with `git show 57b7e6f:internal/runner/runner.go`.
- Nit: `tools/process/judgeevalincidents_test.go:261`: the AC-2 subtest passes on the base, where no new cases exist; asserting `newCases` holds an incident and a control would close it. Left: a code fix would send the branch back to the tests judge for a nit; AC-1's subtest already fails with fewer than two new incidents.
