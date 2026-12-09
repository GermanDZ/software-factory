---
judge: tests
verdict: pass
sha: c696b358ab3e7ead567e7ffb18db98f4c5615087
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/sessiontest/timeout_test.go:112` `TestASessionPastItsTimeout` "T-110 AC-1: …" | `--- PASS` (5.06s); `ok github.com/GermanDZ/software-factory/cmd/factory/sessiontest 5.708s`; evidence: pass, on base red (fails) |
| AC-2 | `cmd/factory/sessiontest/timeout_test.go:186`, `:189`, `:192`, `:195`, `:198` `TestTheSessionLimitIsShown` "T-110 AC-2: …" (five subtests) | all five `--- PASS`; same `ok` line; evidence: pass, on base red (fails) |
| AC-3 | `cmd/factory/sessiontest/timeout_test.go:205`, `:221` `TestATimedOutSessionIsNotResumed` "T-110 AC-3: …" | both `--- PASS` (3.10s, 3.37s); same `ok` line; evidence: pass, on base red (fails) |
| smoke | `make smoke` | `smoke: pass` |

The base red for every row is the `sessiontest` package timing out after 600 s on the base, which hides the individual tests. By reading, each test still fails on the base for its own reason. The base's `adapter.Session` has no `Timeout`, and yaml.v3 drops the unknown key. So on the base the AC-1 and AC-3 fakes `sleep 300` without being ended, the progress line names no limit (AC-2's `limit 2h0m0s` and `no time limit`), and `-1s`, `soon` and `7200` parse with no refusal (AC-2's refusal cases).

All tests drive the built binary (`bin`) against a bare origin and a clone. They assert on `factory step`/`factory run` stderr, the run log read back through `factory log --raw`, the fake's own call file and `kill -0` on the child the fake started. None of these values comes from the test itself.
- AC-1's fake traps TERM, so only the group's SIGKILL can end it. After a run, `pgrep -f "sleep 300"` printed nothing.
- AC-1's ten seconds are timed from the session's `started` line, not from the command's start (an earlier note, below). The whole subtest took 5.06 s here, so the criterion as written holds too.
- AC-3's first test gives a session id, so resuming would have been possible. It runs one call with `retries: 3`. The second test proves `factory run` goes on to T-2 and exits 0.

Also run: `go test -count=1 ./internal/adapter ./internal/runner ./tools/process`, all `ok`; `TestAnInterruptReachesTheSession` `--- PASS` (1.17s).

## Earlier findings

No earlier tests verdict on this branch. These are the lines `ship-notes.md` left under `## Not checked`, each with a reason, written in 76b451c0 and fbff247f. Since then only c696b35 has changed the branch, and it touches only `docs/decisions`.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: retro, file, adopt, walk, study, inception carry on after an interrupted session (fbff247f) | left |
| Important: under `factory dashboard` a Ctrl-C can end the process before `stopGroups` reaches SIGKILL (fbff247f) | left |
| Important: a nested `factory file`'s `claude` is in its own group; the outer SIGKILL can kill the nested factory first (fbff247f) | left |
| Pre-existing: `session.retries: 0` reads as 3 (fbff247f) | left |
| Nit: a session that exits on its own leaves its `&` children (fbff247f) | left |
| Nit: a deadline inside `WaitDelay`'s five seconds after exit reads as a timeout (fbff247f) | left |
| Nit: AC-1's ten seconds timed from the session's start line (fbff247f) | left |
| Nit: `TestAnInterruptReachesTheSession`'s failure paths kill only `factory` (fbff247f) | left |
| Nit: a non-scalar `session.timeout` is refused with `"" is not a duration` (fbff247f) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | partly: the file is in `sessiontest` and calls `t.Parallel()`; four helpers have generic names without the file's prefix (finding below) |
| R-4 | held: the new `runSession` and `withStderr` don't use `os.Stdout`, `os.Getenv` or a bare `exec.Command`; the session's progress goes through `r.logf` |
| R-5 | partly: `timeout` is in the logical view's session paragraph, with a default in `defaults()` and `Session.Limit()`; neither `examples/*.yml` nor `steps/inception.md` has a commented `timeout` line (finding below). The field is on `adapter.Session`, whose `retries` and `worktrees` have no example line either |

Docs: the logical, process and physical views, the T-110 scenario and the gotchas name the field and the flow. D-189 is new on this branch and accepted by the owner judge; no accepted decision was edited. `status: in-progress` claims nothing the tests don't show.

## Findings

- Nit: cmd/factory/sessiontest/timeout_test.go:39,70,82,101: the helpers `endings`, `gone`, `sessionStart` and `readPID` don't carry the file's prefix (R-3), so a parallel branch that adds the same name to `sessiontest` would not compile once both merge; rename them to `timeoutEndings`, `timeoutGone`, `timeoutStart` and `timeoutPID`.
- Nit: steps/inception.md:66, examples/*.yml: R-5 asks for a commented line for a new adapter field, and neither the inception step's `session:` block nor the examples mentions `timeout`, so an adopter learns about the 2h default only when it ends a session; add `# timeout: 2h   # each session's time limit; 0: none` under `session:` in both.
- Nit: internal/runner/runner.go:1532-1540: once `Wait` returns and `done` is closed, a deadline that fired at the same moment can still win `select`'s random choice, so `stopGroups` signals the group of a session that already exited and the attempt reads timed out; check `done` first (a non-blocking receive before the three-way select, or `select` on `done` again after the deadline fires).
