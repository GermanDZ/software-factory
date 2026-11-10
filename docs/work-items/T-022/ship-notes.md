# T-022 ship notes

## Summary

`factory gate` now commits the full output as `gate.log` beside `gate.md`, which records the log's sha256, the tree, the host and `signed`. `factory pr` posts a `factory/gate` commit status on the pushed sha (success, failure, or pending with the reason). `check.yml` runs only on `workflow_dispatch`, and process.md §5 and §9 name `factory/gate`. The base was merged by hand (conflicts in three docs only); the gate then passed at 3f11ca5.

## Test plan

`factory gate T-022` (`make check`, green after the merge); `factory evidence T-022` (all four criteria pass at the head and fail on the base); `sf-ac-reviewer` (no test findings; two stale-doc findings, fixed: development-view.md:106, T-022.md scope on `signed`); `/code-review medium`.

Gotchas: `signed` is read from the `gpgsig` header, not `%G?`, which says `N` for SSH-signed commits without `gpg.ssh.allowedSignersFile`.

## Not checked

- Real `gh` and GitHub's Verified mark: the tests use a fake `gh` and a throwaway key.
- `release.yml` still runs on Actions, so a `v*` tag will hit the same billing lock. Out of scope; a later item can make releases local.
- Full `gate.log` is committed unredacted, so a gate that prints a secret puts all of it on the branch (D-022 §5, accepted: private repository, gate is `make check`).
- `.gitattributes`/`core.autocrlf` changing the committed bytes of `gate.log`: this repository has none, and the AC-2 test hashes `git show` output, so it would fail loudly rather than silently.
- Code-review notes left: the `signed` amend re-signs and can fail after the first commit exists (git's error is returned, D-022 §7); `gh repo view` and `gh api` resolve the repository from the worktree's remote, so a fork as default remote could mismatch; a description with a very long custom gate command is cut at 140 bytes and may lose the sha7; a write error on `gate.log` after `gate.md` leaves a dirty tree to clean by hand. All are edge cases outside the criteria.
- A `pending` status cannot block a merge here: required checks are unavailable on this plan (403), so it informs only.
