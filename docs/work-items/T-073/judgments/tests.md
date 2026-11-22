---
judge: tests
verdict: pass
sha: e50ed4290d838841593c0712471b65da5c93eaea
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261122182420-54c13180d79d
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/smoke/smoke_test.go:91` (`TestSmokeIgnoresGitConfigEnvironment/T-073 AC-1: …`) | `--- PASS: …/T-073_AC-1:_… (1.02s)`; `ok github.com/GermanDZ/software-factory/tools/smoke 2.157s` |
| AC-2 | `tools/smoke/smoke_test.go:101` (`TestSmokeIgnoresGitConfigEnvironment/T-073 AC-2: …`) | `--- PASS: …/T-073_AC-2:_… (1.00s)`; `ok github.com/GermanDZ/software-factory/tools/smoke 2.157s` |
| smoke | `make smoke` | `smoke: pass` |

Both criteria are green on the base (54c1318). That is the behaviour the base already had: the item says the fix landed in 9e32666 (T-050) and that what T-073 adds is the test that pins it, so green on base is expected and is no finding. To answer what the base run cannot, I took a copy of the head outside the checkout (`git archive HEAD`), removed the unset block from its `tools/smoke/smoke.sh:21-26`, and ran the package there: both subtests failed with `make smoke failed under the variables: exit status 1` and `remote: refused`. So the tests do fail when the fix is gone.

Each test reaches the system. It runs the real `tools/smoke/smoke.sh`, which is exactly what `make smoke` runs (`Makefile:43`), against a real bare repository whose `pre-receive` refuses every push. `refusedHere` first shows that the same variables do send a plain clone's push to that refusing repository, so a pass is not git ignoring the variables. The assertions are the script's exit status, its own `smoke: pass` line and the refusing repository holding no refs. All three are output of the code under test, not values the test supplied. AC-1 puts the pushurl at n=1 of two pairs, which is stricter than the criterion's n=0 because it also catches a script that unsets only the first pair.

Diff checks: no decision is edited. `docs/architecture/development-view.md` gains the `tools/smoke` package row, and its `make smoke` row now mentions the unset and the pin. `tools/process` passes (`ok … 21.704s`), and `gofmt -l` and `go vet` are clean for `tools/smoke`. The item's `status: in-progress` claims no more than the tests show.

## Findings

- no findings
