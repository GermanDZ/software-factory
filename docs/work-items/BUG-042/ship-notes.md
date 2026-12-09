# BUG-042 ship notes

Summary: an item file whose id is not its file name, or whose status is not one of the four, now reads `unready` with the reason (AC-1, AC-2); `factory new item` replaces a template's id whatever its status. The tests verdict at c1c94e3 passed; no commit outside `docs/work-items` since, so `/code-review` did not run and the reviewer was not started.

Test plan: `make check`.

Gotchas: `claim`, `state` and `new` still say `no work item <ID>` for a file that does not parse.

## Not checked

- Nit: the dashboard's park and priority actions (`internal/dashboard/steer.go:133`) refuse an item whose base file has a status outside the four, with 409 naming the parse error, though park would write a valid status. Left: the item now reads `unready`, next owner, and the fix is an edit to the file, as for any item that does not parse (BUG-002); a steer that edits a file the engine cannot read is a change of its own.
- Nit: `factory claim`, `state` and `new` on an item whose file holds a bad status or another id say `no work item <ID>` rather than the parse error (`internal/tools/claim.go:118`). Pre-existing for every file that does not parse; `factory status` and `factory state` name the reason.
- Nit: `factory evidence`, `factory done` (`setStatus`) and the dashboard's steer read `<ID>.md` with `items.Parse`, not `items.ParseAs`, so they still act on a file holding another item's id. Left: each runs only on an item the engine already routes there, and the engine reads such a file `unready`, next owner, so no step reaches them for it.
- Nit: the review asked whether the status and id checks are engine checks against D-001. They are what an item file is (process.md §1), read as a parse error as `finding`'s form already is (T-081), and route the item to the owner like any file that does not parse (BUG-002); the item's Scope, which the spec judge passed, makes that call, so no decision was added.
- Nit: a base `_TEMPLATE.md` with no `status:` line now makes `factory new item` fail with `the item template does not make a work item: status "" …`, since `newItem` rewrites only an existing status line. A template with no status was never a well-formed item; the error names the fix.
