---
judge: tests
verdict: pass
sha: 1428e490d9e16aa8021173e83bf574c9f5db82df
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/inbox_test.go:127`, `:155`, `:167` (`TestInbox`, the real binary, a pushed `docs/T-2-file` branch read with `git show`, a fake `gh` and `claude`) | `--- PASS: TestInbox (13.04s)`, each AC-1 subtest PASS; `ok github.com/GermanDZ/software-factory/cmd/factory 78.097s`; On base: red (fails) |
| AC-2 | `cmd/factory/inbox_test.go:204`, `:223`, `:232` | AC-2 subtests PASS in the same run; On base: red (fails) |
| AC-3 | `cmd/factory/ship_test.go:957` (`TestPR`, `factory pr` twice, body file and the fake `gh`'s call log) | `--- PASS: TestPR (64.41s)`, the T-034 AC-3 subtest PASS; On base: red (fails) |
| AC-4 | `cmd/factory/inbox_test.go:258`, `:280` (`factory run --max 3` and `--max 2`, stderr and `factory log --raw`) | AC-4 subtests PASS in the `TestInbox` run; On base: red (fails) |
| AC-5 | `internal/dashboard/request_test.go:66`, `:88` (POST `/request` through `Server.Handler`, then `Runner.Inbox`) | `--- PASS: TestDashboardRequestOpensAnIssue (2.52s)`; `ok github.com/GermanDZ/software-factory/internal/dashboard 2.817s`; On base: red (does not build: `s.Runner.Inbox` is undefined there; the base's `request` calls `Runner.File`, so the first case's "no session" and issue-link assertions would fail as well) |
| smoke | `make smoke` | `smoke: pass` |

The whole suite (`go test -count=1 ./...`) passes, and so does `make lint`. Every criterion's tests fail on the base, so no test passes without the change.

These tests reach the system. They run the real binary against real temp git repositories with pushed branches. Their assertions read what the code produced: the printed lines, the filed item's frontmatter on origin, the `gh` calls the code made, the run log, and the HTTP answer.

Two things were checked by reading only:

- AC-4's "an issue opened while the run goes on". `inboxStep` runs on every pass of `Run`, after the pause check and before `pick` (`internal/runner/runner.go:628`), so an issue opened mid-run is read on the next pass.
- AC-5's body. `OpenIssue` writes the sentence to the `--body-file` (`internal/tools/issues.go:146`).

The item's AC-1 and AC-3 were revised on the branch before the spec judge passed the current blob (`judgments/spec.md` sha `40dca06` equals `git hash-object docs/work-items/T-034.md`). D-035 and D-065 gain only an appended "Superseded in part by" line, pointing to the new decisions D-069 and D-070. The process, logical, physical and development views, the gotchas and the new scenario `scenarios/T-034.md` describe the change. Neither the vision nor the design doc names `factory file` as the only way in. The item's `status: in-progress` says nothing beyond what the tests show.

## Findings

- no findings
