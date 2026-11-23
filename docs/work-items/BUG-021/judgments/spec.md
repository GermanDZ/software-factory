---
judge: spec
verdict: pass
sha: 08d237309d1f166b8fa8cc0c0100dfd556746762
step_hash: 39a04210de02
release: v0.2.1-0.20261123081801-0ef544a9a1a4
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2, AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | yes | Notes |
| 5 within the vision | yes | |

The previous verdict's two findings are addressed. AC-2 now covers both `factory --offline status` and `factory --offline status --all`, and cites `Makefile:52` correctly as the `--all` form `make roadmap` runs. AC-3 names the note it rules out (the done-on-its-branch detail) and keeps the existing "pull request lookup failed" note at `internal/state/state.go:749-750` allowed.

The cause still checks out against the code: `internal/state/state.go:747-756` sets `asked` only on a successful lookup, the switch at `:778-785` falls through to `Done` for a failed or absent lookup, `:1652` drops `Done` rows without `--all`, `cmd/factory/internal/cli/cli.go:920-924` sets no lookup offline, and `internal/state/doneonbranch_test.go:82-97` pins the behaviour the item changes. Each criterion is a `factory status` row (state, next step, detail) a command test can read with a stub `gh` on PATH. The calls it makes (done read from the base when the forge did not answer, a closed pull request reading before-ship offline, no new state or step) are drafted in Notes as the agent's choice, for the build to record as a decision narrowing BUG-011's.
