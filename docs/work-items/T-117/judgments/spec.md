---
judge: spec
verdict: fail
sha: c2c6d5813acd0cd60538e23c7f0258e0a61e707c
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-2 now names the body lines and the verdict `sha:`; AC-3 is a README check |
| 2 one session's worth | yes | T-074 traced 19 BUG items in one session; 27 here, and a plan can split tracing from case writing |
| 3 scope in and out | yes | Scope names BUG-020..BUG-046, the pin 4e0b30f8, and what stays out |
| 4 no open call | no | AC-1 against Scope and D-127 |
| 5 within the vision | yes | |

## Findings

- 4 no open call, AC-1: "that `factory log --outcomes` reads at origin/main 4e0b30f8 as having a tests-passed item as its cause" takes a BUG item's cause from `log --outcomes`, which reports each done item's fixes after its merge (`cmd/factory/internal/cli/cli.go:12`), while the Scope and D-127 trace the cause by `git blame` at the fix's parent, and D-127's context says the two differ (BUG-009 names T-017 and T-020; the lines it fixed predate both). A build following D-127 could then be refuted against AC-1's wording, or the reverse. Rewrite AC-1's opening as "Every BUG item from BUG-020 to BUG-046 whose cause, traced by D-127's rule, is an item `factory log --outcomes` reads with TESTS `pass` at origin/main 4e0b30f8 and not already a case, is a case …", so the outcomes log only supplies the TESTS-pass list (`testsPassedAt4e0b30f8`) and the blame supplies the cause.
