## Summary

Ship on a verified head: no commit outside `docs/work-items` since the tests verdict's sha (2f1f6ab), so no `/code-review` and no acceptance reviewer ran. The gate ran at the merged head and passed (`make check`, smoke pass). The tests verdict's one Nit is carried under Not checked.

Test plan: `factory gate T-040` (make check + make smoke); `factory evidence T-040`.

Gotchas: a brief holds `## The step` inside a fence when a thread quotes it; scan with fence state (docs/gotchas.md, Writing tests).

## Not checked

- Nit: the `threads` part goes into every step's brief whose item is `commented`, not only the build's (`/code-review`). Kept: the plan and D-090 §2 print it for any step, as notes are, so a tests judge or ship reading a commented item sees what the reviewer asked, fenced and labelled the same way.
- Nit: `factory --json brief` carries the threads twice, at the top level and under `state` (`/code-review`). Kept on purpose, D-090 §1: the top-level key is for a reader that does not want `State`'s shape.
- Nit: `factory status --json` now carries the threads' text in `threads` (`/code-review`). Kept: `State` is the one shape both commands encode (D-090 §1); the text is apart from `notes`, and plain `status` shows ids only.
- Nit: a whitespace-only comment is kept as an empty quote under its author (`/code-review`). Left: GitHub does not submit an empty review comment, and the quote still names its URL.
- Nit: a consumer that splits a brief on `\n## ` without tracking fences cuts inside a quoted comment (`/code-review`). No such consumer reads briefs today; the trap is in docs/gotchas.md.
- Nit: docs/design.md:62: the `commented` row still says "the threads are its notes"; the notes now name each thread and the text is `State.Threads`, fenced in the brief (D-090) (tests judge, round 1). Left: a fix outside `docs/work-items` would send the branch back to the tests judge for one docs wording.
