---
judge: tests
verdict: pass
sha: b3ff6d42e4579333820a2a2361911dc61de77f30
step_hash: 444dd2d30724
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | cmd/factory/sessiontest/tmpdir_test.go:70 `TestSessionTmpdir/BUG-050 AC-1: …` (the built binary, `factory step T-1`, a fake claude recording its argv) | `--- PASS` (0.97s); `ok github.com/GermanDZ/software-factory/cmd/factory/sessiontest 1.991s`. On base (merge-base code with the branch's tests laid over, run by hand): `--- FAIL … tmpdir_test.go:76: the session was given no --settings` |
| AC-2 (sandbox) | internal/runner/sessionenv_test.go:28 `TestSessionSettingsEnv/BUG-050 AC-2: …` (a real `Runner.Step` under `sandbox-exec`, the fake records `--settings` and its own `TMPDIR`) | `--- PASS` (0.56s); `ok github.com/GermanDZ/software-factory/internal/runner`. On base: `--- FAIL … sessionenv_test.go:44: --settings "": unexpected end of JSON input` |
| AC-2 (no TMPDIR) | cmd/factory/sessiontest/tmpdir_test.go:94 `TestSessionTmpdir/BUG-050 AC-2: …` | `--- PASS` (0.96s). Green on base too: it is the half of AC-2 that says the session "starts as today", base behaviour the criterion names |
| AC-3 [tried] | none: waiting for a try | Needs the real Claude CLI's Bash tool and `fs_usage` on the operator's machine; no test can reach the CLI's Bash tool from outside, so the mark stands |
| AC-4 | steps/parallelism_test.go:11 `TestTestParallelism/BUG-050 AC-4: …` (reads the generated `skills/sf-build/SKILL.md` and `skills/sf-judge-tests/SKILL.md`) | `--- PASS`; `ok github.com/GermanDZ/software-factory/steps 0.008s`. On base: `FAIL … parallelism_test.go:34: sf-judge-tests has no line naming all of […]` |
| smoke | `make smoke` | `smoke: pass` |

`factory evidence BUG-050` was run first; its Mutants column ran past the session's 20-minute limit and was stopped before printing, so the On base column above was run by hand: `git archive` of the merge-base into a temporary directory, the branch's four test files copied over, each criterion's test run with `go test -count=1`. `go test ./steps ./tools/process` also pass at the head (skills match their steps; criteria named). T-125 AC-2's test (`cmd/factory/sessiontest/settings_test.go`), loosened to accept the runner's env-only `--settings`, still checks that the block holds only `env` and only the six named variables, and passes.

The change to `steps/judge-tests.md` (a path the adapter's `checks:` names) is named by D-240 §4, which gives its reason: the parallelism line lives in the steps because a factory session reads its brief before `CLAUDE.md`. The decision is new (appended), accepted by the owner judge; no accepted decision is edited. `CLAUDE.md`, `docs/process.md`, `docs/gotchas.md` and the architecture views are updated. The item's `status: in-progress` claims nothing beyond the tests.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: `GOPROXY` not carried in the `--settings` block (174ca478) | left: no commit since changed `internal/runner` |
| Not checked: what dropped `TMPDIR` in T-143's session not reproduced on claude 2.1.353 (174ca478) | left: AC-3's try covers it |

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held: `steps/build.md` and `steps/judge-tests.md` changed with their skills, which match `go test ./steps`; no `{{`, no new field, judgment lists unchanged |
| R-3 | held in placement (`sessiontest`, the session command group) and `t.Parallel()` first; the new file's helpers are not prefixed for it (see the Nit) |
| R-4 | held: `withSettings` reads `environ.Get(cmd.Env, …)`, the sandbox's change `environ.Get(env, …)`; no `os.Getenv` or `os.Stdout` added |
| R-6 | held: the line added to `steps/judge-tests.md` is prose, not a `- ` list |

## Findings

- Nit: cmd/factory/sessiontest/tmpdir_test.go:16: the new file's helpers `settingsEnv` and `runnerSettingsVars` are not prefixed for their file as R-3 asks (`tmpdirSettings`, `tmpdirVars`), so a parallel branch adding a `settingsEnv` in `sessiontest` would not compile beside it; rename them with the file's prefix
