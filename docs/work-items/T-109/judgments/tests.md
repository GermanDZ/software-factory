---
judge: tests
verdict: pass
sha: 418fe1c7e7b3d21d93bbce1ad7447a4f8a486131
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207194354-85fbe4c7f511
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/testload_test.go:69` (`TestTestLoad/T-109 AC-1`): runs the real `make -s -n test` with `TEST_P`/`TEST_PARALLEL` taken out of the environment, compares `-p`/`-parallel` with the Makefile's `?=` lines and bounds each to 1..7. On base: red (fails, `make -s -n test = "go test -count=1 ./..."`). | `ok  	github.com/GermanDZ/software-factory/tools/process	1.645s` |
| AC-2 | `tools/process/testload_test.go:83` (`TestTestLoad/T-109 AC-2`): `TEST_P=8 TEST_PARALLEL=8` as make arguments and from the environment both print `-p 8 -parallel 8`; each variable also overrides alone. On base: red (fails). | `ok  	github.com/GermanDZ/software-factory/tools/process	1.645s` |
| AC-3 | `tools/process/testload_test.go:101` (`TestTestLoad/T-109 AC-3`): `test-fast` starts with `make test`'s command prefix, `test-times` runs `<prefix> -json ./...` once, `check` is lint, test, build; under the defaults and under `TEST_P=6 TEST_PARALLEL=5`. On base: red (fails). | `ok  	github.com/GermanDZ/software-factory/tools/process	1.645s` |
| AC-4 | `[tried]`: load average and per-package time on the owner's machine depend on that machine and what else runs on it; no test reaches them (D-152 §2), so the mark is right. | waiting for a try |
| smoke | `make smoke` | `smoke: pass` |

Each test reaches the system: it runs the real `make` on the repository's real Makefile and reads the command it would run; the numbers it asserts come from the Makefile and from the overrides it passes, and with the change reverted every assertion fails (the `On base` column).

Diff checks: the `Makefile`, `tools/process/testfast_test.go` and `tools/process/testload_test.go` are in `checks:`; D-183 names the Makefile change and its reasons and, under Consequences, T-069's test following the new command; the new test file holds the item's own criteria. No decision is edited; D-183 is new. `docs/process.md` §3, `docs/architecture/development-view.md`, `CLAUDE.md`'s commands line and `docs/gotchas.md` are updated in the same branch. The item's `status: in-progress` claims nothing past the tests.

## Findings

- Nit: tools/process/testfast_test.go:78: the error message still reads `want go test -count=1 ./...` before its T-109 parenthesis, though the pattern now wants the `nice -n 10` prefix and `-p`/`-parallel`; say `want nice -n 10 go test -count=1 -p <n> -parallel <m> ./...`.
