# T-032 ship notes

## Summary

`factory run` paces itself to the adapter's hourly/daily budgets, the account's usage and a 429's reset, logging each wait; `factory status` gives each open item an estimated cost and due date. The tests judge passed at a523779 with no findings; no code has changed outside `docs/work-items` since, so `/code-review` and the acceptance reviewer were not run again. Test plan: `factory gate T-032` (`make check` and `make smoke`, both pass at ec5d421).

Gotchas: the budget windows read only this clone's run log; the `ccusage` parser is unchecked against real output.

## Not checked

- `ccusage blocks --json`'s real output: `ccusage` is not installed where this was built, and `npx ccusage@latest` was not run (it downloads and runs an outside package; D-061 leaves that to the operator). The parser reads only `blocks[].startTime, endTime, isActive, isGap, costUSD` as ccusage publishes them and ignores the rest; check them on the first machine that turns the read on.
- The default `wallSleep` across a machine's sleep is not tested: tests use a fake `Sleep` and `Now`; only the interrupt is checked with the real binary.
- A 429 on a session that still advanced its item: the run now picks the item as any other instead of forcing the same step (code review); no test drives a fake through a 429 after real work under `factory run`.
- Code review, left as they are: `factory run` re-reads the whole run log and the usage command before every session (cheap at today's few hundred lines; a run caches nothing by design, the windows being re-read from the log); `Runner.readLog` drops the skipped-line count `factory log` reports (pacing and estimates need no note); the estimate's queue includes blocked items in `All`'s order, which pushes later due dates out by time the run may not spend then (a floor stays a floor for the items ahead); `factory log --json` carries no wait totals, by D-060 (D-013's shape); a retrospective over a log holding only wait lines reads no session.
