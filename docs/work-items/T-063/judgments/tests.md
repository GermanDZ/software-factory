---
judge: tests
verdict: pass
sha: 168a90e80cd5bea9ac07eb0c28269e652aebf956
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `docs/work-items/T-063/bin/gotcha_test.go:60` (`TestStaleMainGotcha/T-063 AC-1: …`) | `--- PASS` ; `ok github.com/GermanDZ/software-factory/docs/work-items/T-063/bin 0.161s`; on base: red (fails: no bullet names step, run and file) |
| AC-2 | `docs/work-items/T-063/bin/gotcha_test.go:74` (`TestStaleMainGotcha/T-063 AC-2: …`) | `--- PASS`; on base: red (fails) |
| AC-3 | `docs/work-items/T-063/bin/gotcha_test.go:98` (`TestStaleMainGotchaDiff/T-063 AC-3: …`) | `--- PASS`; on base: red. `git diff --name-only origin/main...HEAD` lists `docs/gotchas.md`, `docs/work-items/T-063.md` and four files under `docs/work-items/T-063/`; `make check` run by hand at the head: vet, `go test -count=1 ./...` and build all pass |
| smoke | `make smoke` | `smoke: pass` |

The tests read the real `docs/gotchas.md` and the real git diff; the phrases they check are the criteria's words, not values the test hands the code. The bullet (`docs/gotchas.md:153`) sits beside the plugin-lookup bullet; its claims hold against the code: `withPlugin` (`cmd/factory/main.go:473`) is called by `step`, `run` and `file`, and `steps/steps.go:23` embeds the steps.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: the criteria's tests live in `docs/work-items/T-063/bin/gotcha_test.go`, a package in the item's directory (168a90e, ship notes) | left: no commit since changed the file |
| Nit: the AC-3 test skips without `origin/main` or a T-063 commit, and cannot check `make check` (168a90e, ship notes) | left: no commit since changed the file; `make check` was run by hand and passes |

## Findings

- no findings
