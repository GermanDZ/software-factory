# BUG-039 ship notes

## Summary

`factory run` and `factory step` read the run log's open `started` lines and leave an item a live process of this clone holds (AC-1..AC-3). The state was `verified`: the tests judge passed at 2f754ad and no commit outside `docs/work-items` came after it, so `/code-review` and the acceptance reviewer did not run. The base merge was a no-op.

## Test plan

`make check TEST_P=8 TEST_PARALLEL=8`: lint, all tests, build: green.

Gotchas: a held item names a pid; a reused pid keeps it held (D-194 §2).

## Not checked

- Important: a reused pid, or a zombie, holds the item. `alive` is `kill(pid, 0)`, so a start line left with no ending (SIGKILL, SIGHUP, a reboot) whose pid the system later gives another process keeps the item held, with a message that names a factory run, until that process ends. Left as D-194 §2 decides: the pid alone decides, and the message names the pid so a person can see who holds it; checking the process's name and start time per platform is a later item if it bites.
- Nit: two runs whose last reads of the log both fall before either's start line still both start; the window is between `Step`'s second read and its append. Recorded as a known limit in the process view and D-194.
