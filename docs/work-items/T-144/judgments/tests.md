---
judge: tests
verdict: pass
sha: 80e14ef1b18fe98268447d8015d2b9a0a93a40c1
step_hash: 0b668eb10661
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/churn/acceptance_t144_test.go:99` `TestAcceptanceT144Bound` | `ok github.com/GermanDZ/software-factory/tools/churn 0.154s`; On base red (fails). Mutants 0/10, but the test reads `bound` and the decision files, not the changed operators. `make test-churn` at the defaults (TEST_P and TEST_PARALLEL unset, TMPDIR on /Volumes/FactoryScratch) printed `total 138799 files (bound 140000; 255783 on origin/main before T-143, 173053 before T-144 at the defaults)`, at or below the bound, and the bound is at most 150,000. D-247 supersedes D-236, records 140000 and the three runs, and says what stays and why; D-236 carries `**Superseded by**: D-247`. |
| AC-2 | `tools/churn/acceptance_t144_test.go:172` `TestAcceptanceT144ProcessLine` | `ok github.com/GermanDZ/software-factory/tools/churn 0.154s`; On base red (fails); Mutants 7/10. In the same `make test-churn` run, `tools/process`'s line read `2590 github.com/GermanDZ/software-factory/tools/process (bound 5000)`. |
| AC-3 | `internal/gitfixture/borrow_acceptance_test.go:219` `TestAcceptanceT144Borrow` | `ok github.com/GermanDZ/software-factory/internal/gitfixture 1.011s`; On base red (fails); Mutants 3/10. |
| AC-4 | `tools/process/sharedbin_acceptance_test.go:97` `TestAcceptanceT144SharedBinary` | `ok github.com/GermanDZ/software-factory/tools/process 1.135s`; On base red (does not build). Its assertions (recipes without the variable, two builds logged, no binary in the directory) would fail on the base as well. Mutants 7/10. |
| AC-5 | none, `[tried]` | waiting for a try: a wall-clock comparison on an idle machine, which only a person can run (D-152). The mark stands. |
| smoke | `make smoke` | `smoke: pass` |

The lint tests `TestLintStaticcheck` and `TestDeadcode` pass: `ok github.com/GermanDZ/software-factory/tools/process 10.555s`. `lintEdited` and `lintThisTree` hold one mutex, so an edited tree is never linted as this tree. During the evidence's Mutants run, `TestBugbunnySimIsTheFirstAdoptTarget` failed at `bugbunny_test.go:65` in a mutated scratch tree. That failure is a killed mutant of `internal/testbin`. On the head the package passes.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: `tools/churn/main.go:37` and `acceptance_t144_test.go:42`: AC-1 not built after the criteria were revised; `bound` 173000, no decision superseding D-236, `t144Ceiling` 86,500 (132b33c) | fixed in a7b2f4c6. `bound` is 140000, with `startT144` 173053 and the baseline written beside it, each dated with its flags. D-247 supersedes D-236, and D-236 is marked superseded. `t144Ceiling` is 150000 and its table cases follow. |
| Not checked: AC-5 `[tried]`, the wall-clock try after the merge is a person's (132b33c) | left |
| Not checked, Nit: `lintEdited` serialises the lint tests' `make lint` runs under one lock (ship notes) | left. This round measured it in the full run: `tools/process` passed inside `make test-churn` at the defaults, which took 5:50 in total. |

## Review rules

| Rule | Result |
|------|--------|
| Decision log appended, not edited | Holds. D-236 and D-244 only gain a `Superseded` line. D-247 is new and accepted by the owner judge. |
| Docs the change affects | The development view's `tools/churn` row, the gotchas and the `bound` comment are updated. `acceptance.md` still describes the old ceilings (Nit below). |
| Checks changed | `Makefile`, `testfast_test.go`: D-243 §2 and §5. `bugbunny_test.go`, `lint_test.go`, `deadcode_test.go`, `testmain_test.go` (the lint copy's cleanup): D-244 §2 and §3, and D-247 §3 (`lintEdited`). `sharedbin_acceptance_test.go`: AC-4's own acceptance test, named in D-243 §5. `testload_test.go`: the dry-run reading in D-243 §5. |
| Acceptance tests changed | `tools/churn/acceptance_t144_test.go` (Nit below) |
| Status vs tests | `in-progress`, and the tests bear it out |

## Findings

- Nit: tools/churn/acceptance_t144_test.go:24: the acceptance test another session wrote changed after the build. `t144Ceiling` went from 86,500 to 150,000, `t144Target` was dropped, and "well below, no decision" now fails. No decision on the branch names the file. The change follows the revised AC-1 (a7bd447a) word for word, as round 1's finding asked, and it makes the rule stricter, not weaker. So it is not sent back. A later decision or the ship notes could say so.
- Nit: docs/work-items/T-144/acceptance.md: the AC-1 line still describes the pre-revision rule (86,500, 25,600 and its boundary cases), which the test no longer holds. Rewrite it to the 150,000 ceiling with a decision required at any figure.
