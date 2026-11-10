Ship of BUG-008: `factory pr` now drafts the pull request while no passing tests verdict covers the pushed head, names the verdict's sha and the commits outside items_dir it never saw, and a ship session that commits such a fix ends at `built`, which the runner logs as `sent back` and answers by running the judge (D-024).

Test plan: `factory gate BUG-008` (`make check`) green at 46bfb05; the tests judge passed 7e58a19 with no findings; `/code-review` run; no code fix made, since one would send the branch back to the judge (the rule this item adds), so its findings are listed below.

Gotchas: a ship that ends at `built` from `verified` is treated as sent back whatever the cause; see D-024.

## Not checked

- Runner treats any verified→built ship as "sent back" (`internal/runner/runner.go:149`), including a session that errored after a commit: kept, it is D-024's rule; a ship that deleted test names is caught by the next judge.
- `report.go` counts "sent back" as a first-try success: a ship that goes back is an advance on the route, as D-024 says; the Shipped column stays empty until it ships.
- `testsSection` repeats the currency checks of `Engine.tested` (`internal/tools/pr.go`): a shared helper would change the state package, out of scope for this bug; a disagreement only shows as a draft, never a refusal.
- `steps/ship.md` relies on the session obeying "end the session": the engine adds no fences (D-001); the PR then is a draft with the fix named in Not checked.
- `testsSection` shows "its code at " with no sha if the `git log` lookup for the code commit fails (`internal/tools/pr.go:59`): rare, cosmetic; left so the judged head stays unchanged.
- A stale verdict whose result is `fail` reads only as stale in the Not checked line (`internal/tools/pr.go:249`); the Tests judge section still shows `fail`. Left for the same reason.
