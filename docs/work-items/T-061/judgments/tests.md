---
judge: tests
verdict: pass
sha: 488c132c30cecabf960026551ae6e83db8d5dcb5
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/testpackages_test.go:125` (`TestCmdFactoryTestsAreSeveralPackages`) | `--- PASS: TestCmdFactoryTestsAreSeveralPackages (5.12s)`; on base: red (fails). By hand, each package run alone with `go test -count=1 ./cmd/factory/<pkg>`: `statustest` ok 7.1s, `gatetest` ok 24.9s, `prtest` ok 20.1s, `mergetest` ok 20.7s, `claimtest` ok 17.6s, `sessiontest` ok 16.1s |
| AC-2 | `tools/process/testpackages_test.go:144` (`TestNoTestIsLostToTheSplit`) | `--- PASS: TestNoTestIsLostToTheSplit (3.50s)`; on base: red (fails). Across `cmd/factory`'s test files and `factorytest`, `t.Error*`/`t.Fatal*` calls are 1117 at origin/main and 1117 at the head, and `t.Run(` calls are 250 and 250 |
| AC-3 | `tools/process/testpackages_test.go:171` (`TestNoCriterionIsLostToTheSplit`) | `--- PASS: TestNoCriterionIsLostToTheSplit (3.70s)`; on base: red (fails) |
| AC-4 | `tools/process/testpackages_test.go:203` (`TestViewsNameTheTestPackages`) | `--- PASS: TestViewsNameTheTestPackages (0.07s)`; on base: red (fails). `make check` at the head: every package `ok`, `go build -o bin/factory ./cmd/factory`, 2:15 wall |
| AC-5 [tried] | none | waiting for a try. It is timed on hardware, so no test can reach it from outside and the mark stands. For the record, `make check` here: `cmd/factory/gatetest` 107s, `mergetest` 103s, `claimtest` 98s, `sessiontest` 91s, `prtest` 90s, `statustest` 41s, `cmd/factory` 34s |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: AC-5 is open and likely fails on timing (ship-notes, 5a80a26) | left: a person's try. No commit since touched it |
| Nit: AC-1's test runs each package with `-run '^$'` only (5a80a26) | left. I ran each package alone by hand: all six pass (see AC-1) |
| Nit: AC-2's `--- PASS` count is measured, not tested (5a80a26) | left |
| Nit: the done-commit branch of AC-2 and AC-3 has no test of its own (5a80a26) | left |
| Nit: `plugBuild` still runs `go build` per caller (5a80a26) | left |

## Findings

- no findings
