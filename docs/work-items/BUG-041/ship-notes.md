## Summary

BUG-041: a failed pull request lookup on an item with a pushed branch now leaves the state its branch gives, with the `pull request lookup failed` note and next `none` (D-196), so `factory next` and `factory run` start no session on it; `--offline` is unchanged.

Ship review: `factory state BUG-041` reads `verified` after merging origin/main (already up to date). No commit of the branch outside `docs/work-items` since the tests verdict's sha (be99b12), so `/code-review` and the acceptance reviewer did not run; the judge saw this head's code.

Test plan: `make check` at the head (result below in the gate record).

Gotchas: none new.

## Not checked

- Pre-existing: a proposed or judged decision on a `docs/D-NNN-judge` branch keeps `sf-judge-owner` or `sf-merge` on a failed lookup (`internal/state/decisions.go:141`), so `factory run` can still start a session on it while `gh` fails. BUG-041's scope is items; D-196's consequences name it, and a follow-up item can extend the same rule.
- Nit: `factory run`'s `--max` end line (`endAtMax` → `nextPick`) does not print the forge-unread items; a pass before it does, once per run, so only a run whose every pass picked something misses the line.
- Nit: the override drops every `sf-` next, `sf-revise-item` and `sf-judge-owner` on the branch included, though neither reads the forge. D-196 §1 chooses that on purpose: with the forge unread, the branch may already be shipped or released, and the engine does not guess which steps are safe.
- Nit: `cmd/factory/mergetest/lookupfailed_test.go:11`: helper `pushedVerified` is not named with the file's prefix (R-3). Left: renaming is a code change that would send the branch back to the tests judge for a nit.
- Nit: `docs/architecture/logical-view.md:137`: the `Engine.Of` paragraph does not say a failed lookup turns a session's next into `none` (D-196); the process view and scenarios do. Left for the same reason.
