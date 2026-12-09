---
judge: tests
verdict: pass
sha: c1c94e3373c306061d15c8df7b2f92c27f52fbd3
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/itemfields_test.go:24` (`TestItemIDAndStatus/BUG-042 AC-1`) | `--- PASS: TestItemIDAndStatus/BUG-042_AC-1:_… (0.06s)`; `ok github.com/GermanDZ/software-factory/cmd/factory/statustest` |
| AC-2 | `cmd/factory/statustest/itemfields_test.go:47` (`TestItemIDAndStatus/BUG-042 AC-2`) | `--- PASS: TestItemIDAndStatus/BUG-042_AC-2:_… (0.02s)` |
| smoke | `make smoke` | `smoke: pass` |

On base both read `red (does not build)`: the test reads `factorytest.St.Title`, which the branch adds. The assertions themselves would fail on the base's code: there `add` files T-5's and T-7's bodies under `good["T-6"]` (`it.ID`), so T-5 is not listed and AC-1's `Fatalf` fires; and `Parse` checks no status, so T-8 (`Done`) and T-9 (`open`) read `ready`, not `unready`, failing AC-2. Both tests run the factory on a real clone (`clone`, `factory --json status --all`) and assert on the notes the engine wrote (`id "T-6" is not the file's name, T-5`, `status "Done"` and the four), not on values the test handed in; T-6's title check (`the real T-6`) fails if an impostor wins. `internal/items`, `internal/state`, `internal/tools`, `cmd/factory/claimtest` and `tools/process` pass; `bin/factory status --all` on this repository lists no item `unready`, so the stricter parse breaks none of its own items.

## Earlier findings

No earlier tests verdict on this branch. The lines `ship-notes.md` leaves under Not checked were written in c1c94e3, the head reviewed; no commit since touches the files they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Dashboard park/priority refuse an item with a bad status with 409 (`internal/dashboard/steer.go:133`) (c1c94e3) | left |
| `factory claim`, `state`, `new` say `no work item <ID>` rather than the parse error (`internal/tools/claim.go:118`) (c1c94e3) | left |
| `factory evidence`, `done` (`setStatus`) and the steer read with `items.Parse`, not `ParseAs` (c1c94e3) | left |
| Whether the status and id checks are engine checks against D-001 (c1c94e3) | left |
| A base `_TEMPLATE.md` with no `status:` line makes `factory new item` fail (c1c94e3) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `state.go` changes only `overlayBranches`' parse (`ParseAs`, filing under the file's name); `hasWork` and verdict currency are untouched |
| R-3 | held: `newstatus_test.go` is in `claimtest`, `itemfields_test.go` in `statustest`, each top-level test calls `t.Parallel()` first, and they use their packages' existing helpers |
| R-4 | held: `internal/tools/new.go`'s change reads the template's frontmatter alone; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added |

Docs: `docs/process.md` §1's `id` and `status` rows, `docs/gotchas.md` and the logical, process and development views and scenario 1 are updated with the change; no decision file is edited.

## Findings

- no findings
