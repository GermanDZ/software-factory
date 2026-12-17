---
judge: tests
verdict: pass
sha: acc38b7e1dca0e67384f3f2f7e90a8adfa41063e
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/itemfile_test.go:74` (`TestItemFile`, real `factory --offline status --all --json` on two fixtures differing only by the file's name, and `T-1-x.md` beside `T-12.md`) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.568s`; On base: red (does not build) |
| AC-2 | `cmd/factory/prtest/itemfile_test.go:10` (`TestItemFileShip`, real `claim`, `evidence`, `done`, `gate`, `pr`; checks the claim and done commits touch only `T-1-ship-it.md` and no `T-1.md` is in the tree) | `ok github.com/GermanDZ/software-factory/cmd/factory/prtest 2.089s`; On base: red (fails: `factory: tool claim: no work item T-1 in docs/work-items`) |
| AC-3 | `cmd/factory/statustest/itemfile_test.go:101`, `:127` (base duplicates `T-012.md`/`T-012-x.md` and `T-013-a.md`/`T-013-b.md`; a claiming branch's duplicate) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.568s`; On base: red (does not build; on the base no slug file is an item, so neither note could name both paths) |
| AC-4 | `cmd/factory/statustest/itemfile_test.go:144` (rename on `feat/T-012-export`; status state, next, title and notes against the unrenamed fixture; `factory brief T-012` heading names `T-012-new.md`, `git hash-object docs/work-items/T-012-new.md` in the step) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.568s`; On base: red (does not build) |
| AC-5 | `cmd/factory/claimtest/itemfile_test.go:44`, `:48`, `:53` (real `factory new item` under `{id}-{slug}`, no `item_file`, and a refused `{slug}`) | `ok github.com/GermanDZ/software-factory/cmd/factory/claimtest 0.905s`; On base: red (does not build) |
| smoke | `make smoke` | `smoke: pass` |

Also run: `go test -count=1 ./internal/items ./internal/state ./internal/adapter ./steps ./tools/process ./internal/brief ./internal/tools`, all `ok`.

Every test reaches the binary's commands on real git fixtures and asserts what the commands printed or committed, not a value the test handed them; the AC-1 and AC-4 comparisons are between two runs of the command. The does-not-build reds on the base come from the new helpers (`factorytest.ClaimRepoFiles`, `items.FileIn`); the assertions themselves would fail on the base, which reads only `^[A-Z]+-\d+\.md$` names, as AC-2's assertion failure there shows.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: `steps/judge-owner.md`, `steps/judge-spec.md`, `tools/process/conformance_test.go` changed with no decision naming them (72978e9) | fixed in f27f8a1: D-209 names the three paths and why (the judges hash `{{.ItemFile}}`; the conformance test takes the id from `items.IDOf`), accepted by the owner judge in acc38b7. Judged on its reasons: the step diffs change only the path hashed and read, and the conformance test checks every file it checked before |
| Nit: `item_file` has no commented line in `examples/*.yml` (72978e9) | fixed in f27f8a1: both examples carry `# item_file: "{id}-{slug}"` with its comment |
| Not checked: a duplicate id's brief prints an empty item under a heading naming a missing path | left |
| Not checked: the plan's by-hand checks on a scratch clone were not run | left |
| Not checked: history reads start at a rename, by design (D-208 §6) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are untouched; the diff changes the overlay's item comparison, not how work is counted |
| R-2 | held: the steps changed with their skills regenerated (`go test ./steps` ok, `TestSkillsInSync`); `{{.ItemFile}}` is a new `steps.Ctx` field |
| R-3 | held: the new tests sit in `statustest`, `prtest` and `claimtest`, helpers prefixed `itemFile*`, each calling `t.Parallel()` |
| R-4 | held: no `os.Stdout`, `os.Getenv` or bare `exec.Command` added under `internal/tools`, `internal/runner` or `cmd/factory/internal/cli` |
| R-5 | held: `item_file` has its row in the logical view's adapter table, a default in `defaults()`, a commented line in both `examples/*.yml` and `steps/inception.md`; it is a value field, refused outside `adapter.ItemFiles` |
| R-6 | held: the judge steps change only the path in prose and commands; no new bullets for a verdict |
| R-7 | held: the brief reads the item at its ref through `Engine.ItemFile`; no new part or `reads` key |

The decision log is appended to (D-208, D-209 new; D-106 untouched). The docs the change affects (logical, development and process views, process.md §1, gotchas, the T-141 scenario) name the new rule. The item's `status: in-progress` claims nothing past the tests.

## Findings

- no findings
