# Ship notes: T-103

`factory next` keeps the bare id on stdout and now writes one line to stderr: id, state, next step and title, as `factory status` lays them out (`T-2  ready  sf-build  second`; a proposed decision reads `D-1  proposed  sf-judge-owner  <title>`). `--json` is unchanged and prints nothing on stderr.

Review: the item read `verified`, the tests judge passed a3d0f50 with no findings, and no commit outside `docs/work-items` follows it, so neither `/code-review` nor the acceptance reviewer ran. The base merge was already up to date (the fetch could not authenticate, so origin/main is as last fetched). `make check` passes.

Test plan: `make check` (lint, every test, build), including `TestNextDescribes` (AC-1, AC-2) and the smoke's `factory next is T-1`.

Gotchas: stdout of `factory next` is a contract (T-002 AC-2, `tools/smoke/smoke.sh`); anything descriptive goes to stderr.

## Owed checks

None: the new line is on stderr only and tests read it.

## Not checked

- Nit: the base merge ran against the locally known origin/main, because `git fetch` could not authenticate in this session.
