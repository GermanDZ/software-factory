---
judge: tests
verdict: pass
sha: 3518c351676ddd03ffc392826b99238d91966625
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/explain_test.go:80` `TestStateExplains` "T-096 AC-1: factory state prints a needs-owner item's kept owner questions …"; `:105` "T-096 AC-1: a questioned item … prints no owner questions" | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 0.687s`; On base: red (fails) |
| AC-2 | `cmd/factory/statustest/explain_test.go:120` "T-096 AC-2: factory state on a proposed decision prints its title, its decision text, and that the owner judge decides it …"; `internal/state/explain_test.go:12`, `:34`, `:52` `TestDecisionText` (examples, D-172/D-018 on disk, a `testing/quick` property) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 0.687s`; `ok  github.com/GermanDZ/software-factory/internal/state 0.007s`; On base: red (fails), the unit test red (does not build: `DecisionText` is new) |
| AC-3 | `cmd/factory/statustest/explain_test.go:149` "T-096 AC-3: with no owner judge, factory state on a proposed decision prints its title and text and says it waits on the owner …" | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 0.687s`; On base: red (fails) |
| AC-4 | `cmd/factory/statustest/explain_test.go:173` "T-096 AC-4: factory state --json carries the kept questions for T-5 and the decision text and who decides it for D-1 …; status --json rows carry none" | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 0.687s`; On base: red (fails) |
| smoke | `make smoke` | `smoke: pass` |

Each AC test runs `factory` (`cli.Run`) on a real bare origin and clone it commits in with its own identity (D-172), and compares the printed text or decoded JSON with the plan's and decision's words in the fixture files, which the code must read from git and place after the row: with `Explain` or `proc.explain` removed the assertions fail, as the On base column shows (every criterion red there). The AC-1 negative subtest (a `questioned` item prints nothing) would pass on the base on its own; it sits beside the positive test that is red there, and guards D-177 §3. AC-4 also checks that the global `--json state` and `state <ID> --json` print the same bytes, and that `status --json --all` rows carry none of the three keys. Whole packages `internal/state`, `cmd/factory/statustest` and `cmd/factory` pass (`ok … 35.699s`, `ok … 33.818s`, `ok … 7.436s`).

The diff adds D-177 (accepted by the owner judge, its verdict in `docs/decisions/judgments/D-177.md`) and edits no existing decision. The development view's command row, the logical view's `needs-owner` and `proposed` rows, the package map, a new scenario `T-096.md` and a gotcha are updated; `docs/process.md` and `design.md` name `factory state <ID>` in terms that still hold. The item's `status: in-progress` claims nothing beyond the tests.

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and verdict currency are untouched; `state.go` only splits `openQuestions` into `questionsSection` and routes `planned` through `ownerQuestions` |
| R-3 | held in substance: the test is in `statustest`, calls `t.Parallel()` at both levels, and its fixture helper is `explainRepo`; its small `indented` helper carries no file prefix (see the Nit) |
| R-4 | held: `proc.explain` prints on `p.stdout`; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added under `cmd/factory/internal/cli` |

## Findings

- Nit: cmd/factory/statustest/explain_test.go:73: the helper `indented` has no `explain` prefix, as R-3 asks, so a parallel branch adding an `indented` to `statustest` would not compile beside it; rename it `explainIndented`.
- Nit: cmd/factory/internal/cli/cli.go:590: the top-level `factory` usage line still reads `state <ID>` while `Usages["state"]` now reads `state <ID> [--json]`; add ` [--json]` there.
