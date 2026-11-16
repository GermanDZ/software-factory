## Summary

Ship session: the gate's merge of origin/main brought a rename (`fence` became exported `Fence`), so `internal/brief/brief.go` no longer built. Fixed in one word (`fix(brief)`), and the gate then passed at eb72b28 (make check and smoke). That commit is outside `docs/work-items`, so the tests verdict (a81fa79) is stale and the item reads `built`: sf-judge-tests runs next, then ship again. No `/code-review` or acceptance review was run here, since the judge has not yet seen this head; the fix is a one-identifier rename.

Test plan: `factory gate T-035` (go vet, go test ./..., build, smoke), all pass.

Gotchas: a base that renames a helper breaks a branch's new code only after the gate's merge, so the gate is the first place it shows.

## Not checked

- Under `merge: owner` with `--allow-cmd gh` and `Bash(gh:*)`, a session could still merge through `gh api` (the REST merge endpoint): only `Bash(gh pr merge:*)` is denied. Denying `Bash(gh api:*)` would break the build's review-thread replies (`gh api graphql`); branch protection on the forge is the real fence (found by the security hook during the build).
- Under `merge: self`, `Bash(gh pr merge:*)` lets a session pass any flag (`--admin`, `--auto`) or any pull request number; the step says to merge only its own pull request with `--merge`, and the operator's `--allow-cmd gh` is what grants it (D-010). Having the engine run the merge itself was rejected (D-001, D-071 §1).
- `factory brief D-NNN` under `merge: owner` gives the `sf-merge` brief, which says the owner merges (AC-6); `factory step D-NNN` run by hand there would resume and end stuck, since nothing merges. `pick` and `factory next` never choose it (code-review finding, kept as AC-6 asks).
- `sf-merge` with no checks reported counts the pull request green; it refuses only when a changed file is outside the decisions directory, which the session checks from `gh pr view --json files`, not the engine.
- No end-to-end run against GitHub: every forge call in the tests is a fake `gh`. The first real `merge: self` run on this repository is the next item after this one merges (this pull request merges under the base's `merge: owner`).
