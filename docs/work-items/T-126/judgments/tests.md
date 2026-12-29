---
judge: tests
verdict: pass
sha: 2e9ab80192b60e0f9ad64d77e216c7392684eaeb
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

`factory evidence T-126` did not finish: the judge's Bash tool stopped it after about 20 minutes, while it was still in its Mutants pass, so it printed no table. The killed run left its `factory-mutant-` scratch worktree registered; the judge removed it. The `On base` column below was worked out by hand instead. In a detached worktree at `git merge-base HEAD origin/main`, with the branch's `internal/runner/sandbox_test.go`, `internal/adapter/sandbox_test.go` and `internal/sandbox/` checked out over it, `go test -count=1 -vet=off -run '^$' ./internal/runner` reads `red (does not build)`: `r.sandboxFind undefined`, `r.sandboxListen undefined`. On the assertions themselves: on the base, AC-1's outside writes, AC-5's read of `$HOME/.ssh/id_test` and AC-2's direct connect would all succeed, because no fence exists there, and AC-4's `Step` would return no error. So those assertions would fail on the base. AC-3 describes behaviour the base already has ("a session starts as today"), so a base green is expected there.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/sandbox_test.go:164` `TestSandbox/T-126 AC-1: …writes outside … fail and leave no file; inside they succeed`, and `:198` `TestSandbox/T-126 AC-1: … make check in its worktree still passes`. Both run the real `/usr/bin/sandbox-exec` through `Runner.Step`, with a shell fake whose exits are recorded, and check that the files are absent afterwards | `--- PASS` (1.40s, 1.61s); `ok github.com/GermanDZ/software-factory/internal/runner 1.624s`; On base: red (does not build) |
| AC-2 | `internal/runner/sandbox_test.go:256` `TestSandboxNetwork/T-126 AC-2: …`. The allowed host is reached through the real proxy with `curl -p`. The denied host fails, and the refusal is logged. A direct connect to `192.0.2.1` fails with `Operation not permitted` | `--- PASS` (1.32s); On base: red (does not build) |
| AC-3 | `internal/runner/sandbox_test.go:209` `TestSandbox/T-126 AC-3: …`. With `sandbox` unset and `network` holding non-host values, the adapter parses, the outside write and the `.ssh` read succeed, and the session gets no `factory-session-` TMPDIR, no `*_PROXY` and no `.sb` | `--- PASS` (1.39s); On base: red (does not build); base behaviour by its wording |
| AC-4 | `internal/runner/sandbox_test.go:317` `TestSandboxCannotStart/T-126 AC-4: … (no wrapper)`, `(a wrapper that cannot run a command)`, `(a proxy that does not come up)`. In each, `Step` errors with `session.sandbox is on and the sandbox cannot start: <why>`, with no worktree, no run log and an unchanged origin. `cli.go:392` prints `Step`'s error for `factory step` | `--- PASS` (0.49s, 0.49s, 0.50s); On base: red (does not build) |
| AC-5 | `internal/runner/sandbox_test.go:233` `TestSandbox/T-126 AC-5: …`. `cat $HOME/.ssh/id_test` fails under the sandbox, and AC-3's case is the control where it succeeds | `--- PASS` (1.38s); On base: red (does not build) |
| smoke | `make smoke` | `smoke: pass` |

Also run: `go test -count=1 ./steps ./internal/sandbox ./internal/adapter ./tools/process`, all `ok`.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: a rename gets around the auto-memory and `worktreeAdmin` denials (`internal/sandbox/sandbox.go`) (a40d0b74) | left: D-217's known limit. No commit since a40d0b74 touches `internal/sandbox/sandbox.go` |
| Not checked: `~/.claude.json` stays writable, so an `mcpServers` entry reaches the operator's next hand-run session (a40d0b74) | left: D-217's known limit; a later item (a per-runner `CLAUDE_CONFIG_DIR`) |
| Not checked: the shared `GOCACHE` and `GOMODCACHE` are writable (a40d0b74) | left: D-217 §3 makes this choice; a later item gives sessions a local cache |
| Not checked: the network fence allows every loopback port (a40d0b74) | left: D-218 §3 makes this choice and names it as a known limit |
| Not checked: the real-session check and `sandbox-exec -f <profile> make check` on this repository were not run (a40d0b74) | left: they are for the ship to run before the pull request |

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/inception.md` and `skills/sf-inception/SKILL.md` change together, and `go test ./steps` is ok |
| R-4 | held: `internal/runner/sandbox.go` reads the environment through `environ.Get` and starts `go` through `environ.Command`. It has no `os.Stdout`, no `os.Getenv` and no bare `exec.Command` |
| R-5 | held: `session.sandbox` and `session.network` are in the logical view's `session` paragraph, in a commented line in each `examples/*.yml` and in `steps/inception.md`. Their defaults are false and none, and the comment gives the reason. Neither is a path field |

The decision logs are only appended to: D-217 and D-218 are new, and their later edits only change their status to accepted, with the owner judge's verdict beside it. D-216 is unchanged. The physical, process, logical and development views, a scenario and the gotchas all name the new package and its flow. The item's `status` reads in-progress.

## Findings

- no findings
