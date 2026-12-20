---
judge: spec
verdict: pass
sha: 870946d21bd2a8b1aa224c567cbe3f5af271a512
step_hash: 95d10e9d3084
release: v0.3.1-0.20261220120014-6f06151ccbe1
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-6 each name one outcome a test reaches from outside (the operator's `$TMPDIR` entries, the operator's and the run's `GOCACHE`, the cache's size at a step's start, a dead run's directory removed); AC-7 is rightly `[tried]`, a day's disk use on a real machine |
| 2 one session's worth | yes | three small changes (`lockedEnv`'s `TMPDIR`, an unsandboxed session's `TMPDIR`, the run's capped `GOCACHE`), each at one named place (`internal/tools/shell.go:57`, `internal/runner/runner.go:1792`, the run's start and steps) |
| 3 scope in and out | yes | Scope; Not in scope (test audit, `GOMODCACHE`, a disk check, the owner's existing leftovers) |
| 4 no open call | yes | Notes draft each call: the `TMPDIR` under `lockedEnv`'s directory, the unsandboxed session's `TMPDIR`, the run's `factory-gocache-<pid>`, `FACTORY_GOCACHE_CAP` with unit and default; a sandboxed session keeps D-222 §2's caches, as the code holds (`sessionGo`, `internal/runner/sandbox.go:153-157`) |
| 5 within the vision | yes | no change to vision.md's scope; no gate added (D-001); the cap is an operator variable, not an adapter field |

The last verdict's findings are answered: the old AC-7 (a sandboxed session writing the run's cache) is gone, and the Why and Notes now cite D-222 §2 and `sessionGo` in place of the removed `goDirs` and `Spec.Extra`.
