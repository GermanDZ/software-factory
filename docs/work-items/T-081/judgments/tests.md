---
judge: tests
verdict: pass
sha: 004b0b5cc6a9014761bef0c8ec7bbb6b49d845ee
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/file_test.go:151` `TestFileReadsANewItem` "T-081 AC-1: …"; `internal/runner/study_test.go:166` `TestStudy` "T-081 AC-1: …" | `ok github.com/GermanDZ/software-factory/internal/runner 114.255s`. On base: red (does not build, `it.Finding` undefined). The assertion would fail too: the fake writes `finding:` only when the rendered prompt holds the item step's new rule, which the base's `steps/item.md` lacks, and the item is read back from origin's `docs/T-2-file` through `items.Parse`; the control sentence with no finding files none. |
| AC-2 | `cmd/factory/statustest/main_test.go:271` `TestFindingField` "T-081 AC-2: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 50.001s`. On base: red (fails): T-1 reads `ready`. The test covers the base path and the branch-overlay path through the binary's `state`, `--json state` and `status --all`. |
| AC-3 | `cmd/factory/mergetest/studies_test.go:106` `TestOutcomesStudies` "T-081 AC-3: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 55.503s`. On base: red (fails, "no study section"). Its counts come from the real binary over a fixture whose fenced `### F-8`, `## Seen once` `### F-9`, `F-01`, a taken-and-declined finding, a second dated report and a `notadate` directory each check a different rule. |
| AC-4 | `cmd/factory/mergetest/studies_test.go:142` `TestOutcomesStudies` "T-081 AC-4: …" | `ok` (same run). On base: red (fails, "no study section"). Text and `--json` both cover the three strays, a claimed branch with the base's finding that is no stray, and a report only on `docs/study-<date>` that is not counted. |
| AC-5 | `cmd/factory/mergetest/studies_test.go:205` `TestOutcomesStudies` "T-081 AC-5: …" | `ok` (same run). On base the package reads red (fails), but only AC-3 and AC-4 fail there; this subtest is green on base. That is expected: AC-5 describes behaviour the base already had (no study section, no new JSON keys), and it guards that the change keeps it, with a branch-only report and an item naming a finding present. |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: a `git ls-tree` failure on `<product.dir>/studies` is a stderr note, untested (ship-notes) | left |
| Not checked: an item taken on the base with another `finding:` on its branch prints a stray `not on the base` line, by design (ship-notes) | left |
| Not checked: an item with a malformed `finding:` is in `Engine.Broken`, so it is neither counted nor listed (ship-notes) | left |
| Not checked (Pre-existing): `docs/vision.md`'s measure row already names `log --outcomes`, so it was left as written (ship-notes) | left |

No earlier tests verdict exists on this branch. The ship notes' lines were written by the build, and no commit since changed the files they name.

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/item.md` and `steps/study.md` changed with `skills/sf-item` and `skills/sf-study`, and `go test ./steps` passes. No `{{` was added, and the study judgment list stays at 8 bullets. |
| R-3 | held, with one Nit below: the new tests are in `mergetest` (outcomes) and `statustest` (state/status), and each top-level test calls `t.Parallel()` first. |
| R-4 | held: `cli.go` writes the study note on `p.stderr` and the section on the given `out`. No `os.Stdout`, `os.Getenv` or bare `exec.Command` was added. |

Docs: the logical, development and process views, scenario 18, the new scenario T-081, process.md §1, `_TEMPLATE.md`, the built-in item template and gotchas name the field and the section. D-146 is a new file, judged by the owner judge, and no accepted decision was edited. `make lint` passes. The item's `status: in-progress` claims nothing the tests do not show.

## Findings

- Nit: cmd/factory/mergetest/studies_test.go:24: helpers `withFindingItem` and `outcomesOf` (and `withFinding` in cmd/factory/statustest/main_test.go:258) do not carry the file's own prefix, as R-3 asks, so a parallel branch adding a same-named helper in the package would not compile beside it; rename them `studyFindingItem`, `studyOutcomes`, `findingItem`-style with the file's prefix.
