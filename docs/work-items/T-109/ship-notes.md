# T-109 ship notes

Summary: `make test`, `make test-fast` and `make test-times` run `go test` under `nice -n 10` with `-p $(TEST_P)` and `-parallel $(TEST_PARALLEL)`, low defaults a person can override. The tests judge passed at 418fe1c (verdict 594ff33). No commit outside `docs/work-items` since that verdict, so `/code-review` and the acceptance reviewer did not run. origin/main was already merged (could not fetch: no forge credentials here).

Test plan: `make check` green after the merge. AC-4 is `[tried]`: it ships open for the owner to run `make test-times` after the merge.

Gotchas: the forge is unreachable from this session, so `factory state` reports a pull request lookup failure; it does not change the result.

## Not checked

- Nit: tools/process/testfast_test.go:78: the error message still reads `want go test -count=1 ./...` before its T-109 parenthesis; left, since a fix outside `docs/work-items` would send the branch back to the tests judge for a message string.
