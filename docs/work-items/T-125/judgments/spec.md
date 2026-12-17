---
judge: spec
verdict: pass
sha: 59e20a21d3451aa97f460311f3b2d4548aa5c30a
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-3 each read the arguments the fake `claude` received (the runner's tests already start one, e.g. `internal/runner/env_test.go`); AC-1 now names the sources excluded and `--strict-mcp-config`, AC-2 a worktree settings file, AC-3 the `CLAUDE.md` text or file |
| 2 one session's worth | yes | one change to the argument list at `internal/runner/runner.go:1719-1743` plus the CLI checks the Notes name |
| 3 scope in and out | yes | Scope: the session's arguments in, `CLAUDE.md` and the plugin directory kept; the OS sandbox (T-126) out |
| 4 no open call | yes | Notes draft the call (no setting source, `local` only as the fallback AC-1 then names, `CLAUDE.md` by `--append-system-prompt-file`) with the checks the build runs first |
| 5 within the vision | yes | the runner is vision.md's "Runs sessions"; the change narrows what a session may do and adds no gate |

## Findings

None. The previous verdict's two findings are answered: AC-1 now says which sources the arguments name, and the Notes record how `CLAUDE.md` reaches the session once `project` is dropped.

For the build, not a finding: dropping the `user` source also drops anything the operator's user settings supply to a session (an `apiKeyHelper`, env); the runner passes no MCP servers today (no `mcp` in `internal/runner`), so `--strict-mcp-config` with no `--mcp-config` loses nothing. The build's run against the installed CLI will show whether sessions still authenticate.
