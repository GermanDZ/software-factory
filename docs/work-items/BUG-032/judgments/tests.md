---
judge: tests
verdict: pass
sha: c70b4322f46d1be846c2cb496a8093e3f2357ea2
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/depbase_test.go:65` (open pull request, with the forge and `--offline`), `cmd/factory/statustest/depbase_test.go:84` (closed pull request, D-188) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 1.685s` (`-run TestDependencyDoneOnTheBase`); On base: red, the closed-PR subtest fails with `T-2 ready sf-build`, and with the base's `e.Items` overlay the open-PR subtest reads T-1 done the same way |
| AC-2 | `cmd/factory/statustest/depbase_test.go:101` | same run, pass; On base: the package is red, but AC-2 describes behaviour the base already had (a dependency `done` on the base read `ready` through `e.Items` before the change); it is the other side of AC-1 here, showing the fix does not hold an item forever |
| smoke | `make smoke` | `smoke: pass` |

The tests run the real `factory state` command (`forgeRun`) on a temporary bare origin and clone, with T-1's `done` pushed on its own branch and a fake `gh` that answers the pull request's state. The assertions read the row and the notes the engine printed, not a fixture value. Without the change (`e.Items[d]`), T-2 reads `ready`, which is what the On base run shows. `go test -count=1 ./internal/state`: `ok … 39.861s`.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: a `depends_on` id no item has, a dependency cycle, or a dependency whose base file does not parse blocks with only `waits on: <id>` (ship-notes) | left: out of the item's scope; no commit since changed what it names |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and verdict currency are untouched; the change is only the dependency loop in `Engine.Of` |
| R-3 | in part: the test is in `statustest`, and the parent and each subtest call `t.Parallel()` first; but `stateLine` and `prFakeGH` do not carry the file's `dep` prefix (Nit below) |

Docs: the logical view, design.md, process.md, gotchas.md and a new scenario name the base read; D-188 is a new decision, accepted by its owner verdict, and no decision was edited. The item's `status: in-progress` claims nothing the tests do not show.

## Findings

- Nit: cmd/factory/statustest/depbase_test.go:12,57: helpers `prFakeGH` and `stateLine` do not carry the file's prefix (R-3), so a parallel branch's helper of the same name in `statustest` would fail to compile; rename them `depFakeGH` and `depStateLine`.
