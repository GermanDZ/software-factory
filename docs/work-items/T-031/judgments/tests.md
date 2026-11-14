---
judge: tests
verdict: pass
sha: df8aa3716c6ab96d97320e1e37aedf37b5b304bc
---

## Criteria

`factory evidence T-031` at df8aa37: every line passes on the head and is red on the base (74ce3dd). The `internal/state` lines read `does not build` there, and the assertions would fail anyway: on the base `Of("D-1")` errors, since a decision is no row, and `needs-owner` has next `owner`, not `sf-judge-owner`. The `cmd/factory` lines fail on assertions (no decision rows, `brief D-3` says "no work item", the `person` verdict is ignored). Each test runs on a real clone of a bare origin, through `state.New` or the built binary.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ownerjudge_test.go:74`, `internal/state/decisions_test.go:52` | `ok cmd/factory 7.030s`; `ok internal/state 8.706s` (`-run TestOwnerJudge`); evidence: pass, base red (fails) |
| AC-2 | `cmd/factory/ownerjudge_test.go:87`, `internal/state/decisions_test.go:77` | pass; base red (fails) |
| AC-3 | `internal/state/decisions_test.go:99` | pass; base red (does not build). Asserts the row through `All` (status). `NextReady` takes its decisions from the same `decisionRows`, and AC-1's test proves the `next` half for a `proposed` row |
| AC-14 | `internal/state/decisions_test.go:109` | pass; base red (does not build) |
| AC-4 | `internal/state/decisions_test.go:123` | pass; base red (does not build). Checks the reasons in `Of("D-1").Notes` and that D-2 is `decided` |
| AC-15 | `internal/state/decisions_test.go:142` | pass; base red (does not build) |
| AC-13 | `cmd/factory/ownerjudge_test.go:102`, `internal/state/decisions_test.go:158` | pass; base red (fails) |
| AC-5 | `cmd/factory/ownerjudge_test.go:118` | pass; base red (fails). Text and `--json`, with the `--config` override set to sonnet/low |
| AC-6 | `cmd/factory/ownerjudge_test.go:144` | pass; base red (fails). The exact `read_first` set; the adapter's `read_first.all` file stays out |
| AC-7 | `cmd/factory/ownerjudge_test.go:170` | pass; base red (fails). The run-log line reads item D-3, step judge-owner, opus, high |
| AC-8 | `internal/state/owner_test.go:28` | pass; base red (does not build) |
| AC-9 | `internal/state/owner_test.go:47` | pass; base red (does not build) |
| AC-10 | `cmd/factory/ownerjudge_test.go:236`, `internal/state/owner_test.go:60` | pass; base red (fails). Covers an item (plan and item-file subjects) and a decision on `docs/D-1-judge` |
| AC-11 | `cmd/factory/ownerjudge_test.go:253` | pass; base red (fails, because the precondition `state T-1` reads needs-person). The skip itself is `pick`'s base behaviour for a non-`sf-` next, so the test's weight is in needs-person being reached |
| AC-12 | `internal/state/decisions_test.go:192` | pass; base red (does not build). Covers the questions `owner` route. The spec route without `owner` is `TestSpecJudge`, which sets `judges:` without `owner` (gotchas) |
| smoke | `make smoke` | `smoke: pass` (status, next and brief for T-1 at `sf-judge-spec`); no gate.md at the head |

Diff checks: `docs/decisions/` only gains D-055 (proposed), and no accepted decision is edited. `docs/design.md`, the logical and process views, scenario T-031, `docs/vision.md` (the out-of-scope line and the measures, per D-054 Consequences), process.md §6 and gotchas are updated. The item's `status` stays `in-progress`. The plan puts every AC-n in a stage and states its facts with file:line.

## Findings

- no findings
