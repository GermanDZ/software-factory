---
judge: tests
verdict: pass
sha: 95e1d261f655d7c7ad1cc03a76de1b8834680a15
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261123081801-0ef544a9a1a4
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergetest/doneunasked_test.go:63` (binary-level `factory status` with a fake `gh` that exits 1; asserts verified, sf-ship, "pull request lookup failed", and that `gh pr list` was called); `internal/state/doneonbranch_test.go:101` (verified, sf-ship, both notes); `internal/state/doneonbranch_test.go:111` (code changed after the verdict: built, sf-judge-tests) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 5.001s`, `ok github.com/GermanDZ/software-factory/internal/state 6.429s`; On base: red, a failed assertion: T-1 is missing from `factory status`, and T-7 reads `done` with no next step |
| AC-2 | `cmd/factory/mergetest/doneunasked_test.go:81` (`--offline status`, with and without `--all`: verified, sf-ship, "done on its branch, not yet in origin/main", "the forge was not asked about its pull request"); `internal/state/doneonbranch_test.go:122` (also built, sf-judge-tests after a code change) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 5.001s`, `ok github.com/GermanDZ/software-factory/internal/state 6.429s`; On base: red, a failed assertion: T-1 is not listed, and T-7 reads `done` with no notes |
| AC-3 | `cmd/factory/mergetest/doneunasked_test.go:96`; `internal/state/doneonbranch_test.go:136` | `ok` (same runs); On base: red only because its package's other tests fail. AC-3 describes what the base already does: once the base says done, the item reads done. It guards against a regression, so a green on the base would be correct |
| smoke | `make smoke` | `smoke: pass` |

Every criterion's tests reach the system: a real temp git repository with a pushed branch, `factory done` run as a tool, and `factory status` run through `cli.Run` with a fake `gh` first on `PATH`. The assertions match rows and notes that the engine produced. None of them echoes a fixture value. The full `go test -count=1` run over `./internal/... ./tools/... ./cmd/factory/mergetest ./cmd/factory/prtest ./cmd/factory/statustest` is green, which includes `tools/process` conformance and the scenarios.

Diff checks:
- D-137 is a new file. It narrows D-048 §3 in its own Supersedes line and leaves D-048 unedited, so no decision log was edited in place.
- These docs follow the change: `docs/design.md`, the logical view's status row, state table and invariant 3, the process view's `gh` failure row, scenario 6 (its guarantees and tests) and the gotcha.
- The item's `status: in-progress` claims nothing beyond what the tests show.
- The AC revision (c7b308a) came before the spec verdict at 08d2373, so the spec judge judged the criteria as they stand.

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are unchanged. The change is only in the done switch (`internal/state/state.go:780-795`) |
| R-3 | Nit, in part. The file is in `mergetest`, next to the ship and `factory done` helpers it reuses, and its test calls `t.Parallel()` first. But its helpers `doneOnBranch`, `failingGH`, `statusRow` and `failingFakeGH` carry no prefix of their own (see the finding) |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: a failed `gh` during an online `factory run` sends a done branch whose pull request the owner closed to `sf-ship`; no test drives that ship (8978480) | left: no commit since touches the code; D-137's consequences record it |
| Not checked: a failed lookup gives two notes (8978480) | left |
| Not checked: offline, a branch whose pull request was closed unmerged reads verified, next `sf-ship`, in `make roadmap` until deleted (8978480) | left: D-137 §2 records it |

## Findings

- Nit: cmd/factory/mergetest/doneunasked_test.go:12-49: the helpers `failingFakeGH`, `doneOnBranch`, `failingGH` and `statusRow` are generic, unprefixed names in a shared package, against R-3's "names its helpers with its own prefix", so a parallel branch's file can collide at compile time; rename them with the file's prefix (e.g. `duFailingGH`, `duDoneOnBranch`, `duStatusRow`).
