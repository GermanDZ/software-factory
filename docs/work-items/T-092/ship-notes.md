# T-092 ship notes

## Summary

`factory decisions [--since YYYY-MM-DD] [--json]` and the dashboard (`?since=`) list the owner judge's decisions newest first with title, verdict and date, through one reader, `state.Engine.OwnerCalls`. The tests judge passed this head (b850a9c); no commit of the branch's own outside `docs/work-items` came after its verdict, so `/code-review` and the acceptance reviewer were not run again. The base merge was already up to date.

## Test plan

`make check` green at this head (lint, every test, build).

Gotchas: a fixture that commits every verdict at once gives them one date; date each verdict's commit (`GIT_COMMITTER_DATE`).

## Not checked

- Nit: cmd/factory/statustest/decisions_test.go:73: the fixture's verdict dates run in the same order as the ids, so AC-1's test alone also passes if `OwnerCalls` sorted by id; AC-4's test (dates out of id order) catches it through the same reader. Left so: a fix outside `docs/work-items` would send the branch back to the judge for a nit.
- Nit: `factory decisions` parses `--since` after the adapter and engine are loaded, so a bad date is refused only after the fetch and engine build; with a failing fetch the engine's error shows first. Left so: every engine command parses its flags after `newEngine` (`study`, `log`), and the usage is printed once the engine builds.
- Nit: a call's printed date is its commit's day in the committer's own offset, and `--since` compares that day, while the order uses the instant; two calls minutes apart in different zones can print different days. Left so on purpose: D-168 §3 and D-169 §2 choose the commit's own day so a time zone never moves a call across the line.
- Nit: `Engine.lastWrites` (and `lastWrite` on a judge branch) take the first commit `git log` shows per path, in git's default order; skewed committer dates after a rebase could date a verdict by an older write. Left so: it is the order `lastWrite` already uses for T-089's ages, and nothing routes on the date (D-168).
- The `**Accepted by**: owner judge, <date>` fallback (D-168 §2) is reached only when git names no commit for the verdict (a shallow clone); no test builds a shallow clone.
