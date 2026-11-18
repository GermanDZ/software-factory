# T-059 ship notes

Summary: `t.Parallel()` on the 157 top-level tests that touch no process-wide state; 34 stay serial. No assertion changed. The tests judge passed 454a900; no commit outside `docs/work-items` since, so `/code-review` was not run. Gate and smoke pass; full `go test ./...` took about 165s for the slowest package (cmd/factory), against 366s before.

Test plan: `factory gate T-059` (`make check` plus smoke).

Gotchas: a test that calls `t.Setenv`, directly or through a helper, must not be parallel (the testing package panics); see `docs/gotchas.md#writing-tests`.

## Not checked

- Nit: the tests judge's verdict carries no Nit or Pre-existing lines; nothing is carried over.
