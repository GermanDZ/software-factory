# BUG-047 ship notes

## Summary

A sandboxed session no longer writes `$HOME/.claude.json*` (denied; the real file is read) and gets its own `GOCACHE` and `GOMODCACHE` under its temp directory, seeded through a file proxy on the operator's module cache (D-222). The tests judge passed 4067bd0; no commit outside `docs/work-items` since, so `/code-review` and the acceptance reviewer did not run here. Merging origin/main was a no-op.

Test plan: `make check` at the head; the judge's per-criterion runs (AC-1 to AC-5) are in its verdict.

Gotchas: the session's empty module cache sends toolchain switches and unsummed modules to the network (see Not checked).

## Not checked

- Important: the real `claude` running with `.claude.json` unwritable is not under test. A test would need the operator's login and would spend money. It was tried by hand once on 2026-12-18 with CLI 2.1.352: exit 0, file unchanged (D-222 §1).
- Important (review): the session's empty module cache sends a toolchain switch and a module whose sums `go.sum` lacks to the network, because the file proxy holds no checksum database. Left as a documented cost in D-222's Consequences and the gotcha, with no seeding of the sumdb or toolchains. Copying the operator's sumdb cache into every session adds start-up cost and is a design call beyond this item. A sandboxed adapter lists `proxy.golang.org` in `session.network`.
- Important (review): a `GOPRIVATE` or `GONOPROXY` module skips the file proxy and is cloned again, which the sandbox's `~/.ssh` denial blocks. Documented in D-222's Consequences, not built: seeding private modules needs a credential decision outside this item.
- Important (review): `@latest`, `go get -u` and `go mod tidy` resolve from the operator's cached version list, which can be older than the real proxy's. Documented in D-222's Consequences and the gotcha. Exact-version fetches only would mean seeding the module cache instead of a proxy, a larger change.
