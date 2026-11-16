---
judge: tests
verdict: pass
sha: 6d7f6981c5dbadf38911a4e45dab2e0dae5a69b3
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/benchmarks_test.go:28` `TestShareShedBrief` "T-043 AC-1: …" | `ok github.com/GermanDZ/software-factory/tools/process 7.488s` (PASS; On base: red, the brief and README are new) |
| AC-2 | `tools/process/benchmarks_test.go:164` `TestShareShedHoldout` "T-043 AC-2: …" | `ok github.com/GermanDZ/software-factory/tools/process 7.488s` (PASS; On base: red, no holdout or stub) |
| AC-3 | `tools/process/benchmarks_test.go:211` `TestShareShedHoldout` "T-043 AC-3: …" (four switches, checks 7–10) | `ok github.com/GermanDZ/software-factory/tools/process 7.488s` (PASS; On base: red) |
| AC-4 | `tools/process/benchmarks_test.go:334` `TestBenchmarksAreWellFormed` "T-043 AC-4: …" | `ok github.com/GermanDZ/software-factory/tools/process 7.488s` (PASS; On base: red, no `benchmarks/`) |
| AC-5 | `tools/bench/bench_test.go:300` `TestBench` "T-043 AC-5: …" | `ok github.com/GermanDZ/software-factory/tools/bench 8.170s` (PASS; On base: red, "no benchmark shareshed") |
| smoke | `make smoke` | `smoke: pass` |

Every test reaches the system: AC-1 reads the committed brief and README and hashes the real prefix; AC-2 and AC-3 run the committed `holdout/run` (100755) against the committed stub through `make serve`, parse its TAP, dial the port afterwards and hash the stub tree before and after; AC-4 runs `benchmarkProblems` on the real `benchmarks/` and on a temp tree with each fault; AC-5 runs `bench` with the Makefile's flags against the real `benchmarks/shareshed` and reads `report.json` (total 10, ten checks) and scans `repo`, `origin.git` and `repo-worktrees` for every holdout file's bytes. Every one is red on the base. The assertions read output the holdout and the tool produced, not values the tests supplied: the AC-3 table expects exactly one `not ok` per switch at the composition's number, which a holdout ignoring the switch would fail. `make check` passes at the head. Decisions D-072–D-074 are new files with their owner verdicts; no existing decision is edited. Scenario 19, the development view, `docs/gotchas.md` (the stale exclude line rewritten) and `benchmarks/README.md` follow the change. The item's `status: in-progress` claims no more than the tests show.

## Findings

- no findings
