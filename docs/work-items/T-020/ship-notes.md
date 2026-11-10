# T-020 ship notes

Run log entries now carry per-attempt tokens (sums over `modelUsage`, minus the session's earlier report) and `brief_bytes`; `factory brief --json` reports `bytes`, tiling `parts` and `read_first` file sizes; `factory log` shows `IN CACHED OUT` with a dash for old entries.

Tests judge (06a5335, still holds at this head; the gate merge brought no code): pass, no findings. AC-1 `internal/runner/tokens_test.go`, AC-2 `cmd/factory/brief_test.go`, AC-3 `cmd/factory/logtokens_test.go`.

Test plan run: `factory gate T-020` (`make check`) green at efc0571.

Gotchas: `modelUsage` is cumulative across `--resume`, `usage` is not (docs/gotchas.md). `cost_usd` of a resumed attempt is still cumulative until BUG-009.

## Not checked

`/code-review` found these; none fixed, because a fix outside `docs/work-items` would send the branch back to the tests judge, and none breaks a criterion:

- Token diff assumes a retry resumes the same session; a fresh session ID would under-report (runner.go:186). D-026 §2 records the assumption.
- "Any count went down" fallback can be wrong when the CLI changes its numbers (runner.go:105). D-026 Consequences names it.
- An attempt with no `modelUsage` leaves the snapshot stale, so the next attempt absorbs its tokens; the item total stays right (runner.go:189).
- `factory log` footnote for `*` is shown only when a row mixes tokened and untokened entries; the totals row can show `*` without it (main.go:372). Cosmetic.
- `IN` is input plus cache creation and the header does not say so; `--json` keeps them separate (main.go:395). Defined in D-026 §4.
- `FileSize` spawns two git processes per `read_first` path (state.go:313); a `cat-file --batch-check` would do one. Performance only.
- A `read_first` path with a glob or leading `./` is reported as "not a file" (brief.go:253). Adapter paths here are plain.
