# BUG-018 ship notes

## Summary

Ship at a `verified` head: the tests judge passed 095d0bf with no findings, and no commit outside `docs/work-items` follows its verdict, so `/code-review` and the acceptance reviewer did not run. The gate (`make check`) and smoke passed at 5f94ce6 after merging the base.

Test plan: `factory gate BUG-018` (`make check`, `make smoke`); `factory evidence BUG-018`.

Gotchas: `make test` has no `-race`, so a runner race shows only when run by hand.

## Cause

`Runner.runTools` (`internal/runner/runner.go:525` on `main`) gave a tool `Stdout: out` and `Stderr: io.MultiWriter(out, &stderr)`, two different writers over the same `r.Out`. `shell.Run` (`internal/tools/shell.go:26`, and `path.go:29` alike) hands them to `os/exec`, which copies each pipe in its own goroutine when the two differ, so both goroutines wrote `r.Out` at once.

## Fix

`runTools` wraps `r.Out` in `runner.lockedWriter` (one `Write` at a time) and passes that as the tool's stdout and inside the stderr `MultiWriter`; the `tail` is written by the stderr goroutine only. This is the item's drafted choice (fix at the caller that shares the writer); no decision file, since it departs from no view or decision.

## Other places checked

`grep -rn 'MultiWriter\|cmd.Stderr' internal cmd`: no other caller shares one writer through two different values. `tools.runShell` (`internal/tools/gate.go:108`) tees both streams into a `lockedBuffer` already, and its `env.Stdout`/`env.Stderr` are the runner's (now locked) or `factory gate`'s `os.Stdout`/`os.Stderr`; `evidence.go:204` and `onbase.go:91` pass the same value for both, so `os/exec` uses one pipe. Nothing else changed.

## Not checked
- Nit: `make test` still runs without `-race`, so a later race in the package is caught only by whoever runs it by hand; adding it is out of this item's scope (the item's owner question, to be filed separately after T-059).
