Ships `runner.Retro` pushing the filing branches its session's nested `factory file` leaves (as `Study` does). The item read `verified` with no commits outside `docs/work-items` since the tests verdict at 2370815, so `/code-review` and the acceptance reviewer did not run. `git fetch` failed here (no credentials), so origin/main was not merged in this session; the runner's `gate` merges it.

Test plan: `make check` passed (lint, all tests, build) at this head.

Gotchas: a fetch from a session fails; `factory state` shows "pull request lookup failed" for the same reason.

## Not checked

- Nit: origin/main was not merged in this session (fetch had no credentials); the runner's `gate` does it.
