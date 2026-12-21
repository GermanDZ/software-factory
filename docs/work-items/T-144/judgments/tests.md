---
judge: tests
verdict: fail
sha: 132b33c6a8c0075fa41018a2c23d009e61f8faa2
step_hash: 0b668eb10661
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/churn/acceptance_t144_test.go:104` `TestAcceptanceT144Bound` | `FAIL github.com/GermanDZ/software-factory/tools/churn` (acceptance_t144_test.go:141: tools/churn's bound is 173000 files, above AC-1's ceiling of 86500); On base red (fails); Mutants not run (fails on the head) |
| AC-2 | `tools/churn/acceptance_t144_test.go:178` `TestAcceptanceT144ProcessLine` | `ok github.com/GermanDZ/software-factory/tools/churn 0.143s` run alone; On base red (fails). The evidence row reads fail only because the package also holds AC-1's failing test. Measured by hand: `FACTORY_TEST_CHURN=1 go test -count=1 -p 2 -parallel 4 -json ./tools/process` printed `churn: 4733 files`, under 5,000 (D-244 records 4,806, 4,784, 4,785) |
| AC-3 | `internal/gitfixture/borrow_acceptance_test.go:219` `TestAcceptanceT144Borrow` | `ok github.com/GermanDZ/software-factory/internal/gitfixture 0.794s`; On base red (fails: object files of its own, no info/alternates); Mutants 3/10 |
| AC-4 | `tools/process/sharedbin_acceptance_test.go:97` `TestAcceptanceT144SharedBinary` | `ok github.com/GermanDZ/software-factory/tools/process 21.344s`; On base red (does not build); Mutants 7/10 |
| AC-5 | none, `[tried]` | waiting for a try; a wall-clock median over three idle runs is a person's measurement, no test reaches it, so the mark stands |
| smoke | `make smoke` | `smoke: pass` |

## Review rules

| Rule | Result |
|------|--------|
| Decision logs appended, not edited | D-243 to D-246 are new; D-236 unchanged |
| Checks changed named by a decision | `Makefile`, `testfast_test.go`, `testload_test.go`, `sharedbin_acceptance_test.go` by D-243; `lint_test.go`, `deadcode_test.go`, `bugbunny_test.go`, `testmain_test.go` by D-244 |
| Docs | development view and gotchas updated for testbin, borrowing and the per-package bound; the churn total's bound and its decision are AC-1's missing work |
| Status | `in-progress`, claims nothing the tests do not show |

## Findings

- Important: tools/churn/main.go:37 and tools/churn/acceptance_t144_test.go:42: AC-1 is not built after the criteria were revised (a7bd447a): `bound` is still 173000, no decision supersedes D-236 or records the figure and what stays, and the test still holds the old ceiling of 86,500 (and a 25,600 target) where the revised AC-1 says 150,000; lower `bound` to the measured figure (at most 150,000, three runs at the defaults, beside the baseline and its date), write the decision superseding D-236 naming it and each part that stays, mark D-236 superseded, and change `t144Ceiling` and its table cases to 150,000; ran: go test -count=1 -run TestAcceptanceT144Bound ./tools/churn printed acceptance_t144_test.go:141: tools/churn's bound is 173000 files, above AC-1's ceiling of 86500 (half of D-236's 173,000), whatever a decision says
