---
judge: spec
verdict: pass
sha: 73ef2e8eb50dbfa2e027e3f63c79f67438769a1a
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 read the fake `claude`'s recorded arguments; AC-4 reads the generated skills and a `steps` test; AC-3 is marked `[tried]` with how to try it, and only a real CLI's Bash tool can show the variable reaching the shell |
| 2 one session's worth | yes | one argument added in `claudeWith` (`internal/runner/runner.go:1759`, the one path every session takes), one line in two steps, a test, the process view |
| 3 scope in and out | yes | Scope names In (every session, the steps' line, the view, the skills) and Out (the volume, the gate's command, the Makefile's defaults, the churn) |
| 4 no open call | yes | Notes draft the three calls: `--settings` with an `env` block (with a check on the installed CLI first), only the runner's own variables plus the sandbox's `TMPDIR`, and the line in the steps with `CLAUDE.md:26` reworded |
| 5 within the vision | yes | the runner passing on its own environment adds no check, gate or grade (D-001) and stays within D-216 |

## Notes for the build

The criteria test `factory step`'s session only, while Scope names every session; since every session starts through `claudeWith`, which appends `sessionSources` at `internal/runner/runner.go:1759`, one change there covers them, and a test of one more kind (a `file` session) would show it.
