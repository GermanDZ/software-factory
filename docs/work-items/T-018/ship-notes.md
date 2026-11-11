# T-018 ship notes

## Summary

`factory gate` runs `commands.smoke` after the gate command and records it (`smoke_*` fields, `## Smoke`, `smoke.log`); `factory pr` carries a Smoke section and drafts on a failing or stale smoke; the tests judge runs the smoke; inception asks for one; this repository's is `make smoke` (`tools/smoke/smoke.sh`).

## Test plan

`make check` through `factory gate` (pass at 2d46d06); `make smoke` by hand (pass, also after the review fixes); tests judge passed at 2ed9d49 with no findings.

Review fixes after the verdict: `tools/smoke/smoke.sh` only (INT/TERM now exit instead of resuming after cleanup; `git checkout -q -B main` so the clone's branch is main on any git). The item is back with the tests judge.

Gotchas: the adapter is read from `origin/main`, so T-018's own gate record says no smoke command is declared until this merges.

## Not checked

- Smoke runs after a failing gate (gate.go): the plan's decision (D-033 §2) records it either way; the result is labelled with its own sha and never changes gate's exit.
- A smoke that cannot start aborts the record (gate.go): same as a gate that cannot start; left as designed.
- `WaitDelay` counts a shell that exited 0 as a pass although a leaked child is cut off (gate.go): documented in gotchas; the smoke must stop what it starts.
- Markdown escaping of a multi-line smoke command in the Smoke section and the first-backtick extraction of its tail (pr.go): the command is one line in practice; not changed.
- The real `gh`, GitHub's Verified mark, and the review's own fixes beyond `make smoke`.
