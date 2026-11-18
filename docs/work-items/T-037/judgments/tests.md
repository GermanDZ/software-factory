---
judge: tests
verdict: pass
sha: 244e78a9c9a9215eaa6a122541d940e9cde5eda7
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/tried_test.go:21` (real binary, `state --json`: marked reads `built` with `tried: [AC-2]`, unmarked reads `building`); `tools/process/conformance_test.go:117` (the factored check over `testdata/tried`: only T-2's unmarked AC-2 is named unnamed) | `--- PASS: TestTried/T-037_AC-1…`, `--- PASS: TestTriedCriteria/T-037_AC-1…`, `ok tools/process`; On base red (fails) |
| AC-2 | `cmd/factory/tried_test.go:47` (real binary's `evidence`: the row reads `waiting for a try` in Result and On base, exit 0; exit 1 still when AC-1 fails) | `--- PASS: TestTried/T-037_AC-2…`; On base red (fails) |
| AC-3 | `cmd/factory/tried_test.go:65` (real `pr` with the fake `gh`: body holds the row, `pr create` with no `--draft`) | `--- PASS: TestTried/T-037_AC-3…`; On base red (fails) |
| AC-4 | `cmd/factory/tried_test.go:81` (real `brief --step judge-tests`: `Left to a person's try, not to refute: AC-2`, no Missing line, the step's refutation excludes marked ones; build brief lacks it); `internal/state/tried_test.go:9` (real git repo: `built` → `shipped` with the open PR naming the head → `done` after the merge; unmarked stays `building`) | `--- PASS: TestTriedBrief/T-037_AC-4…`, `--- PASS: TestTriedShipsAndMerges/T-037_AC-4…`; On base red (fails) |
| AC-5 | `cmd/factory/tried_test.go:133` (real binary: `status` and `status --json` carry the `try` row with id, title, criterion line; `state T-1` still `done`; a bad record closes nothing; an accepted record removes it); `cmd/factory/tried_test.go:185` (`run --max 2` logs sessions for T-2 only) | `--- PASS: TestTryQueue/T-037_AC-5…` (both); On base red (fails). The `run` subtest alone describes base behaviour (a done item was never picked); the status subtest is what fails on base |
| AC-6 | `internal/dashboard/tried_test.go:84` (real handler: queue row, page controls, 404/409s, accept → pushed `chore/dashboard-try-T-5-AC-2-*` with `verdict: accepted`, `by`, `date`, `gh pr create`; real binary's `status` keeps the row and `evidence` waits before the merge; after it no row and `accepted by a person`; second accept 409); `:135` (a bad record is replaced) | `--- PASS: TestDashboardTries/T-037_AC-6…` (both); On base red (does not build): the base has no accept route and no try row, so the assertions (200, the queue row) would fail too |
| AC-7 | `internal/dashboard/tried_test.go:155` (fake `claude` files BUG-1 on `docs/BUG-1-file` from the prompt; Why holds T-5, AC-2, the criterion text and the sentence; 400 on a blank sentence; the record branch adds only `tried/AC-2.md` with `verdict: rejected`, `bug: BUG-1`; row kept until the merge, `rejected (BUG-1)` after) | `--- PASS: TestDashboardTries/T-037_AC-7…`; On base red (does not build), with the same answer as AC-6 |
| smoke | `make smoke` | `smoke: pass` |

`factory evidence T-037` at 244e78a: every row `pass`, every On base red, exit 0. Packages: `ok cmd/factory 10.4s`, `ok tools/process`, `ok internal/state`, `ok internal/dashboard` (run with `-run` on the named tests, `go test -count=1`).

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: a second accept or reject while the first record's pull request is open is not refused; two pull requests race for one `tried/AC-n.md` (2ec433f, ship-notes Not checked) | left: no commit since 2ec433f changes `internal/dashboard/steer.go`; recorded in D-087 and gotchas as the plan chose |
| Important: a reject files the bug before it publishes the record; a failed push after a good filing leaves the bug with no record, and a retry files a second bug (2ec433f) | left: `steer.go` unchanged since |
| Nit: the sentence and criterion go into the `factory file` prompt unescaped (2ec433f) | left |
| Nit: an item whose every criterion is `[tried]` reads `built` on any work with no test (2ec433f) | left: `internal/state/state.go` unchanged since |
| Nit: a repeated `AC-n [tried]` line gives two try rows for one record (2ec433f) | left |
| Nit: the `[tried]` scan is written three times (2ec433f) | left |
| `make smoke` and the dashboard by hand were not run (2ec433f) | `make smoke` run in this round: `smoke: pass`; the dashboard by hand is left, its handler and page are driven by `internal/dashboard/tried_test.go` |

## Findings

- no findings
