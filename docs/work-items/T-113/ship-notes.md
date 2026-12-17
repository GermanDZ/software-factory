## Summary

`make lint` now runs staticcheck, pinned in `go.mod` so the gate needs no network. `make check` runs `internal/runner` and `internal/state` once under `-race` (D-210). Measured: the race run on the whole fast set would add about three minutes, so it is narrowed to those two packages.

The branch merges origin/main cleanly. The tests judge passed it at cf096ef, and no commit outside `docs/work-items` has come since, so `/code-review` and the acceptance reviewer did not run here.

## Test plan

- `make check` (lint with staticcheck, every test, `-race` on `internal/runner` and `internal/state`, build): passed after the merge.
- AC-1: `TestLintStaticcheck`. AC-2: `TestGateRace`.

Gotchas: the race run needs cgo.

## Not checked

- Nit: tools/process/testfast_test.go:31 and tools/process/testload_test.go:101: the subtests still read "make test and make check are unchanged" and "make check is still lint, test, build" while their assertions now require test-race between test and build; they are done items' criteria (T-069, T-109), so the names stay, with the T-113 comment beside each assertion saying why it widened.
