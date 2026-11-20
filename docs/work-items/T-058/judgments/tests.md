---
judge: tests
verdict: pass
sha: 0742e877ee55892d5198373c3d180f5cf45dc951
---

## Criteria

`factory evidence T-058` at 0742e87: every row `pass` at the head, and every row `red (fails)` on the base (424ed3e) with the branch's tests over it: failed assertions, not a build failure (the base's `tools.Worktree` never runs the command: "commands.worktree never ran", "ran 0 times", "factory step exited 0 with a failing commands.worktree"). AC-5 describes behaviour the base already had (no command, worktrees made and reused as before). Its row is red on the base only because the column runs the whole package, where AC-1 and AC-4 fail beside it; that is expected, and no finding.

Each test runs the real binary or `cli.Run` against temporary git repositories with an adapter whose `commands.worktree` is a shell line, and asserts on what the command and the factory left behind: the symlink resolved with `EvalSymlinks`, the record file the command wrote, stderr, `git worktree list`, `refs/heads`, `ls-remote`, the run log through `factory log --raw`, and the fake `claude`'s `prompt`/`pwd`/`ready` files. None of them asserts a value the test only passed in.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/claimtest/worktreecmd_test.go:45` `TestClaimWorktreeCommand` "T-058 AC-1: …" | `--- PASS` (0.50s); `ok github.com/GermanDZ/software-factory/cmd/factory/claimtest 2.449s` |
| AC-2 | `cmd/factory/sessiontest/worktreecmd_test.go:99` (claim before it), `:117` (the runner's own `tools.Worktree`, judge-questions) | both `--- PASS`; `ok github.com/GermanDZ/software-factory/cmd/factory/sessiontest 6.683s` |
| AC-3 | `cmd/factory/sessiontest/worktreecmd_test.go:140` (two claims, two steps, one line) | `--- PASS` (1.59s) |
| AC-4 | `cmd/factory/claimtest/worktreecmd_test.go:88` | `--- PASS` (0.71s) |
| AC-5 | `cmd/factory/claimtest/worktreecmd_test.go:133` | `--- PASS` (0.66s) |
| AC-6 | `cmd/factory/sessiontest/worktreecmd_test.go:208` (in the claim before the step), `:215` (in the runner's own worktree) | both `--- PASS` |
| smoke | `make smoke` | Under this session's environment: `fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`, `make: *** [smoke] Error 128`. That is the session's push block (T-041: `GIT_CONFIG_COUNT`/`KEY_0=remote.origin.pushurl`) reaching `smoke.sh`'s own `git push`, not this branch, which does not touch `tools/smoke` or the Makefile. With those variables cleared (`env -u GIT_CONFIG_COUNT -u GIT_CONFIG_KEY_0 … make smoke`): `smoke: pass`. |

Also run: `go test -count=1 ./internal/tools ./internal/runner ./tools/process`: all `ok`. This includes the adopt tests, which still pass on the shared `tools.RunCommand`, and `TestWorktreeCommandFailureRemovesALockedWorktree`.

Diff checks: D-081 is not edited. D-110 is new, supersedes D-081 §3 and reads accepted with its owner verdict. The logical, process, physical and development views, scenarios 12 and T-036, the new scenario T-058 and the gotcha all describe the new behaviour, and no "only adopt runs it" line is left. The item's `status: in-progress` claims nothing the tests do not show. `FACTORY_SOURCE` is the main worktree as D-110 §1 says: `root` is reassigned from `mainWorktree` at `internal/tools/worktree.go:40` before `filepath.Abs(root)`.

## Earlier findings

No earlier tests verdict on this branch. The lines below are `ship-notes.md`'s Not checked, written in bcef396, the branch's last commit outside `docs/work-items`; no commit since has changed a file they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: a worktree whose fill is killed mid-way is left and reused unfilled; the cleanup runs only when `commands.worktree` returns (bcef396) | left |
| Nit: a hanging `commands.worktree` holds claim, step and an unattended `factory run`, with no timeout and no progress line (bcef396) | left |
| Nit: every `tools.Worktree` failure in a step, not only the command's, is now a `runner.ToolError` (bcef396) | left |
| Nit: `commands.worktree` gets `FACTORY_SOURCE` and no other `FACTORY_*` variable (bcef396) | left |
| Nit: no T-058 test runs `factory run` (bcef396) | left |

## Findings

- Nit: cmd/factory/claimtest/worktreecmd_test.go:133: AC-5 says "claim and steps", but its test runs only claims; the step half rests on the existing `TestToolsAroundTheSession`. Smallest fix: one `factory step` with no `commands.worktree` in the same subtest, asserting the worktree is made and nothing runs.
- Nit: cmd/factory/claimtest/worktreecmd_test.go:58: AC-1 runs claim from the main checkout, so it cannot tell `FACTORY_SOURCE` = main worktree from `FACTORY_SOURCE` = the directory factory runs in. The code is right (`internal/tools/worktree.go:40`), but no test holds it. Smallest fix: run the claim with `--repo` set to a linked worktree and expect the main checkout.
- Pre-existing: tools/smoke/smoke.sh:17: the smoke resets `GIT_CONFIG_GLOBAL`/`GIT_CONFIG_NOSYSTEM` but not `GIT_CONFIG_COUNT`/`GIT_CONFIG_KEY_n`/`GIT_CONFIG_PARAMETERS`, so inside a factory session (origin's push URL pointed at nothing, T-041) its `git push` fails with exit 128. Smallest fix: `unset GIT_CONFIG_COUNT GIT_CONFIG_PARAMETERS` next to the exports.
