---
judge: tests
verdict: pass
sha: 7d75c11516d11e5e001751abfca6121fd8bca7a1
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207194354-85fbe4c7f511
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergetest/readonly_test.go:47` `TestEvidenceReadOnly/T-104_AC-1:…` | `--- PASS` (1.09s); On base: red (fails), `factory: tool evidence: usage: factory evidence <ID>` |
| AC-2 | `cmd/factory/mergetest/readonly_test.go:78` `TestEvidenceReadOnly/T-104_AC-2:…` | `--- PASS` (0.99s); On base: red (fails), no `1 of 1 criteria are not pass`, table differs from the worktree's |
| AC-3 | `cmd/factory/mergetest/readonly_test.go:97` `TestEvidenceReadOnly/T-104_AC-3:…` | `--- PASS` (0.97s); On base: red (fails), exit 1 on the flag |
| AC-4 | `cmd/factory/mergetest/readonly_test.go:128` `TestEvidenceReadOnly/T-104_AC-4:…` | `--- PASS` (0.97s); On base: red (fails), the refusal does not name `--read-only` and T-9 gets the usage error |
| smoke | `make smoke` | `smoke: pass` |

`go test -count=1 ./cmd/factory/mergetest -run TestEvidenceReadOnly`: `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 1.645s`, which also covers `TestEvidenceReadOnlyRemote` and `TestEvidenceReadOnlyNotPushed`.

Every test runs the factory in-process on a real cloned fixture with a pushed branch. Each assertion checks output the code produced: the tip's sha comes from `git rev-parse origin/<branch>`, the refs and worktree list are snapshotted before and after, and the worktree's HEAD and dirty file are read back. AC-2 compares the read-only table byte for byte with the worktree path's table for the same commit. Every criterion's test is red on the base with a failed assertion, not a build failure, so none passes without the change.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `--read-only` on a done item no branch claims reads the merged path and says nothing about the flag (53aa5c5) | left: no commit since names `internal/tools/evidence.go`; the scenario and D-185 state the behaviour |
| Nit: an override or `factory-tool-evidence` now receives `--read-only` through `ArgsOf` (53aa5c5) | left: no commit since names `internal/tools/registry.go`; same rule as gate's `--base` |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `readonly_test.go` sits in `mergetest` beside `evidence_test.go`. Its helpers carry the `ro` prefix (`roRepo`, `roSnapshot`, `roItem`), and every top-level test and subtest calls `t.Parallel()` first. |
| R-4 | held: `internal/tools/evidence.go` adds no `os.Stdout`, `os.Getenv` or bare `exec.Command`. It uses the package's `git` helper and `os.MkdirTemp`. |

Other diff checks: D-185 is a new decision. It was edited only on this branch, while still `proposed`, and the owner judge accepted it afterwards. No decision on `origin/main` was changed. The architecture views were updated in the same commits: the development view's `factory evidence <ID> [--read-only]` row, the logical view's `commands` row and the process view's tools row. A new scenario was added, `docs/architecture/scenarios/T-104.md`. The usage string now comes from `Args.Usage`: `usage: factory evidence <ID> [--read-only]`. The item's `status: in-progress` claims nothing the tests do not show.

## Findings

- no findings
