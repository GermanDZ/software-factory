---
judge: tests
verdict: fail
sha: beb7a9224129c362944c948c73f50ab6296b81e3
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/bench/bench_test.go:183` `TestBench` "T-016 AC-1: make bench builds a fresh repository and bare origin from the brief, runs inception and factory run within the budget, and never copies the holdout" | `--- PASS: TestBench/T-016_AC-1:_… (2.60s)`; `ok github.com/GermanDZ/software-factory/tools/bench 12.316s`; on base: red (does not build: `bench` is new) |
| AC-2 | `tools/bench/bench_test.go:327` `TestBenchReport` "T-016 AC-2: the run writes report.json and prints per item and in total steps, first-attempt steps, retries, cost and cycle time, the factory version, each step's model and the holdout's passed and total checks" | `--- PASS: TestBenchReport/T-016_AC-2:_… (2.39s)`; on base: red (does not build: `bench`, `Report` are new) |
| AC-3 | `tools/bench/bench_test.go:390` `TestBenchReport` "T-016 AC-3: a result whose own tests pass and whose holdout has a failing check shows both numbers side by side and exits 0" | `--- PASS: TestBenchReport/T-016_AC-3:_… (2.40s)`; on base: red (does not build) |

Each base red is "does not build" because `tools/bench` is a new package. Reading the tests shows each assertion would fail without the change. The tests run the real `factory` binary, which drives real bare and cloned git repositories through the real graph with a fake `claude`. AC-1 scans every file and every git object under the output directory for the holdout's marker. AC-2 reads `report.json` and the table that `runner.Report` folded from the run log those sessions wrote, and compares the models against the step library, not against a value the test supplies. AC-3's 2/2 count comes from `go test -json` run in the cloned result, and its 2/3 comes from the fixture holdout's TAP. `make check` passes at this head. The decisions D-030, D-031 and D-032 are new files with status `proposed`, and no existing decision is edited. Scenario 19, the development view, the physical view, the gotchas and CLAUDE.md are updated. The item's status reads `in-progress`, which claims no more than the tests show.

## Findings

- tools/bench/report.go:261: AC-2 asks for cycle time "per item and in total", but the totals row prints an empty CYCLE cell, and `report.json`'s `total.cycle_seconds` is null because `runner.Totals` (internal/runner/report.go:126) sums no cycle. The AC-2 test (tools/bench/bench_test.go:378) checks the totals line only for `3/3` and `$1.00`, so its name claims more than it asserts. Smallest fix: set the total's cycle to the run's span (the first session's start to the end of the last ship that advanced, or `finished - started`), print it in the totals row, and assert it in the AC-2 test. Or record a proposed decision that a total has no cycle time and narrow AC-2's wording to match.
