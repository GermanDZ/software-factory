# T-017 ship notes

The `factory evidence` table gains an `On base` column: each criterion's test lines run on the merge base with the branch's test files laid over it, in a scratch worktree that is removed afterwards. A criterion green on the base is listed under the table (only if it also passes on the head). The exit code is unchanged. The judge and the reviewer read the column first. Decision D-023 records the design.

## Test plan

`make check` through `factory gate`; `go test -run TestEvidence ./cmd/factory` (the three T-017 subtests, plus a new case: a row failing on the head is not listed as passing without the change); `go test ./steps ./internal/brief`. The AC reviewer found all four criteria hold. The tests verdict at ac46c54 passed with no findings; the base merge since then only added docs (T-022, D-022).

Gotchas: `evidence` and `pr` now run each test line twice; a headless judge needs `--allow-cmd factory` to run `factory evidence` (see docs/gotchas.md).

## Not checked

- No timeout on base test runs (`internal/tools/onbase.go`): the head runs have none either, so a hanging test hangs both. Left, same as today.
- A test file the branch renamed or deleted stays on the base as the base has it, so duplicate declarations can read as `red (does not build)`. This is the plan's stated choice ("a test file the branch deleted stays as the base has it"); it is a weaker red, which the output already states.
- `merge-base` failure of any kind reads `not run (no merge base)`; the cause goes to stderr only.
- When the scratch tree cannot be made, the explanatory lines under the table are omitted, and the rows read `not run (no scratch tree)`.
- A row mixing an unsafe path with a green file and another red file reports the red. Mixed rows are rare; left.
- `fillBase` takes the merge base from `HEAD`, not `sha`; `dirtyTracked` makes them equal.
- `factory evidence` on the pushed head after this commit was not run by the reviewer (dirty tree at the time); it is run below.
