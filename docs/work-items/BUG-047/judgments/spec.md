---
judge: spec
verdict: pass
sha: 3cb598de51fdbdafae7ea12f1340c1d2a35f6c9a
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-5 each reach a file's bytes, a file's absence, a failed write or a command's output through T-126's seam (`internal/runner/sandbox_test.go` `TestSandbox`, a fake `claude` under the real `sandbox-exec`) |
| 2 one session's worth | yes | two profile allowances (`internal/sandbox/sandbox.go:140-148`), the runner's env and temp-dir setup (`internal/runner/sandbox.go:96-135`), two views and one decision |
| 3 scope in and out | yes | Scope names the copy, the per-session caches, the views and the superseding decision; leaves out the unsandboxed session, D-217's other known limits, a whole per-runner `CLAUDE_CONFIG_DIR` and Linux |
| 4 no open call | yes | Notes draft both calls (the `.claude.json` copy, with the deny-and-tolerate fallback the build records; per-session caches with the file `GOPROXY`); the decision superseding D-217 §3's shared caches is in scope |
| 5 within the vision | yes | tightens the sandbox D-217 built; changes no scope or measure, adds no engine check, and narrows rather than adds safety exposure |

## Notes

Cited lines match the code at the claim: the `.claude.json` regex at `internal/sandbox/sandbox.go:145-148`, `goDirs(env)` as `Spec.Extra` at `internal/runner/sandbox.go:96`, and D-217's known limit. AC-2's "or at `$CLAUDE_CONFIG_DIR/.claude.json`" leaves the path to the build, which the Notes tie to the decision it records; a fake CLI that reads whichever the session's environment names reaches it either way.
