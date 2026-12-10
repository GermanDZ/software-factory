# T-133 ship notes

## Not checked

- Nit: the running-totals chart labels the day an item file was added "planned", though filing an item is not planning it (code review). Kept: D-203 §4 and the item's Scope word the curve as capabilities planned and ready; the owner judge can rename it when judging D-203.
- Nit: the board's "Ready" heading holds done items while `factory status` calls a not-started item `ready` (code review). Kept: AC-2 names the four headings in product words, "ready (the done items)"; the page speaks to a product manager, not to `factory status`'s reader, and D-203 §2 is the owner judge's to change.
- Nit: the regression check that a blocked item waits on the title of a dependency done only on its branch passes on the code before the review fix too: offline, such a dependency reads `building`, not `done`, so no fixture the board reads can show the old code's "waits on another item". The fix (reading the engine's `State.Waiting`) removes a second source of truth rather than a reachable defect.
