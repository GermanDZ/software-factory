---
judge: tests
verdict: fail
sha: 72978e99d0dbe3c055003a14214d1bf622e1c597
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/itemfile_test.go:74` (`TestItemFile/T-141 AC-1`): real `factory --offline --json status --all` on two fixtures differing only in the file's name, compared whole (state, next, notes, title); a third with `T-1-x.md` and `T-12.md` | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 3.055s`; On base: red (does not build; the base reads only `<ID>.md`, so the slug item would not list) |
| AC-2 | `cmd/factory/prtest/itemfile_test.go:10` (`TestItemFileShip/T-141 AC-2`): the fixture runs the real `factory claim` on `T-1-ship-it.md`, then `evidence`, `done`, `gate`, `pr`; checks the claim and done commits touch that file alone, `status: done` in it, no `T-1.md` in the tree | `ok github.com/GermanDZ/software-factory/cmd/factory/prtest 3.904s`; On base: red (fails: `factory claim T-1: no work item T-1 in docs/work-items`) |
| AC-3 | `cmd/factory/statustest/itemfile_test.go:101` and `:127` (two files at the base, both shapes; two files on a claiming branch) | `ok …/statustest 3.055s`; On base: red (does not build) |
| AC-4 | `cmd/factory/statustest/itemfile_test.go:144`: a branch renames `T-012-old.md` to `T-012-new.md`; status reads planned with the branch's title, as the unrenamed fixture; `factory brief T-012` heads and hashes `T-012-new.md` and never names the old file | `ok …/statustest 3.055s`; On base: red (does not build) |
| AC-5 | `cmd/factory/claimtest/itemfile_test.go:44`, `:48`, `:53`: real `factory new item` under `{id}-{slug}`, under no `item_file`, and a refused `{slug}` | `ok github.com/GermanDZ/software-factory/cmd/factory/claimtest 1.468s`; On base: red (does not build) |
| smoke | `make smoke` | `smoke: pass` |

Every test reaches the real command on fixture repositories and asserts on what the command printed or committed, not on a value it handed in; every one is red on the base. `go test -count=1 ./internal/... ./steps ./tools/process` passes at this head.

## Earlier findings

No earlier tests verdict on this branch; the lines a round left in `ship-notes.md` under Not checked:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: the brief of an item with two files prints an empty item under a heading naming a path that holds no file (a7e07a6) | left: no commit since touched `internal/brief` |
| Nit: the plan's by-hand checks on a scratch clone were not run (a7e07a6) | left |
| Nit: history reads start at a rename, by design, D-208 §6 (a7e07a6) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the work pathspec are unchanged |
| R-2 | held: the eight skills changed with their steps and `go test ./steps` (TestSkillsInSync) passes; `{{.ItemFile}}` is a new field on `steps.Ctx` |
| R-3 | held: the new tests sit in `statustest`, `prtest`, `claimtest`, prefixed `itemFile*`, `t.Parallel()` first |
| R-4 | held: no `os.Stdout`, `os.Getenv` or bare `exec.Command` added under those directories |
| R-5 | not held: `item_file` has its logical-view row, a default and an inception line, but no commented line in `examples/*.yml` (finding below) |
| R-6 | held: the judge steps' edits change a path in prose, adding no list |
| R-7 | held: the item and a cited item are read through the engine at a ref; no new part |

## Findings

- Important: steps/judge-owner.md, steps/judge-spec.md, tools/process/conformance_test.go: the branch changes three paths the adapter's `checks:` names (`steps/judge-*.md`, `tools/process/`), and no decision the branch adds names them (D-208 says every read of an item's file goes through the finder, but names none of these paths), so the pull request's Checks changed reads `no decision` for each; add a decision (D-208 is accepted, so a new one, or a §-level addendum by a new decision) naming the three paths and why: the judges' `git hash-object` must hash the item's real file under a slug name, and the conformance test must accept `<ID>-<slug>.md`.
- Nit: examples/kaze.factory.yml, examples/studiolo.factory.yml: review rule R-5 asks a new adapter field's commented line in `examples/*.yml`, and `item_file` has none (the examples carry one for `item_base`, `merge_rubric`, `milestones`); add `# item_file: "{id}-{slug}"` with a one-line comment to each.
