---
judge: tests
verdict: pass
sha: e8928b4a26b6f5267a59918b9ac8cdb383fc4001
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/{claimtest,gatetest,mergetest,prtest,sessiontest,statustest}/inprocess_test.go:12` (`TestInProcess`, through `factorytest.Parity`, `cmd/factory/internal/factorytest/parity.go:39`); `cmd/factory/sessiontest/inprocess_home_test.go:13` | `--- PASS: TestInProcess/T-064_AC-1:_status,_next,_brief,_claim,_new_item_and_gate_print_and_exit_the_same_in-process_as_through_the_binary,_and_the_helpers_start_no_binary` in each of the six packages (3.1–3.2s); `--- PASS: TestInProcessPluginHome/T-064_AC-1:_…` (0.15s). On base: red (does not build): `factorytest.Parity` and `cli.Run` do not exist there, and the test needs both. The assertion compares what the binary and `cli.Run` each print on fixtures rebuilt at the same path with git dates pinned, and checks that the wrapper log is empty after the in-process run and has one line per command after the binary run, so it fails on any output that differs. It also requires one command that passes and one that fails with `factory: ` on stderr. |
| AC-2 | `cmd/factory/statustest/concurrent_test.go:70` | `--- PASS: TestInProcessConcurrent/T-064_AC-2:_eight_in-process_factory_commands_at_once,_…` with run0–run7 each passing in parallel. `go test -race -count=1 ./cmd/factory/...`: all seven packages `ok` (claimtest 60.0s, gatetest 70.2s, mergetest 63.0s, prtest 62.0s, sessiontest 57.9s, statustest 43.0s, cmd/factory 8.4s). On base: red (does not build, no `factorytest.Run`). Each fixture has its own title and its own `factory-tool-only<i>` on its own `PATH`. The test checks that each run's brief names only its own title and that `tools` lists only its own tool, so a shared environment or directory would fail it. |
| AC-3 | `cmd/factory/binary_test.go:40` (`TestBinary`, subtests at :47, :54, :67, :85, :105, :118) | All six `--- PASS: TestBinary/T-064_AC-3:_…`: the version stamp `v9.9.9-t064`; exit 1 with `factory: unknown command` and exit 0 on `status --help`; a run from a removed directory; the plugin and the `claude` found on `PATH`; a tool that sees the shell's env and `FACTORY_ID`; SIGTERM ending `dashboard` with exit 0. `binBuild` builds the real binary and every subtest execs it. On base: red (does not build, the package's `helpers_test.go` imports `internal/cli`). `make smoke` passes (row below). |
| AC-4 | `tools/process/inprocess_test.go:31`, `:81` | `--- PASS: TestNoTestIsLostToInProcess/T-064_AC-4:_go_test_-list_names_every_top-level_test_…` (5.42s); with `T064_PASS_COUNT=1`: `--- PASS: …/T-064_AC-4:_go_test_-count=1_-v_reports_at_least_as_many_---_PASS_lines,_…` (207.37s), which logged `--- PASS lines: 801 at f3d1ced…, 832 here`. `git merge-base HEAD origin/main` is `f3d1ced`, the test's `beforeT064`. On base: red (fails), but only because `go test -list ./...` cannot build the branch's tests over the base's code. The criterion says nothing is lost against the base, which the base satisfies trivially, so this red is expected and is no finding. |
| AC-5 [tried] | none | waiting for a try. The mark fits: the criterion is wall-clock time on a stated idle 8-core Mac, which no test in this suite can measure for itself. |
| smoke | `make smoke` | `smoke: pass` (status names T-1 ready sf-judge-spec; next is T-1; brief T-1 names sf-judge-spec) |

## Earlier findings

No earlier tests verdict exists on this branch (`git log --first-parent -p -- docs/work-items/T-064/judgments/tests.md` is empty). The earlier round is the ship notes' `## Not checked`, written at 198edd0. The only commit outside docs/work-items since then is a3c1b5e. It changes `cli.go` and `plugin.go` only for `adopt`'s path and `FACTORY_PLUGIN_DIR`, and none of the code the lines below name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: AC-5 not met on this machine under load; the person trying AC-5 judges it (198edd0) | left: AC-5 is `[tried]`, so it goes to a person's try. Under load 8–28, the race run took 58–70s per slow package. |
| Nit: `T-064 AC-4`'s pass count runs only with `T064_PASS_COUNT=1` (198edd0) | left: I ran it here, 801 → 832 `--- PASS` lines, pass |
| Nit: the dashboard's budget reads and forge writes still use the process's environment (D-102 §4) (198edd0) | left |
| Nit: engines built through `r.Engine` are not closed when `Run` returns (198edd0) | left |
| Nit: in-process `run` and `dashboard` register a SIGINT/SIGTERM handler for the test process (D-102 §5) (198edd0) | left |
| Nit: `Run` takes `stdin` and gives it to no command (198edd0) | left |
| Nit: the removed-directory regression test passes on macOS before the fix too (198edd0) | left |

## Findings

- no findings
