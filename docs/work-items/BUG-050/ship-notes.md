# BUG-050 ship notes

Cause: `runner.claudeWith` (`internal/runner/runner.go:1759`, `sessionSources` at `:2249`) gives every session `--setting-sources ''` and no `--settings`, so since T-125 nothing the runner controls tells Claude Code's Bash tool which `TMPDIR` to use; the session's shell commands depended on the CLI passing its process environment through, which T-143's session showed it did not. `CLAUDE.md:26` invited `TEST_P=8 TEST_PARALLEL=8` "on an idle machine", which a session cannot judge, and no step said otherwise.

Fix: `runner.withSettings` passes `--settings '{"env":{…}}'` with `TMPDIR`, `GOTMPDIR`, `GOCACHE`, `GOMODCACHE`, `TEST_P` and `TEST_PARALLEL` from the session's final environment (the sandbox's per-session ones when it is on); the build and tests-judge steps say to keep the Makefile's parallelism. D-240.

Review: the head is the one the tests judge passed (b3ff6d4); no commit outside `docs/work-items` since its verdict, so `/code-review` and the acceptance reviewer did not run. Merging origin/main was a no-op. `make check` run here did not finish inside the session's time limit (the machine is shared) and was stopped; the runner's `gate` runs it after the session. Owed after the merge: AC-3 [tried], `bin/factory step <ID>` with `TMPDIR`/`GOCACHE` on the scratch volume.

Gotchas: `make check` can outlast the Bash tool's 600000 ms limit on a loaded machine.

## Not checked

- Nit: cmd/factory/sessiontest/tmpdir_test.go:16: the new file's helpers `settingsEnv` and `runnerSettingsVars` are not prefixed for their file as R-3 asks (`tmpdirSettings`, `tmpdirVars`); left because a fix outside `docs/work-items` would send the branch back to the tests judge for a naming nit.

- Nit: `GOPROXY` is not carried in the `--settings` block, though the sandbox pairs its `GOMODCACHE` with a `file://` `GOPROXY` (code review). A proxy URL can hold a credential and argv is readable by local processes; on claude 2.1.353 the process environment reached the Bash tool in every try (D-240), so the sandbox's `GOPROXY` arrives that way.
- Nit: what dropped `TMPDIR` in T-143's session was not reproduced on claude 2.1.353 (D-240's Context); `--settings` reaches the Bash tool either way, and AC-3's try checks it on the operator's machine.
- Pre-existing: the gate at 758b818 failed once on `TestASessionPastItsTimeout` (`cmd/factory/sessiontest/timeout_test.go:127`: "came back 11m40s after the session started" in a test that ran 5.7s, so the run log's start time and the test's clock disagreed, as after a wall-clock step on a loaded machine). The package passes alone and whole (`go test -count=1 ./cmd/factory/sessiontest`, and the test three times); the branch does not touch that test or the timeout code. Left as a flake; the runner's `gate` runs again.
