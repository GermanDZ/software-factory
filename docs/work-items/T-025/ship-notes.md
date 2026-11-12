## Summary

`factory gate --base` runs the adapter's gate (and smoke) at the fetched tip of the base in a scratch worktree, posts `factory/gate` on that tip with `forge: github`, and on red lists the merges since the last green tip within 20 first-parent commits (D-045). The tests judge passed at 85c4f07, which is this head's code: no branch commit outside `docs/work-items` came after it, so `/code-review` was not run here. The judge found nothing.

Gotchas: a manual `gate --base` posts a real status on `main`'s tip (gotchas.md).

Ship session: the gate's merge of origin/main conflicted in `physical-view.md` and `scenarios.md` (T-023 and T-024 took scenarios 23 and 24); resolved by hand, this scenario is now 25. The change is docs outside `docs/work-items`, so the tests verdict is stale and the item goes back to sf-judge-tests before `factory pr`.

## Not checked

- Squash or rebase merges: the walk counts a merge as a commit with more than one parent (the item's "first-parent merge"), so on a base merged that way it lists none; this repository merges with merge commits. Recorded in D-045 §4.
- The real `gh` and GitHub's combined status: the tests put a fake `gh` first on `PATH`; the by-hand run in the plan's Verification (which posts a real status on `main`'s tip) was not done in the build session.
- The walk's speed: up to 20 sequential `gh api` reads on a red tip; one GraphQL query could do it in one call. Left until it is slow in practice.
- `factory evidence`'s `scratchTree` still ends with a global `git worktree prune`, which drops any other worktree whose directory is gone; `gate --base` uses its own `baseTree` that does not. Fixing `evidence` is outside T-025 (gotchas.md says so).
- Stage 1's commit (`feat(tools): factory gate --base …`) carries the code without the views; the views, D-045 and the scenario came with stage 2's commit.
