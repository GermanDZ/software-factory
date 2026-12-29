# T-131 ship notes

Summary: `factory log --outcomes` ends with `origins: <i> issue, <f> finding, <n> neither` and `--json` carries `origins`. The base merged cleanly; the state read `verified` and the tests judge passed at 1c13c31. The branch has no own commit outside `docs/work-items` since that verdict, so `/code-review` and the acceptance reviewer did not run. `make check` passed after the merge.

Test plan: `make check TEST_P=8 TEST_PARALLEL=8` (lint, all tests, `-race` on runner and state, build): green.

Gotchas: the origins line must print after the STUDY section, so it goes after `studiesReport`.

## Not checked

- Nit: the origins line was not run by hand against this repository's real base; only the fixtures and the gate cover it.
