# T-019 ship notes

## Summary

`factory log --outcomes` lists each done item with its pull request's hours to merge, commits added after opening, fixes after the merge (a floor), and totals split by the tests verdict; `--json` prints the same. The tests judge passed c410490 (no findings); the gate passed at 10558b9, which adds only the judge's and gate records, so no code reached the judge unseen.

## Test plan run

`factory gate T-019` (`make check`: vet, all tests, build) green after merging the base.

## Not checked

`/code-review` (medium) findings, left unfixed on purpose: a code fix would send the branch back to the tests judge, and each is a recorded choice or a known limit, not a defect against the criteria.

- Commits after opening count a base merge made after opening and any rewritten committer date: D-025 §3 chose this (the owner reviews it again).
- `first: 100` commits per pull request, oldest first, so a pull request with more under-counts late commits: named in the plan's build notes; GitHub's cap.
- Rebase merges: the done commit may precede the PR's last commits, so a review-time `fix(T-NNN)` can read as rework; likewise a fix that merely mentions the id: the count is a floor by convention, not exact (D-025 §4).
- `prFor` fallback to the next PR's merge commit when none has `mergeCommit == m` could mis-attribute a directly pushed done commit: D-025 §3 (rebase merges); rare on this repository, where every merge is a merge commit.
- A done item whose file moved is skipped: items live at `<items_dir>/<ID>.md` by the process.
- A failed `gh` read and `--offline` look alike in `--json` (stderr carries the note): agent's choice, no consumer yet.
- Performance: one `git log` per done item; fine at this history size.
- The branch was not run against the real GitHub forge here beyond the tests' fake `gh`.

Gotchas: find an item's pull request by merge commit, never by branch name (filing and rework branches carry the id).
