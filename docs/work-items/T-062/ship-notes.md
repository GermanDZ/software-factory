# T-062 ship notes

## Summary

Ship at a `verified` head: the tests judge passed e08e10a with no findings, and no commit outside `docs/work-items` has landed since, so `/code-review` and the acceptance reviewer did not run. The gate (`make check`) and smoke passed at the head after the base's merge. Test plan: `factory gate T-062`, `factory evidence T-062`. Gotchas: the AC-2 `--- PASS` count is by hand, not in a test.

## Measured

On the AC-1 fixture (`cmd/factory/statustest/gitcalls_test.go`), `factory status --offline` went from 46 `git` processes at `origin/main` 6937635 to 17. `factory next --offline` went from 28 to 10. Both print what 6937635's binary printed, byte for byte (`testdata/gitcalls/*.golden`).

`go test -count=1 -v ./...` on the builder's 8-core Mac, 2026-11-19, warm build cache:

| | real | user | sys | `--- PASS` | `--- FAIL` |
|---|---|---|---|---|---|
| `origin/main` 6937635 | 2m08s | 343s | 460s | 850 | 1 (`TestDoneItemsCriteriaAreNamedByTests`, below) |
| branch tip | 1m43s | 252s | 362s | 866 | 0 |

`make lint test` at the tip took 1m38s (249s user, 352s sys). That still misses T-060 AC-5's and T-061 AC-5's under-60s target, as the item expected.

What remains: one suite run at the tip starts about 29,200 `git` processes. The engine's reads are still the largest group: `diff` 3,832, `rev-parse` 3,828, `for-each-ref` 2,760, `cat-file` 1,924, `show` 1,703, `grep` 1,425, `rev-list` 1,153 and `symbolic-ref` 1,029. Most of these come from the factory binary run once per assertion in `cmd/factory`'s tests, and from the tools and the runner, which keep their own `git` calls. The fixtures' writes are the next group: `commit` 1,889, `add` 1,688, `push` 1,346, `worktree` 1,335, `config` 803 and `fetch` 550. The later item named in T-062's notes (running factory commands in-process in `cmd/factory`'s tests) addresses the first group.

## Also fixed

`origin/main` failed `make check`: T-063 is done, and its test lives in `docs/work-items/T-063/bin/`, but `tools/process`'s declaration walk skipped every directory named `bin`. The walk now skips `bin/` and `dist/` only at the root, as `.gitignore` does (`tools/process/conformance_test.go`).

## Not checked

- Nit: `missing` still runs one `git grep` per criterion. One grep per item with every pattern could disagree with `CriterionPattern` when a match runs into the next mention, so it was left as it is.
- Nit: AC-2's `--- PASS` count is measured by hand (the table above), not in a test: a test running `go test -v ./...` would run itself. `TestNoTestIsLostToBatchedReads` holds every name and criterion, and a superset of names cannot pass fewer.
- Nit: a branch name that git resolves through `refs/<name>` or a pseudo-ref, rather than a tag or a second branch of the same name, is still read from `for-each-ref`'s tip, not git's DWIM. Only tags and duplicated names are left to git.
