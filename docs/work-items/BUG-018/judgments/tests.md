---
judge: tests
verdict: pass
sha: 095d0bffe67d1941c365a94b0f9d50062ebaded3
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/race_test.go:40` (`TestToolOutputRace/BUG-018 AC-1: …`) | `ok github.com/GermanDZ/software-factory/internal/runner 1.021s` (`go test -count=1 ./internal/runner -run TestToolOutputRace`); On base: red, a failed assertion (`157 writes to the progress output overlapped, want none`). The criterion's own command, `go test -race -count=1 ./internal/runner -run 'TestBeforeTools\|TestAfterTools'` (with `TestToolOutputRace`): `ok … 11.475s`; the whole package under `-race`: `ok … 73.986s` |
| AC-2 | `internal/runner/race_test.go:55` (`TestToolOutputRace/BUG-018 AC-2: …`) | `ok github.com/GermanDZ/software-factory/internal/runner 1.021s`; On base: red, a failed assertion (`line "out 1" is in the progress output 0 times, want once`: the stdout lines were lost to overlapping writes). It asserts the real binary path's output `tool claim failed: tool claim: exit status 1: last words`, the format the base already had |
| smoke | `make smoke` | `smoke: pass` |

Both tests drive `Runner.Step` on a real temp repository with adapter override tools run through `/bin/sh`, and assert what reached a progress writer that loses overlapping writes (`slowWriter`); deleting `lockedWriter` turns both red, as the On base column shows. `go vet` (`make lint`), `./tools/process` (conformance, scenarios, views) and `./steps` pass.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `make test` still runs without `-race`, so a later race in the package is caught only by whoever runs it by hand; adding it is out of this item's scope (095d0bf, ship-notes Not checked) | left: out of scope by the item's Scope, no commit since changed `Makefile` |

## Findings

- no findings
