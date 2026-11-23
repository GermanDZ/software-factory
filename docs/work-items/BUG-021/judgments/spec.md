---
judge: spec
verdict: fail
sha: f0388a82bd5d6a19821ffa3a747452c2d4bbb03b
step_hash: 39a04210de02
release: v0.2.1-0.20261123081801-0ef544a9a1a4
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-3 |
| 5 within the vision | yes | |

The cause checks out against the code: `internal/state/state.go:747-756` and `:778-785`, `cmd/factory/internal/cli/cli.go:920-924`, and the BUG-011 subtest at `internal/state/doneonbranch_test.go:82-97` read as the item says.

## Findings

- 1 testable from outside, AC-2: the parenthetical "without `--all` (as `make roadmap` runs it, `Makefile:52`)" is wrong. `Makefile:52` runs `$(BIN) --fetch --offline status --all`, so `make roadmap` passes `--all` and lists done rows. The Why's line "So the roadmap shows every shipped-but-unmerged item ... as done" is about that `--all` view, and AC-2 as written never tests it. Smallest rewrite: make AC-2 cover both `factory --offline status` and `factory --offline status --all` (the roadmap's command): in each, the item is listed with AC-1's state and next step, not as done, with the "done on its branch, not yet on the base; the forge was not asked about its pull request" detail. Drop the wrong parenthetical, or change it to "(`make roadmap` runs it with `--all`, `Makefile:52`)".
- 4 no open call, AC-3: "without the AC-1/AC-2 detail" does not say which note it means. AC-1's detail is "the pull request lookup failed", and `internal/state/state.go:749-750` already adds that note on every failed lookup before the done switch, merged or not. Read literally, AC-3 makes the build drop that existing note for a done item, which Scope never mentions; read loosely, it means only the new "done on its branch" note. Smallest rewrite: name the note AC-3 rules out, e.g. "without the done-on-its-branch detail (a failed lookup may still note that the lookup failed)". Or, if dropping the lookup-failed note on a base-done item is wanted, say so in Scope's Changes.
