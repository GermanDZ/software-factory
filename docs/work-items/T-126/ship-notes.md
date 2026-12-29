# T-126 ship notes

## Summary

`session.sandbox: true` runs every session `runner.Step` starts under `/usr/bin/sandbox-exec` (macOS): it writes only in its worktree, the clone's git directory and the runner's short list, reads no credential directory, and reaches the network only through a per-session CONNECT proxy that tunnels `session.network` and the CLI's own hosts (D-217, D-218). A sandbox that cannot start ends `factory step` before any session. The item read `verified` at the head with no commits since the tests verdict (2e9ab80), and the merge of origin/main was a no-op, so `/code-review` and the acceptance reviewer did not run here; the tests judge passed with no findings.

Ship review: the item reads `verified` at 2e9ab80 and no commit outside `docs/work-items` follows the tests verdict (pass, no findings), so `/code-review` and the acceptance reviewer did not run again. The earlier rounds' `Not checked` lines stay below. `docs/work-items/T-126.md` reads `status: done`.

## Test plan

`make check` (`TEST_P=8 TEST_PARALLEL=8`) on the head: green (lint, every test, `-race` on `internal/runner` and `internal/state`, build). The tests judge ran AC-1 to AC-5 against the real `sandbox-exec` and `make smoke`.

The last recorded gate (bb9af16) failed once on `TestASessionPastItsTimeout` (`cmd/factory/sessiontest`, 12.3s against a 10s bound) while the machine was loaded; the test is T-110's, no commit of this branch touches it, and the runner's `gate` runs again after this session.

Gotchas: a sandboxed session's profile matches resolved paths only; see `docs/gotchas.md`, Running sessions.

No pull request template exists in the repository, so there is none to fill.

## Not checked

- Important: a rename gets around two of the profile's denials (`internal/sandbox/sandbox.go`, the auto-memory regex and `worktreeAdmin`). A session can move a directory it built in its `TMPDIR` in as `~/.claude/projects/<new>/memory/…`, or rename its worktree's admin directory under `<git>/worktrees/` and put one in its place whose `commondir` points at a config it wrote. Denying the `projects/<name>` and `worktrees/<name>` entries themselves would also refuse the CLI's project directory and the filing worktree `sf-item`'s steps add and remove. Left as a known limit in D-217's Consequences, for the later items there: a per-runner `CLAUDE_CONFIG_DIR`, and the runner reading the worktree's `gitdir` and `commondir` before its own git runs there.
- Important: `~/.claude.json` stays writable, so a session can add an `mcpServers` entry that the operator's next session run by hand starts outside the sandbox (code review). D-217 already names it as a known limit; a per-runner `CLAUDE_CONFIG_DIR` closes it, a later item.
- Important: the shared `GOCACHE` and `GOMODCACHE` are writable (D-217 §3, the plan's choice, so the machine's caches are shared). A session can `chmod` a module in the cache and change its code, and builds outside the sandbox then use that code, since go checks `go.sum` only on download (code review). The fix is a session-local cache. It belongs to the later item that turns the sandbox on for this repository.
- Nit: the network fence allows every loopback port, not only the proxy's (code review). This is D-218 §3's choice (the repository's tests listen on loopback), written there as a known limit. A local SOCKS or HTTP forwarder on the operator's loopback reaches any host.
- Nit: the real-session check of the plan's Verification (the real `claude` logging in and answering through the proxy, `runner.claudeHosts` confirmed) and `sandbox-exec -f <kept profile> make check` on this repository were not run by the build session. The ship session did not run them either: they spend a real session and need a staged repository. A person runs them before turning the sandbox on for a real repository (the later item).
