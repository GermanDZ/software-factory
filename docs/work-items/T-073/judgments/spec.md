---
judge: spec
verdict: pass
sha: 12a5c060d78d98223114461def8868b8433b78a8
step_hash: 39a04210de02
release: v0.2.1-0.20261122182420-54c13180d79d
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2: each is `make smoke` (`tools/smoke/smoke.sh`, Makefile:42-43) exiting 0 with one set of git config variables in its environment, which a test can check by running the script |
| 2 one session's worth | yes | one test file with two cases; the fix is already in `tools/smoke/smoke.sh:17-26` |
| 3 scope in and out | yes | Scope: in, the test with both cases; out, other git environment variables and any other change to the smoke |
| 4 no open call | yes | Notes: the draft decision now says where the test goes (`tools/smoke/smoke_test.go`, its own package), that it is the first test to run the real script (true: gatetest only runs a fixture `ci/smoke.sh`), that `make test-fast` and `make test` run it (true: `FAST_PKGS` leaves out only cmd/factory's command-test packages, Makefile:25), and that the binary comes from the script's own build (smoke.sh:15) |
| 5 within the vision | yes | a regression test for this repository's own smoke command (D-033 §7) |

## Findings

None. The previous verdict's one finding, the false claim in Notes that gatetest already ran `smoke.sh`, is fixed. One thing for the build to note, not a finding: `tools/process/testgit_test.go` checks the git isolation of test packages that start git, and a new `tools/smoke` package is a new row in `docs/architecture/development-view.md` (D-008).
