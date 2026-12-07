# BUG-027 ship notes

Summary: `testgit.Config` gains `useConfigOnly = true`, so git refuses a host-derived identity in tests on every machine; fixtures set their own `user.name`/`user.email`. The base merge was a no-op (already up to date) and the tests verdict (pass at 566bc97) holds for this head: no branch commit outside `docs/work-items` since it, so `/code-review` and the acceptance reviewer were not run.

Test plan: `make check` (lint, every test, build) green at this head.

Gotchas: a new fixture that commits must set its own identity, or it fails on the Mac too. AC-3 is `[tried]`: it waits for the next tag's release run.

## Not checked

- Nit: `git fetch` failed here (no credentials), so the base is the local `origin/main`; the runner's `gate` merges the fetched base.
