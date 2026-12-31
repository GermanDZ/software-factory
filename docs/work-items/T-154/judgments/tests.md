---
judge: tests
verdict: pass
sha: 377579ab80778d477880fe972d44a053d3f4838c
step_hash: 5def8a236b95
release: v0.4.2-0.20261231094349-4311c2a29f5f
model: opus
effort: medium
---

## Criteria

Results are `factory evidence T-154`'s at 377579a, base b1fc799. The base reds of the acceptance and `internal/state` tests are weighed with the acceptance author's note that every subtest fails there by assertion.

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `cmd/factory/sessiontest/title_acceptance_test.go:128`, `:149`, `:158`; `internal/state/discussions_test.go:234` | pass; on base red (fails); mutants 7/9. Binary on a clone with a fake forge; rows, inbox lines and sessions are read from what it printed and started |
| AC-2 | `cmd/factory/sessiontest/title_acceptance_test.go:174`, `:209`, `:226`, `:241`; `cmd/factory/sessiontest/apply_test.go:456`; `internal/brief/discussion_test.go:41`; `internal/state/discussions_test.go:272` | pass; on base red (fails); mutants 8/9. The reply is read from the forge's posts, ending `to 0`; a blank body owes nothing until a comment |
| AC-3 | `cmd/factory/sessiontest/title_acceptance_test.go:257`, `:287`, `:304`; `cmd/factory/sessiontest/discuss_test.go:297`, `:337`; `internal/state/discussions_test.go:303` | pass; on base red (fails); mutants 7/9. Counted over two passes for each title, a return to the first id included, with no row owed |
| AC-4 | `cmd/factory/sessiontest/title_acceptance_test.go:327`, `:360`, `:375`; `internal/state/discussions_test.go:240` | pass; on base red (fails); mutants 7/9. Filing is what the base does; each acceptance test also holds an issue its title links, which the base lacks |
| AC-5 | `cmd/factory/sessiontest/title_acceptance_test.go:390`; `internal/state/discussions_test.go:291` | pass; on base red (fails); mutants 7/9. That the other links stay is the base's behaviour; the title-linked issue beside them is what is red there |
| smoke | `make smoke` | `smoke: pass` |

The judge also ran the T-154 tests of `cmd/factory/sessiontest` by name (all pass, none skipped), and `internal/state`, `internal/brief`, `internal/bridge`, `steps` and `tools/process` whole (all ok). `internal/runner`, `internal/tools` and `internal/dashboard` were not run whole, nor was `make check`.

No accepted decision is edited; D-292 is new and judged. The process doc, the views, the scenarios and the gotchas follow the change, and the item's status is `in-progress`.

## Earlier findings

There is no earlier tests verdict on this branch; these are the lines of `ship-notes.md`.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: R-3, five helpers of `title_acceptance_test.go` without the `title` prefix (ship-notes) | left: the file is unchanged since the acceptance commit 295758f |
| Nit: the exchange on real GitHub was not tried (ship-notes) | left: it needs the forge and `discussions: true` |

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/discuss.md` and its skill change together, and `go test ./steps` passes |
| R-3 | held but for the five helper names left above; the new tests sit in `sessiontest` and call `t.Parallel()` |
| R-4 | held: the new code posts through `Issues.Comment` and prints through the runner's own writers |
| R-7 | held: no new part; the body's mark is inside the discussion block and read from the engine's discussion |

## Findings

- no findings
