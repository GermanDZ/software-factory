# T-138 ship notes

## Summary

The tests judge's and the reviewer's findings now say how an Important finding was shown (`ran:` with the command and the output line, or `read only:`), and the build runs a refuted item's `ran:` command first. The tests verdict (round 1, pass at 78fe582) holds for this head: no commit outside `docs/work-items` since it, so `/code-review` and sf-ac-reviewer did not run. The base merge was a no-op (already up to date).

## Test plan

- `make check` (TEST_P=8 TEST_PARALLEL=8): every package passed but `cmd/factory/sessiontest` `TestASessionPastItsTimeout`, whose 10s wall-clock bound read 12.5s under the load of the parallel run; it passes alone (`go test -count=1 ./cmd/factory/sessiontest`, ok 44.8s). The gate itself runs at the runner's defaults.

Gotchas: `make check` on a loaded machine with TEST_P=8 can trip `TestASessionPastItsTimeout`'s 10s bound; rerun the package alone.

No pull request template exists in the repository.

## Not checked

- Nit: `internal/tools/verdict.go` (`RenderVerdict`) still joins a finding's whitespace, so a `ran:` command with two spaces in a quoted argument reaches the build changed. Left by instruction, not code: the item's scope keeps the tools and the engine unchanged, and `steps/judge-tests.md` now tells the judge to write the command with single spaces; the build drops no finding whose command does not print what it quotes (D-227 §1).
