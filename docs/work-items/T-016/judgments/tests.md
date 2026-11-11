---
judge: tests
verdict: pass
sha: 671be50af988c97e3d73ad2c981702c9d76cdf41
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/bench/bench_test.go:184` `TestBench` "T-016 AC-1: make bench builds a fresh repository and bare origin from the brief, runs inception and factory run within the budget, and never copies the holdout" | `--- PASS: TestBench/T-016_AC-1:_… (2.67s)`; `ok github.com/GermanDZ/software-factory/tools/bench 11.820s` |
| AC-2 | `tools/bench/bench_test.go:332` `TestBenchReport` "T-016 AC-2: the run writes report.json and prints per item and in total steps, first-attempt steps, retries, cost and cycle time, the factory version, each step's model and the holdout's passed and total checks" | `--- PASS: TestBenchReport/T-016_AC-2:_… (2.39s)` |
| AC-3 | `tools/bench/bench_test.go:404` `TestBenchReport` "T-016 AC-3: a result whose own tests pass and whose holdout has a failing check shows both numbers side by side and exits 0" | `--- PASS: TestBenchReport/T-016_AC-3:_… (2.38s)` |

On base (52e2890) all three read `red (does not build)`: `tools/bench` does not exist there (`undefined: bench`, `Report`, `parseTAP`), so no base behaviour passes them. Read against the assertions:

- AC-1 reaches the system: a real `factory` binary (built in `TestMain` with a stamped version), real git, a bare `origin.git` checked with `rev-parse --is-bare-repository`, origin's `main` holding `status: done` that only the fake ship can push, the run log read through `runner.ReadLog` with an `inception` and a `ship` that reached `done`, and the item's worktree in `repo-worktrees`. The holdout check is not vacuous: the scan is first shown to find the marker in `testdata/tiny/holdout`, then finds it in no file and no git object under the output. The budget half is held by "the run gets the budget inception left" ($0.70 less $0.50 lets build run and stops ship) and "a budget inception spends runs no step".
- AC-2's values are produced by the run, not handed in: steps, first-attempt steps and costs are folded from the log the fake's sessions wrote, the version from `factory version` of the stamped binary, each step's model from the log compared against the step library, the holdout's 2/3 from parsing the fixture holdout's TAP, the total's cycle time against the run's first start and last ship, and the printed table's header, rows, totals and models lines. Deleting `fold`, `print`, the models map or `runHoldout` fails it.
- AC-3 checks `own_tests` from running the result's gate and counting `go test -json` (2/2), one table line holding `own tests 2/2` before `holdout 2/3`, and `bench` returning nil, which `main` turns into exit 0 (`tools/bench/main.go:26-31`).

Diff checks: decisions D-030, D-031 and D-032 are new files; no decision is edited. The development view (layout, package map, test layers, Makefile line), physical view, scenario 19 (the planned row removed), `CLAUDE.md`'s commands and `docs/gotchas.md` are updated with the change, and `go test ./tools/process ./steps` passes. The item reads `status: in-progress`, no more than the tests show. Stage 3 (the ShareShed brief and holdout under `benchmarks/`) carries no criterion and is not on this branch; the plan lets each stage merge on its own.

## Findings

- no findings
