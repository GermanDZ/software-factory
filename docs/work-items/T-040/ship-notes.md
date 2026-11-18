## Not checked

- Nit: the `threads` part goes into every step's brief whose item is `commented`, not only the build's (`/code-review`). Kept: the plan and D-090 §2 print it for any step, as notes are, so a tests judge or ship reading a commented item sees what the reviewer asked, fenced and labelled the same way.
- Nit: `factory --json brief` carries the threads twice, at the top level and under `state` (`/code-review`). Kept on purpose, D-090 §1: the top-level key is for a reader that does not want `State`'s shape.
- Nit: `factory status --json` now carries the threads' text in `threads` (`/code-review`). Kept: `State` is the one shape both commands encode (D-090 §1); the text is apart from `notes`, and plain `status` shows ids only.
- Nit: a whitespace-only comment is kept as an empty quote under its author (`/code-review`). Left: GitHub does not submit an empty review comment, and the quote still names its URL.
- Nit: a consumer that splits a brief on `\n## ` without tracking fences cuts inside a quoted comment (`/code-review`). No such consumer reads briefs today; the trap is in docs/gotchas.md.
