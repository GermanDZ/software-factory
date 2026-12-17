---
judge: spec
verdict: fail
sha: 40c48c52a4e113367653ffb67b85e0e12dc8f80e
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2 |
| 2 one session's worth | yes | a plan can split it: adapter fields and AC-3/AC-4, then the write fence, then the network fence |
| 3 scope in and out | no | Why, Scope |
| 4 no open call | no | AC-1, AC-2, Notes |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, AC-2: it does not say the sandbox is on, so read alone it claims every session, sandboxed or not, is held to `session.network`, which AC-3 contradicts; begin it "With `session.sandbox: true` and `session.network: [<host>]`, …" as AC-1 does.
- 4 no open call, AC-2 and Notes: the drafted mechanism cannot meet AC-2 as written. `sandbox-exec` filters by address and port, not host name, and `bwrap` only cuts the network whole (`--unshare-net`); a host allowlist needs a filtering proxy the runner starts and points the session at (`HTTPS_PROXY`), with everything else denied. Draft that call in Notes (proxy started by the runner, its lifetime, what a client that ignores the proxy gets), or narrow AC-2 to what the wrappers can do, and say which.
- 4 no open call, AC-1 and AC-2: what the session itself must reach is unrecorded, and a later session would reopen it at the first run. `claude` writes its session files under `~/.claude` (the runner keeps them, T-124) and needs the Anthropic API host; `go` and `make check` write `GOCACHE`, `GOMODCACHE` and `TMPDIR` and fetch from the module proxy. Draft in Notes which paths are writable besides the worktree and the clone's git directory (the temp dir, Go's caches, Claude Code's own directory, or redirected into the worktree) and whether the runner adds the API host to `session.network` itself or the adapter must list it; and add to AC-1 "and a session that runs `make check` in its worktree still passes" or the like, so the fence is not met by a sandbox no step can work in.
- 3 scope in and out, Why and Scope: the Why names reading the operator's SSH keys, cloud credentials and other repositories, but no criterion fences reads and Scope does not say reads stay open. Either add a criterion (a command that reads a file under `$HOME/.ssh` fails with the sandbox on) or say in Scope that reads are not fenced in this item and why (exfiltration is held by the network fence), naming the later item if one is meant.
- 3 scope in and out, Why: `internal/runner/runner.go:1492-1495` no longer holds `lockedOut` and `credentialVars` (now `runner.go:1952-1955` and nearby); cite them by name, not line, so the reference does not go stale.
