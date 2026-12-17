---
judge: spec
verdict: pass
sha: b3960fed10a64503667b342b70eb727ebf9c5e57
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 each name a command of the session and what it does, or what `factory step` says; AC-2 now starts from `session.sandbox: true` |
| 2 one session's worth | yes | a plan can split it: adapter fields with AC-3 and AC-4, the write and read fence (AC-1, AC-5), the proxy and network fence (AC-2) |
| 3 scope in and out | yes | Scope's In and Out; reads beyond the credential directories are out, held by the network fence, a read fence is a later item |
| 4 no open call | yes | Notes draft the wrapper, the filtering proxy and its lifetime, the API host added by the runner, and the writable paths |
| 5 within the vision | yes | the runner and the adapter contract are in scope (vision.md, In scope) |

The earlier findings are all met by the revision. For the plan: the writable paths name `~/.claude` "as the runner keeps it"; Claude Code on macOS also writes `~/.claude.json` and reads its login from the Keychain, which `sandbox-exec` must allow, and a fake `claude` will not show it, so the plan should say how a real session is started under the sandbox once before ship.
