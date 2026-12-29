---
judge: tests
verdict: pass
sha: a3f551a18a5514259b0f6fedd70147e9366f730b
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/process/viewsbudget_acceptance_test.go:163` | pass at the head; red on the base by assertion, not by build. It reads the three real views (largest sections now: development 7,479 bytes, logical 8,711, process 11,780), and its synthetic views show 12,000 passing and 12,001 failing with file, section and size named. It also holds its measure equal to `brief.Heading` on every section of the real views |
| AC-2 | `tools/process/viewsbudget_acceptance_test.go:223` | pass at the head; red on the base by assertion, naming each long row's package (`internal/outcome is 2209 bytes, over 600`). Synthetic rows show 600 passing and 601 failing, and an empty or missing map failing |
| smoke | `make smoke` | `smoke: pass` |

Mutants read 0/0 for both: the branch's non-test Go changes are comments and realigned fields, so there was no line to mutate.

The rewritten views were read against the code: every command in `cli.Commands`, the backticked names and file paths, the adapter's defaults, the permission modes and the order of `brief.Part` agree with it. `make lint` passes, and so do the existing view tests (packages, model names, links, imports, scenarios). The acceptance test is as its own session committed it (d7bb464f).

The three paths under `checks:` (`tools/process/viewsbudget_acceptance_test.go`, `tools/gate/gate_test.go`, `tools/smoke/smoke_test.go`) are all named by D-264, with reasons; the last two gain a package comment only. The branch adds D-264 and edits no other decision.

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: comments only in `internal/tools` |
| R-5 | held: no adapter field added; every field keeps its row in the logical view's table |
| R-7 | held: only the comment of `brief.Part` changed, and its order matches the `mark` calls |

## Findings

- Nit: internal/adapter/adapter.go:112: the reworked JudgeRounds comment leaves one line about twice as long as its neighbours; rewrap it
