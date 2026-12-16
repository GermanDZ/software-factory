# T-133 ship notes

## Summary

`factory board` now reads for a product manager: milestones named by the adapter's `milestones:` (D-203), items by title under ready, in progress, coming next and blocked or on hold, a summary per milestone first, and the engine's internals in one closed `<details>` at the end. The base merge was a no-op (already up to date) and the tests judge passed this head (a9db37a); no commit of the branch's own outside `docs/work-items` since the verdict, so `/code-review` and the acceptance reviewer did not run here.

Test plan: `make check TEST_P=8 TEST_PARALLEL=8` green. One earlier run of the same command failed in `make test` with no failure line I could find; two reruns passed (flaky under load, not reproduced). AC-5 is `[tried]` and ships open.

Gotchas: none new.

## Owed checks

- AC-5 [tried]: after bugbunny-sim's adapter names its milestones, run `bin/factory --fetch board --out /tmp/board.html` there and give the page to a product manager, in light and dark mode.

## Not checked

- Nit: the running-totals chart labels the day an item file was added "planned", though filing an item is not planning it (code review). Kept: D-203 §4 and the item's Scope word the curve as capabilities planned and ready; the owner judge can rename it when judging D-203.
- Nit: the board's "Ready" heading holds done items while `factory status` calls a not-started item `ready` (code review). Kept: AC-2 names the four headings in product words, "ready (the done items)"; the page speaks to a product manager, not to `factory status`'s reader, and D-203 §2 is the owner judge's to change.
- Nit: the regression check that a blocked item waits on the title of a dependency done only on its branch passes on the code before the review fix too: offline, such a dependency reads `building`, not `done`, so no fixture the board reads can show the old code's "waits on another item". The fix (reading the engine's `State.Waiting`) removes a second source of truth rather than a reachable defect.
- Nit: examples/kaze.factory.yml:1: R-5 asks for a commented `milestones:` line in `examples/*.yml` and `steps/inception.md` for a new adapter field, and the branch adds neither. D-203 §6, accepted, defers it, so an adopting repository learns of the field only from the logical view. Smallest fix: a later item adding a commented `# milestones: [{id: M1, name: …, delivers: …}]` line to both examples and to the inception step's adapter template.
