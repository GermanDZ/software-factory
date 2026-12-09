`factory merge` now fetches the base (with `--prune`) before it reads the state, stops with the fetch's error when it fails (also under `forge: none`, before the fast-forward), and passes `--match-head-commit <head it read>` to `gh pr merge` for item and decision pull requests; a forge refusal prints `merge: the forge refused pull request #<n> at <sha>; not merged` and exits 0 (D-192).

Review: the item read `verified` at a3012ca with no commits outside `docs/work-items` since, so `/code-review` and the acceptance reviewer were not run; the tests verdict passed with no findings.

Test plan: `make check` (lint, test, build) at the head, plus the judge's `TestMergeMatchesHead`, `TestMergeFetchesBase`, `TestMergeDecisionMatchesHead` and `make smoke`.

Gotchas: the ship fake's pull request head must be the pushed branch's, or `--match-head-commit` refuses (c5534d30).

## Not checked

- Pre-existing: `factory merge` checks `merge: self` and builds its fresh engine with the adapter read before its fetch, so a base that just changed `merge:`, `items_dir` or `decisions` is read with the old adapter for one run. Reloading the adapter after the fetch (with `--config`) is a change to how every tool gets its adapter, outside this bug's scope.
- Pre-existing: briefs for a session that merges by hand (`brief.mergeRule`, `steps/merge.md` without the runner) still say `gh pr merge … --merge` with no `--match-head-commit`; under the runner no session runs `gh`, and this item's scope is the tool.
- Nit: any `gh pr merge` failure, not only a head mismatch, prints `the forge refused …; not merged` and exits 0 (D-192 §3, the item's drafted call), and skips the fetch after it; a merge that succeeded on the forge before a transport error reads as not merged until the next fetch, and `gh`'s words are on stderr.
- Nit: since a refusal exits 0, the runner logs the merge tool `ok` and its retry prompt does not name the refusal; the item stays `shipped` and is read again next run. Telling the runner a "not merged" apart from a merge is a change to every "not merged" line the tool prints, not to this one.
- Pre-existing: `tools/testtimes`' "T-085 AC-1" failed once under `make test TEST_P=8 TEST_PARALLEL=8` (its fixture's quick package outran the slow one under load) and passed alone and under `make lint test`'s defaults; this branch does not touch it.
