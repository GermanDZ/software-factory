# BUG-053 ship notes

`TestProxyStop` now asks the proxy's own listener whether it is closed (`Accept` returns `net.ErrClosed`), not whether a dial of the port is refused, so a parallel test's fork holding a copy of the descriptor no longer fails it (D-255). The change is in `internal/sandbox/proxy_test.go`; `Proxy` itself is unchanged. `docs/gotchas.md` records the trap.

`/code-review` and the acceptance reviewer did not run at ship: the tests judge passed the branch at a5d682d with no findings, and no commit outside `docs/work-items` came after it. Merging `origin/main` was a no-op.

Test plan: `go test -count=1 -v -run 'TestProxyStop' ./internal/sandbox` passed at ship (`TestProxyStop` and both `BUG-053 AC-1` subtests). The runner's `gate` runs the gate and the smoke after this session.

Gotchas: a dial that succeeds after `Close` does not prove the listener is open while the process forks.

## Not checked

- Nit: the failed run of 2026-12-28 was not caught in the act; a fork holding the descriptor is the cause that fits and reproduces, not one observed in that run.
