# T-110 ship notes

## Not checked

- Important: `retro`, `file`, `adopt`, `walk`, `study` and `inception` carry on after a session the runner ended on SIGINT, SIGTERM, SIGHUP or SIGQUIT (their pushes and pull requests included), where before the change the signal killed `factory` with the session. Only `runner.Step` stops at an `InterruptError`; `factory run` and `factory dashboard` also cancel their own context. Left: the commands that file or push after a session are a later item, written as a gotcha.
- Important: under `factory dashboard`, a Ctrl-C can end the process before a filing session's `stopGroups` reaches SIGKILL (`Serve` returns without waiting on handlers), so a session that ignores SIGTERM can outlive it. Left: the dashboard's shutdown is outside T-110's scope; the session still gets SIGTERM in most cases.
- Important: a session that runs a nested `factory file` puts the nested `claude` in a group of its own; an outer timeout reaches it only through the nested factory's own handler, and the outer SIGKILL two seconds later can kill the nested factory before it sends its SIGKILL. Left: a runner session files by `sf-item`'s steps, not a nested `factory file` (D-121), so this is rare.
- Pre-existing: `session.retries: 0` reads as 3 (`defaults()`; already a gotcha under Writing tests).
- Nit: a session that exits on its own and leaves `&` children is not cleaned up after (the plan's "Left alone").
- Nit: a deadline that lands in the five seconds `Wait` waits on a lingering child's pipe after the session exited reads as a timeout. Rare and bounded by `sessionWaitDelay`.
- Nit: AC-1's ten seconds are timed from the session's `started` line in the run log to `factory step`'s return, not from the command's start: under `make test TEST_P=8 TEST_PARALLEL=8` the claim and git setup alone took the whole command to 11.7 s, which is not what the limit bounds.
- Nit: `TestAnInterruptReachesTheSession`'s failure paths kill only `factory`, so a failing run can leave the fake's `sleep 300` behind for five minutes.
- Nit: a non-scalar `session.timeout` (`[1h]`) is refused with `"" is not a duration`; it names the field and the line, not the kind.
