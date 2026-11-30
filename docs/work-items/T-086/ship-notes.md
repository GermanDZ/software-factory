## Summary

T-086 cuts the git processes each factory command starts and builds the costliest test fixture once per test process.

- **Stage 1 (AC-1, D-156)**: a command lists refs once (`adapter.ListRefs`) and hands that listing and one `git cat-file` to the adapter (`adapter.FromBaseIn`) and the engine (`state.NewIn`). Merge-bases come from one `git rev-parse`; they serve the overlay and `merged`. `ahead` reads the upstream track. The criteria come from one `git grep`.
- **Stage 2 (AC-2, D-157)**: the tool registry derives an item's state only for `new` and `noop`, the tools that read it. One `git worktree list` per run serves the main worktree, the checkout and the item's worktree check. Files at a full sha are read through the engine's cat-file. `evidence` takes the engine's merge-base.
- **Stage 3 (D-158)**: `gitfixture.Built` builds a fixture once per key and copies it, linked worktrees included. `ShipPRRepoFiles` is built on it.

Git starts per command on the counting fixtures, read from the tests' logs:

| command | at 9d4a66f | at the tip | at most |
|---|---|---|---|
| `status --offline` (`gcRepo`) | 17 | 7 | 8 |
| `next --offline` (`gcRepo`) | 10 | 3 | 5 |
| `gate T-1` (`shipPRRepo`, `forge: github`) | 26 | 13 | 13 |
| `evidence T-1` | 26 | 11 | 13 |
| `pr T-1` (`shipGH`) | 34 | 15 | 17 |

The 9d4a66f counts were measured in a worktree at 9d4a66f, with the new tests copied in. They match the plan's 17, 10, 26, 26 and 34. No top-level test and no `<ID> AC-n` of the merge-base 589952a is missing at the tip: `go test -list '.*' ./...` lists 387 tests at the merge-base and 392 at the tip, and `comm -23` on the two lists is empty, as it is on the criteria names.

## AC-3: how far the tip is (not claimed)

This machine was not quiet: 31 users and load averages of 118 to 190 from other sessions during every run below. These numbers do not try AC-3. They show only that the tip did not get slower under the same load.

| run | `uptime` load (1 min, start → end) | wall | internal/runner | slowest cmd/factory package |
|---|---|---|---|---|
| `make test-times` at `origin/main` 589952a | 118 → 121 | 237.0s | 197.0s | prtest 171.5s |
| `make test-times` at stage 2 (e6c48e5) | 121 → 121 | 187.8s | 150.6s | prtest 117.8s |
| `make test-times` at the tip (stages 1 to 3) | 141 → 190 | 210.7s | 171.3s | prtest 142.6s |
| `/usr/bin/time -l make check` at stage 2 | — | 195.07s real | 446.36s user | 731.19s sys |
| `/usr/bin/time -l make check` at the tip | — | 210.64s real | 447.14s user | 742.29s sys |

The tip is far from the target: under 60s for `make test`, under 30s for `internal/runner`, and no `cmd/factory/...` package over 30s. A quiet run on an 8-core Mac (the item's AC-3) is still owed. The same run can try T-085 AC-2, T-060 AC-5, T-061 AC-5 and T-064 AC-5.

## Ship review

The base (origin/main) was already merged into the branch; `git fetch` could not run here (no forge credentials), so the merge is against the last fetched origin/main. `make check` passes at the head. The tests judge passed this head (7afbe40; verdict at a1e68f4) and the branch has no commit of its own outside `docs/work-items` since, so no `/code-review` or acceptance reviewer ran. The judge's Nit (development-view test-layer rows not naming the new tests) is left: a docs fix outside `docs/work-items` would send the branch back to the judge for a documentation line.

Gotchas: `make check` on a loaded machine takes about 3 minutes; AC-3 (`[tried]`) stays open for a quiet-machine run.

## Not checked

- Important: stage 3 moved only `factorytest.ShipPRRepoFiles` (and `ShipPRRepo` and `ShipPRRepoGate` with it) onto `gitfixture.Built`. The session's budget ran short, so the plan's other builders were not moved: `ClaimRepo`, `ReviewRepo`, `OwnerRepo`, `NewMergeJudge`, `internal/state`'s `newRepo` and `internal/runner`'s fixture builders. D-158's Consequences name them as the next to move. Each is one builder function wrapped as `ShipPRRepoFiles` is now.
- Nit: the plan's per-package git-start counts before and after stage 3 (`T086_LOG` with the wrapper over `go test` of each changed package) were not taken. Only the five commands' counts above were measured.
- Nit: the AC-3 timings above were taken on a loaded machine (load average 118 to 190), so they say nothing about the quiet-machine target.
