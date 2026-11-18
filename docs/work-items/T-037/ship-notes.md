## Summary

Ship round on a `verified` head: the gate (`make check`, `make smoke`) passed after merging the base. No commit outside `docs/work-items` since the tests verdict's sha (244e78a), so `/code-review` and the acceptance reviewer were not run; the verdict (pass, no findings) holds. Test plan: `factory gate T-037`, `factory evidence T-037`, `factory pr T-037`.

Gotchas: `make check` takes about 8 minutes here (`cmd/factory` alone ~300 s); run it in the foreground with the full timeout.

## Not checked

- Important: a second accept or reject while the first record's pull request is still open is not refused (only a merged record is seen), so each reject files another bug and two pull requests race for one `tried/AC-n.md`; recorded in gotchas and D-087 as the plan chose; refusing it needs the forge's open pull requests read per row, left to a later item.
- Important: a reject files the bug before it publishes the record; a failed push or `gh` after a good filing leaves the bug filed with no record naming it, and a retry files a second bug. The filing is one session nobody can undo from the dashboard; a later item can look for a filed bug naming the item and criterion before filing again.
- Nit: the person's sentence and the criterion's line go into the `factory file` prompt in plain double quotes, unescaped; the dashboard is local and the sentence is the person's own (D-065 §1), and the filing session's step judges what it files.
- Nit: an item whose every criterion is marked `[tried]` reads `built` on any work with no test, as a chore with no criteria does; the tests judge's rubric is what fails a mark a test could reach (D-085), not the engine.
- Nit: a repeated `AC-n [tried]` line gives two try rows for one record; `TestWorkItemsAreWellFormed` does not refuse a repeated AC-n today, for marked lines or others.
- Nit: the scan for `[tried]` lines is written three times (`state.tryRows`, `dashboard.tryAtBase`, `tools.collectEvidence`); a shared `(ac, line)` helper is a refactor for later.
- The dashboard by hand (`bin/factory dashboard --port 0` on a scratch repository) was not run (`make smoke` passed in the gate); the dashboard tests drive the real handler and page.
