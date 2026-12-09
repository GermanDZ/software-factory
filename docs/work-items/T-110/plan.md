# T-110 plan: A session that runs past session.timeout is ended with its child processes and logged as timed out

## Owner questions

None.

## Answers taken

- **The item's claim about the gate is off; the plan follows the code.** The Notes say to end the group "as the gate ends its command: a terminate signal, then a kill after a short delay (`gateWaitDelay`)". The gate does not end its command: `gateWaitDelay` is a wait for a left-behind child to close the output pipe, "not a timeout on the command itself (D-001)" (`internal/tools/gate.go:100-104`, `:116`). The terminate-then-kill the Notes describe is `runner.stopGroups` (`internal/runner/walk.go:384-400`): SIGTERM to the group, up to two seconds, SIGKILL. The build reuses `stopGroups` for the session's group (draft decision §2 below).
- **Two hours when unset; `0` means no limit** (the item's Notes, agent's choice; draft decision §1).
- **The limit is shown on the progress line `factory step` prints when it starts each attempt** (the item's Notes, agent's choice; draft decision §4). Not in the run log's start line.
- **A timed-out attempt is not resumed and is not an error the run stops on** (AC-3; draft decision §3). It ends `stuck` as a session with no id already does, `Step` returns no error, and `factory run` puts the item in its `skip` and goes on (`internal/runner/runner.go:820-829`).
- **The after tools run after a timed-out session** (D-047 §3, the item's Notes): the session ran and may have committed; the plan step's `after: [push]` (`steps/plan.md:11`) carries what it left. The state still decides: a session that reached its `to` state and then hung reads `advanced`.
- **Every session the runner starts gets the limit, not only `factory step`'s** (agent's choice; draft decision §5): the limit lives in `claudeWith`, which inception, file, retro, study-design, walk, study and adopt call too (`internal/runner/runner.go:1018`, `:1125`; `adopt.go:94`; `walk.go:194`; `study.go:190`; `studydesign.go:71`; `retro.go:78`). Only `runner.Step`'s line names the limit (AC-2); the others print as now.
- **An interrupt reaches the session's group** (agent's choice; draft decision §2). A session in its own process group no longer gets the terminal's Ctrl-C; the runner forwards SIGINT and SIGTERM to the group while the session runs, so `factory step` no longer dies leaving the session running, and `factory run`'s "during a session once it ends" (T-032) keeps its meaning.
- **The group is ended only at the deadline or on a forwarded signal**, never after a session that exits on its own (agent's choice): what a session leaves behind after a normal exit is out of scope.

## Facts

- The session is started with `cmd.Run()` and no deadline: `internal/runner/runner.go:1410-1425` (`environ.Command`, stdin from the prompt, stdout and stderr into `bytes.Buffer`s, i.e. pipes).
- `environ.Command` returns a plain `exec.Command` (`internal/environ/environ.go:43-55`), so `cmd.Cancel` (which needs `CommandContext`) is not available without a new helper; a `time.AfterFunc` after `cmd.Start()` needs none.
- A session that printed no JSON returns `(nil, err)` with stderr appended (`internal/runner/runner.go:1436-1442`); one that did returns `sessionError(err, &s, stderr)` (`:1444`, `:1449-`). A session killed at the deadline usually printed nothing; one that printed its result and then hung has a session id.
- The retry loop: an attempt resumes unless it advanced, was sent back, was held, hit an `APIError`, was the last, or has no session id (`internal/runner/runner.go:385-500`; the stuck branch at `:487-492`, the `apiErr` branch at `:479-485`). So a timed-out attempt with no JSON already ends stuck; one with a session id would be resumed today.
- The attempt's progress line is `r.logf("%s: %s from %s, attempt %d, in %s", …)` at `internal/runner/runner.go:387`; `logf` writes `factory: …` to `Runner.Out` (`:274-278`), which `factory step` sets to stderr (`cmd/factory/internal/cli/cli.go:144`). No test matches that line's text (grep for `attempt %d, in` finds only the source).
- `factory run` skips an item whose step returned no error and did not advance (`internal/runner/runner.go:826-829`), stops on an `APIError` (`:812-816`) and on any other error (`:823-825`).
- `factory run` catches SIGINT and SIGTERM with `signal.NotifyContext` and checks the context between sessions (`cmd/factory/internal/cli/cli.go:472-476`); `factory step` installs no handler, so today the terminal's Ctrl-C reaches `factory` and `claude` together, as one foreground group.
- `adapter.Session` holds `permission_mode`, `allowed_tools`, `max_budget_usd`, `worktrees`, `retries` (`internal/adapter/adapter.go:505-515`); `defaults()` fills `permission_mode` and `retries` (`:634-639`); `Parse` refuses bad values before `defaults()` with `"%s: <field> is %d: it must be …"` (`:531-540`).
- yaml.v3 v3.0.1 decodes a string into `time.Duration` with `time.ParseDuration` and refuses an int for it (`decode.go:621-653` in the module cache), and its error names the YAML type, not the field: a custom type with `UnmarshalYAML` is what makes the refusal name `session.timeout`.
- `runner.stopGroups` signals `-pgid` with SIGTERM, waits up to 2 s polling `kill(-g, 0)`, then SIGKILL (`internal/runner/walk.go:384-400`); `walkShell` starts its shell with `Setpgid: true` (`walk.go:362`).
- `tools/process/architecture_test.go:122-124` fails when an `adapter.Session` yaml field is not named in `docs/architecture/logical-view.md`; the session fields are listed at `logical-view.md:200`.
- The process view's step sequence (`docs/architecture/process-view.md:115-140`) and its `claude -p` row (`:23`) describe the session; the "Bounded" invariant (`:246`) lists every bound but a session's time. `physical-view.md:54` names what bounds `claude`'s cost.
- The `sessiontest` package drives the built binary with a fake `claude` on `PATH` and a `--config` adapter (`cmd/factory/sessiontest/apierror_test.go:11-60`), over `factorytest.PlugRepo` (a bare origin and a clone with T-1, `cmd/factory/internal/factorytest/plugin.go:50-65`).
- The plan step lists `before: [claim]` and `after: [push]` (`steps/plan.md:10-11`), so a `factory step T-1` on a fresh fixture runs the claim, the session, then the push.

## Stages

### Stage 1: the session's time limit (AC-1, AC-2, AC-3)

One stage: the three criteria share one field and one code path, and a field that is shown but not enforced would mislead if merged alone.

**Changes**

- `internal/adapter/adapter.go`: `Session.Timeout *Duration` (`yaml:"timeout"`), a `Duration` type (`time.Duration` underneath) whose `UnmarshalYAML` accepts only a string `time.ParseDuration` reads and otherwise fails with `session.timeout: <value> is not a duration (such as 2h or 30m)`; `Parse` refuses a negative one (`<name>: session.timeout is -1s: it must be 0 (no limit) or more`); `defaults()` fills `DefaultSessionTimeout` (2h) when nil; a method `(Session) Limit() time.Duration` returns the default for a nil field too, so adapters built in tests without `Parse` behave the same.
- `internal/runner/runner.go`, `claudeWith`: `cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}`; `cmd.Start()`, then, when `a.Session.Limit() > 0`, a `time.AfterFunc(limit, …)` that marks the session timed out and calls `stopGroups([]int{pid})`; while the session runs, SIGINT and SIGTERM (`signal.Notify`, stopped after `Wait`) are forwarded to `-pid` the same way; `cmd.WaitDelay = sessionWaitDelay` (5 s) so a process that escaped the group (`setsid`) holding stdout does not hold `Wait`, and `exec.ErrWaitDelay` after exit 0 counts as success, as in `internal/tools/worktreecmd.go:29-40`. When the timer fired, the returned error is a `*TimeoutError` (`the session timed out after 2s`), placed first, ahead of the parse error or `sessionError`, and the parsed `Session` is still returned when there is one (cost, turns, id).
- `internal/runner/runner.go`, `Step`: the attempt line becomes `… attempt %d, in %s, limit 2h0m0s` (or `, no time limit` for 0); after the advanced, held and sent-back checks, a `*TimeoutError` ends the attempt `stuck` (`r.logf("%s: stuck at %s; a session that timed out is not resumed", …)`) and returns `res, nil`.
- Views in the same commit: `logical-view.md:200` names `timeout` (default 2h, 0 no limit); `process-view.md` row `:23` and the sequence (`:115-140`) gain the group, the deadline and the `stuck` branch, the prose after it a sentence, and "Bounded" (`:246`) adds `session.timeout` per session; `physical-view.md:54` adds that `session.timeout` bounds a session's time. Scenario: a new `docs/architecture/scenarios/T-110.md` (`# T-110: a session that hangs is ended at session.timeout`) citing the tests below.
- Decision file `docs/decisions/D-NNN.md` from the draft below (`make next-id P=D` at build time; D-189 was free on 2026-12-09). Gotchas from `## For the build session`.

**Tests** (a new `cmd/factory/sessiontest/timeout_test.go`, through the built binary, each with `t.Parallel()`):

- `TestASessionPastItsTimeout` "T-110 AC-1: …": `session: {timeout: 2s, retries: 1}`; the fake `claude` starts `sleep 300 &`, writes `$!` to a file, traps TERM (`trap '' TERM`, so the kill path is proved) and sleeps. Asserts `factory step T-1` returns within 10 s, the run log's ending line is attempt 1, `stuck`, `error` contains `the session timed out after 2s`, and the child's pid is gone (poll `syscall.Kill(pid, 0)` for up to a second: a killed process can still be a zombie for a moment).
- `TestTheSessionLimitIsShown` "T-110 AC-2: …": subtests for no `timeout` (stderr has `limit 2h0m0s`), `timeout: 0` (stderr has `no time limit` and no `limit `), `timeout: -1s` and `timeout: soon` (exit non-zero, stderr names `session.timeout`, the fake was never called). The fake returns at once with a JSON result.
- `TestATimedOutSessionIsNotResumed` "T-110 AC-3: …": `factory step` with `timeout: 2s, retries: 3` and a fake that prints a result with `session_id` and then sleeps: one call, one ending line, `stuck`. Then `factory run --max 4` on a fixture with T-1 and T-2 where the fake hangs only in `T-1`'s worktree (`basename "$PWD"`): T-2's session runs (a call file names it) and the run exits 0.
- Not an AC, kept as a guard on the process group (no AC tag): `TestAnInterruptReachesTheSession`, which starts `factory step` as a subprocess, sends SIGINT to the `factory` process alone once the fake has written its child's pid, and asserts both the fake's child and `factory` are gone within 10 s.
- `internal/adapter/adapter_test.go`: parse cases (unset → 2h, `0`, `90m`, `-1s`, `7200` as an int, `soon`) for the fast loop.

**Left alone**: the gate's command, git and `gh` (Scope); the run log's start line and fields (no new field: the error carries the timeout); `sessionError`'s wording for other failures; the other commands' progress lines; what a session that exits on its own leaves running.

## Decisions to record

### D-NNN — A session runs under `session.timeout` (two hours when unset): at the deadline its process group is ended and the attempt is `stuck`, not resumed

**status**: proposed

**Context**: The runner started `claude -p` with no deadline (`internal/runner/runner.go`, `claudeWith`), so a session that hung on a stalled connection or a command waiting for input held `factory run` for good, with only a `started` line in the log. `max_budget_usd` does not bound a session that spends nothing, and an interrupt ends a run only once the session ends (T-032). T-110 decides the bound.

**Decision**:

1. **The field** (the item's Notes, agent's choice). `session.timeout`, a Go duration string (`90m`, `2h`). Unset is two hours: a median item's sessions total about 40 minutes in the month's log, so no single session comes near it, and a repository that names nothing is still protected. `0` is no limit. A negative value, or one that is not a duration string (an integer included), is refused when the adapter is parsed, naming `session.timeout`.
2. **How a session is ended** (agent's choice; the item named the gate, whose `gateWaitDelay` only waits on a pipe). Each session starts in a process group of its own. At the deadline the runner signals the group as a walk's stage is signalled (`runner.stopGroups`): SIGTERM, up to two seconds, SIGKILL. A process the session moved out of the group (`setsid`) escapes; `Wait` stops waiting on its pipes after five seconds. While the session runs, a SIGINT or SIGTERM the runner receives is forwarded to the group, since the terminal's Ctrl-C no longer reaches a session outside the foreground group: `factory step` interrupted no longer leaves its session running, and `factory run` still ends during a session once it ends (T-032).
3. **What the attempt reads** (AC-1, AC-3). The attempt's error is `the session timed out after <limit>`, ahead of any other. The after tools run (D-047 §3) and the state decides: at a `to` state it is `advanced`, sent back is `sent back`; otherwise it is `stuck` after that attempt and not resumed, whatever retries are left, since the resumed session would meet the same hang. It is not an error: `factory run` skips the item for the rest of the run and goes on.
4. **Where the limit is shown** (the item's Notes, agent's choice). On `factory step`'s progress line for each attempt (`…, attempt 1, in <worktree>, limit 2h0m0s`, or `no time limit`), on stderr as the tools' output is (D-047 §1); not in the run log, whose error already names it when it bites.
5. **Which sessions** (agent's choice). Every `claude -p` the runner starts, through `claudeWith`: step and run, inception, file, retro, study-design, walk, study, adopt. Only `factory step`'s line names it.

**Consequences**: a session that hangs costs at most the limit, then the run goes on; the "Bounded" invariant gains a session's time. A step legitimately longer than two hours needs the adapter to say so. A test's fake `claude` that sleeps longer than the limit is now ended. The runner no longer shares the terminal's foreground group with the session, so the forwarding in §2 is what makes Ctrl-C reach it.

**Supersedes**: nothing.

## Verification

- `make test-fast` while working; `go test -count=1 ./cmd/factory/sessiontest -run 'Timeout|SessionLimit|TimedOut|Interrupt' -v` for the new tests; `go test -count=1 ./tools/process` (the logical view names `timeout`, the scenario quotes real tests); `make check` before the build ends.
- By hand: a scratch adapter with `session: {timeout: 3s}` and a `claude` on `PATH` that runs `sleep 600 & sleep 600`; `bin/factory --repo <fixture> --config <it> step T-1` returns in about 5 s, `bin/factory log --raw` ends with a `stuck` line naming `timed out after 3s`, and `pgrep -f 'sleep 600'` prints nothing. Then the same with Ctrl-C at second 1: `factory` exits and `pgrep` prints nothing.

## For the build session

- **The item names the wrong precedent.** `gateWaitDelay` (`internal/tools/gate.go:100-104`) is a pipe wait, not a terminate-then-kill; the precedent is `runner.stopGroups` (`internal/runner/walk.go:384-400`). Say so in the decision, as drafted.
- **`Setpgid` takes the session out of the terminal's foreground group.** Without forwarding, Ctrl-C kills `factory step` and leaves `claude` running; forward SIGINT and SIGTERM to `-pid` while the session runs and `signal.Stop` after, or `factory step` stays deaf to Ctrl-C after the session. A gotcha under `## Running sessions`.
- **A background child of the fake holds the stdout pipe.** The session's stdout is a `bytes.Buffer`, so a pipe: `sleep 300 &` in the fake keeps `Wait` waiting until the group is killed. Set `cmd.WaitDelay` so a `setsid` escapee cannot hold it forever, and treat `exec.ErrWaitDelay` after exit 0 as success (`internal/tools/worktreecmd.go:29-40`), or a session that left a lingering child reads as failed.
- **`kill -0` succeeds on a zombie.** The AC-1 test polls for the child to be gone for up to a second rather than checking once; the fake's shell is reaped by `Wait`, its orphaned child by launchd/init.
- **The timer must not fire after `Wait` returned** into a reused pid: stop it (`timer.Stop()`) right after `Wait`, and read the timed-out flag through an `atomic.Bool`.
- **Order of checks in `Step`:** the timeout branch goes after the advanced, held and sent-back checks (the state decides, D-047 §3) and beside the `apiErr` branch, before the retry; it returns `res, nil`, not an error, or `factory run` stops (`runner.go:823-825`).
- **A test adapter built without `Parse` has a nil `Timeout`**: read the limit through `Session.Limit()`, never the field, or every runner test runs with no limit and a nil dereference waits.
- **A `retries: 0` fixture** keeps the AC-3 run test fast: T-2's fake can end at once without advancing.
- **Gotchas to write** (`docs/gotchas.md#running-sessions`): the two-hour default ends a fake or a real session that outlives it; `session.timeout` takes a duration string only (`7200` is refused); the forwarding above.
- **Stale after this item**: `process-view.md:246` ("Bounded") and `:263` ("one stuck item costs up to `retries + 1` sessions", now one when it timed out, as when the API refused it); `physical-view.md:54`.

## Read first

- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/3.md`
- `docs/decisions/D-047.md`
- `docs/gotchas.md#running-sessions`
- `docs/gotchas.md#writing-tests`
