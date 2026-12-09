---
judge: tests
verdict: pass
sha: c9cfe1f4ea77a839d5ad5e01014388c8e854e11e
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/gatetest/credentials_test.go:24` `TestGateHoldsNoCredentials` "BUG-033 AC-1: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/gatetest 1.652s`; on base: red (fails) |
| AC-2 | `cmd/factory/gatetest/credentials_test.go:40` (smoke), `cmd/factory/mergetest/credentials_test.go:85` (evidence, head and base) | `ok …/cmd/factory/gatetest 1.652s`, `ok …/cmd/factory/mergetest 1.410s`; on base: red (fails) |
| AC-3 | `cmd/factory/prtest/credentials_test.go:124` `TestPRKeepsTheForgeCredentials` "BUG-033 AC-3: …" | `ok …/cmd/factory/prtest 2.055s`; on base: green, as the criterion describes behaviour the base already had (`factory pr`'s `gh` kept the operator's token); it guards that the lock does not reach the forge tools |
| smoke | `make smoke` | `smoke: pass` |

Each test runs the real command in-process (`cli.Run` through `shipGate`/`shipRun`) on a fixture repository with `GH_TOKEN`, `SSH_AUTH_SOCK` and a plain `SHIP_MARK` in the environment, and reads what the repository's own command wrote (`gate.log` and `smoke.log` committed on the branch, the evidence's log file, a fake `gh`'s file). The assertions match output the command produced, and `mark=[kept]` proves the plain environment still reaches it. AC-1 and AC-2 are red on the base with the branch's tests over it. AC-3 fails on an empty token file too (one `""` line is not `gh=[secret-gh]`). `internal/environ` `TestLocked` (a `testing/quick` property), `internal/tools`, `internal/runner` (the session lock, now calling `environ.Locked`) and `tools/process` (conformance, scenarios, views) also pass.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Pre-existing: gh's token in the system keyring is not hidden by an empty `GH_CONFIG_DIR` (ship-notes, b6b3400) | left |
| Pre-existing: a command can re-enable the global credential helper by unsetting `GIT_CONFIG_COUNT`, or push with an SSH key on disk or `GIT_SSH_COMMAND` (ship-notes, b6b3400) | left |
| Pre-existing: `remote.origin.pushurl` is multi-valued, so a push URL already in `.git/config` stays beside the lock's (ship-notes, b6b3400) | left |
| Pre-existing: git hooks run by the tools' own git calls see the operator's environment; the gate does not pass `core.hooksPath=/dev/null` (ship-notes, b6b3400) | left |
| Pre-existing: `commands.worktree` keeps the operator's environment (ship-notes, b6b3400) | left |
| Nit: `collectEvidence` makes the locked environment's temporary directory before it knows a command will run (ship-notes, b6b3400) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the three new test files sit in `gatetest`, `mergetest` and `prtest`, their top-level tests and subtests call `t.Parallel()` first, and their package-level names carry the file's prefix (`credsEnv`, `credsLine`) |
| R-4 | held: `internal/tools` and `internal/runner` start the commands with the environment they were given (`childEnv` → `environ.Locked`); no `os.Stdout`, `os.Getenv` or bare `exec.Command("gh", …)` is added |

## Other checks

- Decisions: D-202 is new and accepted by the owner judge (its verdict is on the branch); D-096 is not edited, and D-202 extends it.
- Docs: the development view (`internal/environ`'s `Locked`, `CredentialVars`), the physical view (the gate, smoke and evidence lock; adopt and walk named as keeping the operator's environment), scenario BUG-033, scenario T-041 and a gotcha are updated with the code.
- The item's `status` stays `in-progress`.

## Findings

- Nit: internal/tools/shell.go:58: `lockedEnv` makes its directory with `os.MkdirTemp("", …)`, which reads the process's `TMPDIR`, not the command's given environment; harmless (the directory is the tool's own, as `Runner.lockedEnv`'s `os.TempDir` fallback already is), but `environ.Get(env.Environ, "TMPDIR")` would keep R-4's spirit.
