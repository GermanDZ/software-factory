---
judge: tests
verdict: pass
sha: 37ef9f846825ad8a47c433fa87690ef2284a2234
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/testgit/testgit_test.go:68` (`TestEnv/T-068 AC-1: …`) | `ok github.com/GermanDZ/software-factory/internal/testgit 0.575s`. On base it reads `red (does not build)`, since the helper did not exist. Run by hand at base config with git 2.56, three commit/push/fetch rounds started 9 `git maintenance run --auto` processes (argv[1] `maintenance`, which the test matches), so without the helper's config the assertion would fail. The test reads real git trace2 output and real `git config` output, with a hostile global config ahead of `Env()` in the environment. |
| AC-2 | `tools/process/testgithostile_test.go:18` (`TestOperatorConfigStaysOut/T-068 AC-2: …`) | `ok github.com/GermanDZ/software-factory/tools/process 3.920s`. On base it reads `does not build`. Run by hand on `origin/main`'s tree under the same hostile global config (gpgsign, `gpg.program=false`, a failing pre-commit hook), `TestFixturesCopyOneBase` gives `FAIL …/internal/state` and `FAIL …/internal/runner`, so the assertion fails on base, as the criterion says. The test first proves that the config is hostile (a probe commit fails). |
| AC-3 | `tools/process/testgit_test.go:168` (`TestEveryGitTestTakesTheSharedConfig/T-068 AC-3: …`) | `ok github.com/GermanDZ/software-factory/tools/process 3.920s`. On base it reads `does not build`. The assertion would fail on base: `internal/state`, `internal/runner`, `internal/items`, `internal/brief` and `internal/tools` had no wiring, and `factorytest/bin.go`, `dashboard_test.go`, `bench_test.go`, `gitfixture.go`, `gitcat_test.go` and `nextid_test.go` named `GIT_CONFIG_NOSYSTEM`. It scans the real module through `go list` and the parsed files, and the 12 packages it must find guard against an empty scan. My own grep of every test package agrees: each one that runs git has a `TestMain` calling `testgit.Main`, `testgit.Setup` or `factorytest.Main`, and the names appear only in `internal/testgit` and the two named exceptions. |
| AC-4 | none: `[tried]`, `waiting for a try` | Not mine to refute. The mark stands: the criterion is CPU time on an 8-core Mac and a count over a whole `make test` run, which a test cannot reach from outside at a stable cost. Its first half is reached in small by AC-1. |
| smoke | `make smoke` | `smoke: pass` (no `gate.md` at the head yet) |

Beyond the criteria: `go test -count=1 ./...` passes at the head (exit 0). It passes again with `GIT_CONFIG_GLOBAL` set to the hostile config above (exit 0), so no package's tests read the operator's global config.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: AC-3's scan counts a package as running git by the string literal `"git"` or a test-only import (56b4c3d) | left |
| Nit: AC-3's file check fails on any mention of the two variable names, comments included (56b4c3d) | left |
| Nit: `tools/process`'s git on the real checkout no longer reads the operator's `safe.directory` (56b4c3d) | left |
| Nit: the test git config holds no identity (56b4c3d) | left |

## Findings

- no findings
