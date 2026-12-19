---
judge: spec
verdict: fail
sha: 164c282b2302d7276387fdb32988718b51ded1b5
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-4 each name a `factory run` or `factory merge` outcome on a fake-forge fixture: a printed line, an exit code, a run-log entry, a merge |
| 2 one session's worth | yes | two small fixes (the run loop's per-pass skip, merge's single lookup) on code the item already cites |
| 3 scope in and out | yes | Scope names in and out; BUG-041's rule and the state graph are kept |
| 4 no open call | no | AC-4 against D-071 §4 and the item's own last Note |
| 5 within the vision | yes | |

## Findings

- 4 no open call, AC-4: AC-4 asks the run to go back on a later pass to an item whose ship session ran and left it at shipped. D-071 §4 (accepted) says otherwise: "A ship that leaves its pull request open is logged advanced and skipped for the rest of the run, so a red draft costs one session per run". The code does this at `internal/runner/runner.go:575-580` (`res.Advanced, res.Held = true, true`, "not resumed, skipped for the rest of the run"). The item's last Note also says "the build keeps the whole-run skip for a session that ran ... Only an item whose step never started is read again", which contradicts AC-4. The build would have to reopen D-071 §4. Smallest rewrite: either (a) drop AC-4 and let AC-3 carry the fix (with merge reading the pull request `pr` just opened, the ship step merges and the item never sits at shipped), or (b) keep AC-4, narrow it to a ship whose `merge` tool read the item as not shipped (not a red gate or a held rubric, which D-071 §4 still skips), add a Note drafting a decision that supersedes D-071 §4 for that case only, and reword the last Note so it carves out that case.
- 4 no open call, "What the code does today" last bullet: it puts the whole-run skip of T-126 at `internal/runner/runner.go:1055-1057`. A ship left at shipped under merge self is skipped by the Held path at `:575-580` (D-071 §4), not by `!res.Advanced`. Smallest rewrite: cite `:575-580` and D-071 §4 for the shipped case, so the build changes the right branch of the loop.
